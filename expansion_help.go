package tileengine

import (
	"fmt"
	"hash/fnv"
	"math/rand"
	"slices"
)

// This file holds what several expansions' rules need: finding what a tile
// finished or carried on, and giving points of their own.

// BonusScoringEvent is points an expansion gives for something of its own,
// such as the most of one kind of goods. Its feature type is Kind, which the
// expansion's comment explains. FeatureZones, MeepleCoord and MeepleZoneIndex
// say where on the board the points come from, if anywhere.
type BonusScoringEvent struct {
	PlayerID        string
	PlayerName      string
	Points          int
	Kind            string
	FeatureZones    []FeatureZoneCoord
	MeepleCoord     Coord
	MeepleZoneIndex int
}

func (e *BonusScoringEvent) GetPlayerID() string                 { return e.PlayerID }
func (e *BonusScoringEvent) GetPlayerName() string               { return e.PlayerName }
func (e *BonusScoringEvent) GetPoints() int                      { return e.Points }
func (e *BonusScoringEvent) GetFeatureType() string              { return e.Kind }
func (e *BonusScoringEvent) GetFeatureZones() []FeatureZoneCoord { return e.FeatureZones }
func (e *BonusScoringEvent) GetMeepleCoord() Coord               { return e.MeepleCoord }
func (e *BonusScoringEvent) GetMeepleZoneIndex() int             { return e.MeepleZoneIndex }
func (e *BonusScoringEvent) isScoringEvent()                     {}

// award gives playerID points of kind, to their final score if final is set
// and to their score in play otherwise, and returns the event that says so,
// or nil if there is no such player.
func (gb *GameBoard) award(playerID, kind string, points int, final bool) *BonusScoringEvent {
	player, ok := gb.Players[playerID]
	if !ok {
		return nil
	}
	if final {
		player.TotalScore += points
	} else {
		player.InGameScore += points
	}
	return &BonusScoringEvent{PlayerID: playerID, PlayerName: player.Name, Points: points, Kind: kind}
}

// finishedBy lists the cities and roads the tile just placed at coord
// finished, each once, in board order: those on it, and those on the tiles
// beside it that end at one of its sides.
func (gb *GameBoard) finishedBy(coord Coord) []*FeatureGroup {
	var out []*FeatureGroup
	for _, g := range gb.featuresInBoardOrder() {
		if g.Type != FeatureCity && g.Type != FeatureRoad {
			continue
		}
		if gb.reaches(g, coord) && gb.isFeatureFinished(g) {
			out = append(out, g)
		}
	}
	return out
}

// reaches reports whether g is on the tile at coord, or leads up to one of
// its sides.
func (gb *GameBoard) reaches(g *FeatureGroup, coord Coord) bool {
	for _, z := range g.Zones {
		if z.Coord == coord {
			return true
		}
		if dx, dy := z.Coord.X-coord.X, z.Coord.Y-coord.Y; dx*dx+dy*dy != 1 {
			continue
		}
		for _, seg := range gb.tileMap[z.Coord].Tile.Zones[z.ZoneIndex].Edges {
			if z.Coord.neighbor(seg.BaseDirection()) == coord {
				return true
			}
		}
	}
	return false
}

// featureOf is the feature m stands on.
func (gb *GameBoard) featureOf(m *Meeple) *FeatureGroup {
	return gb.featureAtSpot(MeepleSpot{Coord: m.Coord, ZoneIndex: m.ZoneIndex})
}

// greatCity is the zone of t that is inside the great city, or -1.
func (t Tile) greatCity() int {
	for i, z := range t.Zones {
		if z.Type == FeatureGreatCity {
			return i
		}
	}
	return -1
}

// inGreatCity reports whether m waits in the great city, out of reach of
// everything on the board.
func (gb *GameBoard) inGreatCity(m *Meeple) bool {
	return gb.tileMap[m.Coord].Tile.greatCity() == m.ZoneIndex
}

// isOn reports whether g has a zone on the tile at coord. It is false for a
// nil g.
func (gb *GameBoard) isOn(g *FeatureGroup, coord Coord) bool {
	return g != nil && slices.ContainsFunc(g.Zones, func(z FeatureZoneCoord) bool { return z.Coord == coord })
}

// finishedCitiesBeside lists the finished cities a field touches.
func (gb *GameBoard) finishedCitiesBeside(field *FeatureGroup) []*FeatureGroup {
	if field == nil {
		return nil
	}
	var cities []*FeatureGroup
	for _, g := range gb.featuresInBoardOrder() {
		if g.Type == FeatureCity && gb.IsCityComplete(g) {
			cities = append(cities, g)
		}
	}
	return gb.getTouchedCompletedCitiesFrom(field, cities)
}

// orderFrom is the turn order, starting with playerID.
func (gb *GameBoard) orderFrom(playerID string) []string {
	i := slices.Index(gb.Order, playerID)
	if i < 0 {
		return slices.Clone(gb.Order)
	}
	return append(slices.Clone(gb.Order[i:]), gb.Order[:i]...)
}

// around lists the tiles in the 3x3 square round center, itself included,
// from the bottom left.
func (gb *GameBoard) around(center Coord) []PlacedTile {
	var out []PlacedTile
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if placed, ok := gb.tileMap[Coord{X: center.X + dx, Y: center.Y + dy}]; ok {
				out = append(out, placed)
			}
		}
	}
	return out
}

// isEnclosed reports whether nothing more can be added to g: every edge of
// it has a tile beside it.
func (gb *GameBoard) isEnclosed(g *FeatureGroup) bool {
	for _, z := range g.Zones {
		for _, seg := range gb.tileMap[z.Coord].Tile.Zones[z.ZoneIndex].Edges {
			if _, ok := gb.tileMap[z.Coord.neighbor(seg.BaseDirection())]; !ok {
				return false
			}
		}
	}
	return true
}

// chance is a random source for an expansion's draws during play. It is
// worked out from the draw pile, the board and what, so the same
// game always draws the same, after a save and reload too. Players can't see
// the pile, so they can't work the draw out beforehand while it lasts.
func (gb *GameBoard) chance(what string) *rand.Rand {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s|%d|%d|", what, len(gb.Tiles), len(gb.Meeples))
	for _, key := range gb.DrawPile {
		h.Write([]byte(key))
		h.Write([]byte{0})
	}
	if n := len(gb.Tiles); n > 0 {
		last := gb.Tiles[n-1]
		fmt.Fprintf(h, "|%s|%d,%d|%d", last.Tile.ID, last.Coord.X, last.Coord.Y, last.Tile.Rotation)
	}
	return rand.New(rand.NewSource(int64(h.Sum64())))
}

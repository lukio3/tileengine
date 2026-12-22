package tileengine

// This file holds what several expansions' rules need: finding what a tile
// finished, and giving points of their own.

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

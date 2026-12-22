package tileengine

import (
	"fmt"
)

// The count, king and robber expansion: 10 land tiles, 5 of them with a
// shrine, and rewards for finishing the largest city and the longest road. In
// short:
//
//   - King: whoever's tile finishes a city gets the king if it is on more
//     tiles than any city finished before, whether or not they have a meeple
//     in it. At the end of the game the king gives his holder 1 point for
//     each finished city on the board.
//   - Robber: the same, for the longest road.
//   - Shrine: a zone of type FeatureMonastery with BonusShrine. It takes a
//     meeple and scores just as a monastery does. But when a shrine and a
//     monastery, both with a meeple, lie within each other's 3x3 square, the
//     first to be finished scores, and the meeple on the other goes home with
//     nothing. If one tile finishes both, both score.
//   - A shrine can't be placed with two monasteries in its square, nor a
//     monastery with two shrines, nor either where it would give another one
//     a second rival.
//
// Switch it on with GameConfig.Expansions:
//
//	cfg.Expansions = []ExpansionRef{CountKingExpansion().Ref()}
const (
	// CountKingExpansionID names the expansion in GameConfig.Expansions.
	CountKingExpansionID = "count-king-robber"
	// CountKingVersion is the expansion's current version.
	CountKingVersion = 1
)

// CountKingExpansion returns the count, king and robber expansion, as
// registered under CountKingExpansionID.
func CountKingExpansion() *Expansion {
	return countKingExpansion
}

var countKingExpansion = &Expansion{
	ID:      CountKingExpansionID,
	Version: CountKingVersion,
	Tiles:   ckTiles,
}

func init() {
	// Set here because the rules refer back to the expansion.
	countKingExpansion.Rules = ExpansionRules{
		CanPlace:      ckCanPlace,
		AfterPlace:    ckAfterPlace,
		FeatureScored: ckFeatureScored,
		GameEnd:       ckGameEnd,
	}
	RegisterExpansion(countKingExpansion)
}

// CountKingState is what the expansion saves with a game, under its ID in
// GameBoard.ExpansionState.
type CountKingState struct {
	// King and Robber say who holds each, and for how many tiles, once a
	// city or a road has been finished.
	King   *Record `json:"king,omitempty"`
	Robber *Record `json:"robber,omitempty"`
}

// Record is the largest city or longest road finished so far.
type Record struct {
	PlayerID string `json:"playerId"`
	Tiles    int    `json:"tiles"`
}

// CountKing returns the expansion's saved state: the zero state if the game
// doesn't use the expansion or nothing has happened yet.
func (gb *GameBoard) CountKing() (CountKingState, error) {
	var s CountKingState
	_, err := gb.LoadExpansionState(CountKingExpansionID, &s)
	return s, err
}

func (gb *GameBoard) saveCountKing(s CountKingState) error {
	if s == (CountKingState{}) {
		return gb.SaveExpansionState(CountKingExpansionID, nil)
	}
	return gb.SaveExpansionState(CountKingExpansionID, s)
}

// monasteryOn is the zone of t's monastery or shrine, or -1, and whether it
// is a shrine.
func (t Tile) monasteryOn() (zone int, isShrine bool) {
	for i, z := range t.Zones {
		if z.Type == FeatureMonastery {
			return i, z.Bonus != nil && z.Bonus.Type == BonusShrine
		}
	}
	return -1, false
}

// rivals lists the tiles round coord with a monastery, for a shrine there, or
// with a shrine, for a monastery.
func (gb *GameBoard) rivals(coord Coord, isShrine bool) []PlacedTile {
	var out []PlacedTile
	for _, placed := range gb.around(coord) {
		if zone, other := placed.Tile.monasteryOn(); placed.Coord != coord && zone >= 0 && other != isShrine {
			out = append(out, placed)
		}
	}
	return out
}

func ckCanPlace(gb *GameBoard, coord Coord, tile Tile) error {
	zone, isShrine := tile.monasteryOn()
	if zone < 0 {
		return nil
	}
	near := gb.rivals(coord, isShrine)
	if len(near) > 1 || len(near) == 1 && len(gb.rivals(near[0].Coord, !isShrine)) > 0 {
		return fmt.Errorf("a monastery and a shrine may each have only one of the other near it")
	}
	return nil
}

// ckAfterPlace gives the king and the robber to the player whose tile has
// finished the largest city or the longest road yet.
func ckAfterPlace(gb *GameBoard, coord Coord, _ Tile) error {
	s, err := gb.CountKing()
	if err != nil {
		return err
	}
	for _, g := range gb.finishedBy(coord) {
		holder := &s.King
		if g.Type == FeatureRoad {
			holder = &s.Robber
		}
		if n := g.tiles(); *holder == nil || n > (*holder).Tiles {
			*holder = &Record{PlayerID: gb.Turn.PlayerID, Tiles: n}
		}
	}
	return gb.saveCountKing(s)
}

// ckFeatureScored sends the meeple of a finished monastery's or shrine's
// rival home, unless that is finished too.
func ckFeatureScored(gb *GameBoard, group *FeatureGroup, final bool) []ScoringEvent {
	if final || group.Type != FeatureMonastery {
		return nil
	}
	at := group.Zones[0].Coord
	_, isShrine := gb.tileMap[at].Tile.monasteryOn()
	var events []ScoringEvent
	for _, placed := range gb.rivals(at, isShrine) {
		zone, _ := placed.Tile.monasteryOn()
		rival := gb.featureAtSpot(MeepleSpot{Coord: placed.Coord, ZoneIndex: zone})
		if gb.IsMonasteryComplete(rival) {
			continue
		}
		for _, m := range rival.Meeples {
			if e := gb.award(m.PlayerID, "beaten", 0, false); e != nil {
				e.FeatureZones, e.MeepleCoord, e.MeepleZoneIndex = rival.Zones, m.Coord, m.ZoneIndex
				events = append(events, e)
			}
			gb.sendHome(m)
		}
	}
	return events
}

// ckGameEnd scores the king and the robber.
func ckGameEnd(gb *GameBoard) []ScoringEvent {
	s, err := gb.CountKing()
	if err != nil {
		return nil
	}
	finished := map[Feature]int{}
	for _, g := range gb.featuresInBoardOrder() {
		if g.Type != FeatureMonastery && gb.isFeatureFinished(g) {
			finished[g.Type]++
		}
	}
	var events []ScoringEvent
	give := func(r *Record, kind string, of Feature) {
		if r == nil {
			return
		}
		if e := gb.award(r.PlayerID, kind, finished[of], true); e != nil {
			events = append(events, e)
		}
	}
	give(s.King, "king", FeatureCity)
	give(s.Robber, "robber", FeatureRoad)
	return events
}

package tileengine

import "slices"

// The tower expansion: 18 tiles and 20 tower floors. In short:
//
//   - Tower: a tile with a foundation (a FeatureTower zone) goes down with one
//     floor on it. A tower reaches as many tiles as it has floors to the
//     north, east, south and west, over gaps, and always its own tile.
//   - Watchman: a player who places a tile within a tower's reach may put an
//     ordinary meeple on it, instead of placing one on the tile
//     (MoveWatchman). An opponent's watchman there goes home and scores its
//     owner 2 points.
//   - Thief: 12 tiles have one, worth 1 to 6 points. As the turn of a player
//     who holds one begins, every tower without a watchman gets another
//     floor, 5 at most, while there are floors left. Then each watchman
//     scores the thief's points for his owner, and goes home.
//   - Stolen tile: if there is no watchman anywhere, the thief's tile is
//     stolen instead: it is put aside, in place of any stolen before, and the
//     player gets one of the 5 tower tiles kept beside the draw pile, or
//     the next tile once they are gone. The next watchmen to score also score
//     the points on the stolen tile, and it is then out of the game.
//   - At the end each watchman on a tower scores 5 points, and those on the
//     stolen tile.
//
// It works with a TileLookahead of 1 only, because a tile takes effect as it
// is drawn. Switch it on with GameConfig.Expansions:
//
//	cfg.Expansions = []ExpansionRef{TowerExpansion().Ref()}
const (
	// TowerExpansionID names the expansion in GameConfig.Expansions.
	TowerExpansionID = "tower"
	// TowerVersion is the expansion's current version.
	TowerVersion = 1

	// MoveWatchman is the kind of Move that puts a watchman on the tower at
	// Coord and ZoneIndex, in the meeple step.
	MoveWatchman = "watchman"

	// SymbolThief marks a tile with a thief; the mark's Value is his points.
	SymbolThief TileSymbol = "thief"

	towerFloors    = 20
	highestTower   = 5
	oustedPoints   = 2
	watchmanPoints = 5
)

// TowerExpansion returns the tower expansion, as registered under
// TowerExpansionID.
func TowerExpansion() *Expansion {
	return towerExpansion
}

var towerExpansion = &Expansion{
	ID:               TowerExpansionID,
	Version:          TowerVersion,
	Tiles:            twTiles,
	Marks:            twMarks,
	MaxTileLookahead: 1,
	Rules: ExpansionRules{
		AfterPlace: twAfterPlace,
		Step:       twStep,
		Moves:      twMoves,
		Do:         twDo,
		GameEnd:    twGameEnd,
	},
}

func init() {
	RegisterExpansion(towerExpansion)
}

// TowerState is what the expansion saves with a game, under its ID in
// GameBoard.ExpansionState.
type TowerState struct {
	// Towers lists the towers on the board, in the order they were built.
	Towers []Tower `json:"towers,omitempty"`
	// Met lists the thief tiles that have had their effect, by tile ID. One
	// can still be in a rack after that.
	Met []string `json:"met,omitempty"`
	// Stolen is the ID of the stolen tile beside the board, if there is one.
	Stolen string `json:"stolen,omitempty"`
	// Used lists the tower tiles that have come into play from those kept
	// aside.
	Used []string `json:"used,omitempty"`
}

// Tower is one tower. Its watchman, if it has one, is the meeple on its
// tile's FeatureTower zone.
type Tower struct {
	Coord  Coord `json:"coord"`
	Floors int   `json:"floors"`
}

// Towers returns the expansion's saved state: the zero state if the game
// doesn't use the expansion or nothing has happened yet.
func (gb *GameBoard) Towers() (TowerState, error) {
	var s TowerState
	_, err := gb.LoadExpansionState(TowerExpansionID, &s)
	return s, err
}

func (gb *GameBoard) saveTowers(s TowerState) error {
	if len(s.Towers) == 0 && len(s.Met) == 0 {
		return gb.SaveExpansionState(TowerExpansionID, nil)
	}
	return gb.SaveExpansionState(TowerExpansionID, s)
}

// FloorsLeft is how many tower floors aren't on a tower yet.
func (s TowerState) FloorsLeft() int {
	left := towerFloors
	for _, t := range s.Towers {
		left -= t.Floors
	}
	return left
}

// Reaches reports whether the tile at c is within t's reach.
func (t Tower) Reaches(c Coord) bool {
	dx, dy := c.X-t.Coord.X, c.Y-t.Coord.Y
	return dx == 0 && dy*dy <= t.Floors*t.Floors || dy == 0 && dx*dx <= t.Floors*t.Floors
}

// watchmanOn is the meeple on the tower at c, or nil, and the tower's zone.
func (gb *GameBoard) watchmanOn(c Coord) (*Meeple, int) {
	zone := gb.tileMap[c].Tile.siteOn(FeatureTower)
	for _, m := range gb.Meeples {
		if m.Active && m.Coord == c && m.ZoneIndex == zone {
			return m, zone
		}
	}
	return nil, zone
}

// thiefOn is what the thief on the tile with this ID is worth, or 0 if there
// is none.
func thiefOn(tileID string) int {
	for _, m := range twMarks[tileID] {
		return m.Value
	}
	return 0
}

// twAfterPlace builds a tower on a tile with a foundation.
func twAfterPlace(gb *GameBoard, coord Coord, tile Tile) error {
	if tile.siteOn(FeatureTower) < 0 {
		return nil
	}
	s, err := gb.Towers()
	if err != nil {
		return err
	}
	s.Towers = append(s.Towers, Tower{Coord: coord, Floors: min(1, s.FloorsLeft())})
	return gb.saveTowers(s)
}

// twStep has a thief's tile take effect as the turn of whoever holds it
// begins.
func twStep(gb *GameBoard, stage Stage) (wait bool, events []ScoringEvent) {
	player := gb.Players[gb.Turn.PlayerID]
	if stage != StageStart || player == nil {
		return false, nil
	}
	for len(player.TileRack) > 0 {
		drawn := player.TileRack[0]
		s, err := gb.Towers()
		value := thiefOn(drawn.ID)
		if err != nil || value == 0 || slices.Contains(s.Met, drawn.ID) {
			break
		}
		s.Met = append(s.Met, drawn.ID)
		var watchmen []*Meeple
		for i, t := range s.Towers {
			if m, _ := gb.watchmanOn(t.Coord); m != nil {
				watchmen = append(watchmen, m)
			} else if t.Floors < highestTower && s.FloorsLeft() > 0 {
				s.Towers[i].Floors++
			}
		}
		if len(watchmen) > 0 {
			value += thiefOn(s.Stolen)
			s.Stolen = ""
			_ = gb.saveTowers(s)
			events = append(events, gb.scoreWatchmen(watchmen, "thieves", value, false)...)
			for _, m := range watchmen {
				gb.sendHome(m)
			}
			break
		}
		next, ok := gb.towerTile(&s)
		if !ok {
			_ = gb.saveTowers(s)
			break // nothing to have instead: the tile isn't stolen
		}
		s.Stolen = drawn.ID
		player.TileRack[0] = next
		if gb.saveTowers(s) != nil {
			break
		}
	}
	return false, events
}

// towerTile draws one of the tower tiles kept aside, or, once they are gone,
// the next tile.
func (gb *GameBoard) towerTile(s *TowerState) (Tile, bool) {
	left := slices.DeleteFunc(slices.Clone(twAside), func(id string) bool { return slices.Contains(s.Used, id) })
	if len(left) == 0 {
		return gb.nextTile()
	}
	id := left[gb.chance("tower").Intn(len(left))]
	s.Used = append(s.Used, id)
	return twTiles[id], true
}

// scoreWatchmen gives each player this much for each of their watchmen.
func (gb *GameBoard) scoreWatchmen(watchmen []*Meeple, kind string, each int, final bool) []ScoringEvent {
	var events []ScoringEvent
	for _, pid := range gb.orderFrom(gb.Turn.PlayerID) {
		for _, m := range watchmen {
			if m.PlayerID == pid {
				e := gb.award(pid, kind, each, final)
				e.MeepleCoord, e.MeepleZoneIndex = m.Coord, m.ZoneIndex
				events = append(events, e)
			}
		}
	}
	return events
}

func twMoves(gb *GameBoard) []Move {
	pid := gb.Turn.PlayerID
	if gb.Turn.Phase != PhaseMeeple || gb.LastPlacedTile == nil || gb.Players[pid].Meeples == 0 {
		return nil
	}
	s, err := gb.Towers()
	if err != nil {
		return nil
	}
	var moves []Move
	for _, t := range s.Towers {
		if m, zone := gb.watchmanOn(t.Coord); t.Reaches(*gb.LastPlacedTile) && (m == nil || m.PlayerID != pid) {
			moves = append(moves, Move{PlayerID: pid, Kind: MoveWatchman, Coord: t.Coord, ZoneIndex: zone})
		}
	}
	return moves
}

func twDo(gb *GameBoard, m Move) ([]ScoringEvent, error) {
	var events []ScoringEvent
	if ousted, _ := gb.watchmanOn(m.Coord); ousted != nil {
		events = gb.scoreWatchmen([]*Meeple{ousted}, "ousted", oustedPoints, false)
		gb.sendHome(ousted)
	}
	gb.putPiece(m.PlayerID, OrdinaryMeeple, m.Coord, m.ZoneIndex)
	gb.endMeepleStep()
	return events, nil
}

// twGameEnd scores the watchmen still on their towers.
func twGameEnd(gb *GameBoard) []ScoringEvent {
	s, err := gb.Towers()
	if err != nil {
		return nil
	}
	var watchmen []*Meeple
	for _, t := range s.Towers {
		if m, _ := gb.watchmanOn(t.Coord); m != nil {
			watchmen = append(watchmen, m)
		}
	}
	return gb.scoreWatchmen(watchmen, "watchmen", watchmanPoints+thiefOn(s.Stolen), true)
}

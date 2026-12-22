package tileengine

import (
	"fmt"
	"slices"
)

// The Smelly Swamp Man is a small expansion: two fog tiles that fit anywhere
// and close off whatever they touch, scoring nothing themselves, and the
// Swamp Man, a figure that belongs to nobody. The first fog tile played
// brings him in: that player puts him on an open city or road, and a city
// or road with him in it scores 0 for everyone. A player with a meeple in
// his city or road may move him to another open one instead of placing a
// meeple, but never straight back to the city or road he was just moved
// out of. He stays in play to the end of the game.
//
// His turn steps, in order:
//
//   - After a fog tile is placed, the turn reaches PhaseSwampMan instead of
//     the meeple phase if the Swamp Man is waiting for that player and an
//     open city or road exists; PlaceSwampMan puts him there and the turn
//     goes on to the meeple phase. With nowhere to put him, he waits, and
//     comes in the next time that player reaches a meeple step. EndTurn
//     refuses until he is placed; AutoPlaceSwampMan does it for a player
//     who is away.
//   - In the meeple phase, MoveSwampMan moves him instead of a meeple, to
//     any other open city or road except the one he was just moved out of.
//   - When his city or road is completed, it scores 0 and he leaves the
//     board; the player who completed it puts him back in at their next
//     meeple step, the same way.
//
// Switch it on with GameConfig.Expansions:
//
//	cfg.Expansions = []ExpansionRef{SmellySwampManExpansion().Ref()}
const (
	// SmellySwampManExpansionID names the expansion in GameConfig.Expansions.
	SmellySwampManExpansionID = "smelly-swamp-man"
	// SmellySwampManVersion is the expansion's current version.
	SmellySwampManVersion = 1
	// SmellySwampManFogTileID is the tile ID of both fog tiles.
	SmellySwampManFogTileID = "ssm-fog"
	// PhaseSwampMan is the step of a turn in which a player must put the
	// Swamp Man on an open city or road, before their meeple step.
	PhaseSwampMan TurnPhase = "swampman"
)

// ssmTiles are the expansion's tiles: two fog tiles.
var ssmTiles = map[string]Tile{
	SmellySwampManFogTileID: {
		ID:    SmellySwampManFogTileID,
		Count: 2,
		Zones: []FeatureZone{
			{Type: FeatureFog, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}, X: 50, Y: 50},
		},
	},
}

// SmellySwampManExpansion returns the registered Smelly Swamp Man expansion.
func SmellySwampManExpansion() *Expansion {
	return smellySwampManExpansion
}

var smellySwampManExpansion = &Expansion{
	ID:      SmellySwampManExpansionID,
	Version: SmellySwampManVersion,
	Tiles:   ssmTiles,
	Rules: ExpansionRules{
		AfterPlace:    ssmAfterPlace,
		MeepleStep:    ssmMeepleStep,
		TurnStart:     ssmTurnStart,
		FeaturePoints: ssmFeaturePoints,
	},
}

func init() {
	RegisterExpansion(smellySwampManExpansion)
}

// SwampManState is what the expansion saves with a game, under its ID in
// GameBoard.ExpansionState.
type SwampManState struct {
	// In is true once a fog tile has been played and the Swamp Man has
	// entered the game.
	In bool `json:"in,omitempty"`
	// At is the zone he stands on, or nil while he is beside the board.
	At *MeepleSpot `json:"at,omitempty"`
	// WaitsFor is the player who must put him on the board at their next
	// meeple step, or "" if nobody.
	WaitsFor string `json:"waitsFor,omitempty"`
	// CameFrom is the zone he stood on before his last move. He can't be
	// moved straight back to the city or road that holds it. It is cleared
	// whenever he is put on the board afresh.
	CameFrom *MeepleSpot `json:"cameFrom,omitempty"`
	// LeftFrom is the zone he stood on in the finished city or road he was
	// last taken off, until he is put on the board again. SwampManInFeature
	// uses it to say why that city or road scored 0.
	LeftFrom *MeepleSpot `json:"leftFrom,omitempty"`
}

// SwampMan returns the Swamp Man's saved state.
func (gb *GameBoard) SwampMan() (SwampManState, error) {
	var s SwampManState
	_, err := gb.LoadExpansionState(SmellySwampManExpansionID, &s)
	return s, err
}

func (gb *GameBoard) saveSwampMan(s SwampManState) error {
	if !s.In && s.At == nil && s.WaitsFor == "" && s.CameFrom == nil && s.LeftFrom == nil {
		return gb.SaveExpansionState(SmellySwampManExpansionID, nil)
	}
	return gb.SaveExpansionState(SmellySwampManExpansionID, s)
}

func (gb *GameBoard) usesSmellySwampMan() bool {
	for _, ref := range gb.Config.Expansions {
		if ref.ID == SmellySwampManExpansionID {
			return true
		}
	}
	return false
}

// isFogTile reports whether t is a fog tile.
func (t Tile) isFogTile() bool {
	return t.fitsAll() && t.Zones[0].Type == FeatureFog
}

// ssmAfterPlace brings the Swamp Man in when the first fog tile is placed.
func ssmAfterPlace(gb *GameBoard, _ Coord, tile Tile) error {
	if !tile.isFogTile() {
		return nil
	}
	s, err := gb.SwampMan()
	if err != nil {
		return err
	}
	if s.In {
		return nil // the second fog tile does nothing extra
	}
	s.In = true
	s.WaitsFor = gb.Turn.PlayerID
	return gb.saveSwampMan(s)
}

// ssmMeepleStep gives the turn the Swamp Man's step if he is waiting for
// this player and has somewhere to go.
func ssmMeepleStep(gb *GameBoard) {
	s, err := gb.SwampMan()
	if err != nil || s.WaitsFor == "" {
		return
	}
	if _, ok := gb.Players[s.WaitsFor]; !ok {
		// The player he waited for has left (a front end may allow it):
		// he waits for the next player in turn order instead.
		s.WaitsFor = gb.Turn.PlayerID
		if gb.saveSwampMan(s) != nil {
			return
		}
	}
	if s.WaitsFor != gb.Turn.PlayerID || len(gb.openSwampManSpots(nil)) == 0 {
		return
	}
	gb.Turn.Phase = PhaseSwampMan
}

// ssmTurnStart takes the Swamp Man off a city or road that was just
// completed (and scored 0); the player whose turn just ended puts him back.
func ssmTurnStart(gb *GameBoard, playerID string) []ScoringEvent {
	s, err := gb.SwampMan()
	if err != nil || s.At == nil {
		return nil
	}
	g := gb.featureAtSpot(*s.At)
	if g == nil || !gb.isFeatureFinished(g) {
		return nil
	}
	s.LeftFrom, s.At, s.CameFrom = s.At, nil, nil
	s.WaitsFor = gb.lastToPlace(playerID)
	if err := gb.saveSwampMan(s); err != nil {
		return nil
	}
	return nil
}

// ssmFeaturePoints applies the expansion's scoring rules: nothing for a
// city or road with the Swamp Man in it, and nothing for fog beside a
// monastery.
func ssmFeaturePoints(gb *GameBoard, group *FeatureGroup, final bool, points int) int {
	switch group.Type {
	case FeatureMonastery:
		return FogMonasteryPoints(gb, group, points)
	case FeatureCity, FeatureRoad:
		s, err := gb.SwampMan()
		if err == nil && s.At != nil && groupHasSpot(group, *s.At) {
			return 0
		}
	}
	return points
}

// SwampManInFeature reports whether the Swamp Man stands in group, or stood
// in it when it was finished, so a front end can say why it scored 0. He
// leaves a finished city or road as the turn passes, so the answer for one
// that EndTurn has just scored holds until he is put on the board again.
func (gb *GameBoard) SwampManInFeature(group *FeatureGroup) bool {
	s, err := gb.SwampMan()
	if err != nil {
		return false
	}
	return s.At != nil && groupHasSpot(group, *s.At) ||
		s.LeftFrom != nil && groupHasSpot(group, *s.LeftFrom)
}

func groupHasSpot(group *FeatureGroup, spot MeepleSpot) bool {
	for _, z := range group.Zones {
		if z.Coord == spot.Coord && z.ZoneIndex == spot.ZoneIndex {
			return true
		}
	}
	return false
}

// featureAtSpot is the feature that contains spot, or nil.
func (gb *GameBoard) featureAtSpot(spot MeepleSpot) *FeatureGroup {
	placed, ok := gb.TileAt(spot.Coord)
	if !ok || spot.ZoneIndex < 0 || spot.ZoneIndex >= len(placed.Tile.Zones) {
		return nil
	}
	g, _ := gb.exploreFeature(spot.Coord, placed.Tile.Zones[spot.ZoneIndex], spot.ZoneIndex)
	return g
}

// lastToPlace is the player who placed the newest tile, and so finished
// whatever was finished last. They needn't be the player just before
// playerID, whose turn is beginning: players with no tile left are skipped.
func (gb *GameBoard) lastToPlace(playerID string) string {
	if n := len(gb.Tiles); n > 0 {
		if by := gb.Tiles[n-1].PlacedBy; gb.Players[by] != nil {
			return by
		}
	}
	return gb.previousInOrder(playerID)
}

func (gb *GameBoard) previousInOrder(playerID string) string {
	i := slices.Index(gb.Order, playerID)
	if i < 0 || len(gb.Order) == 0 {
		return playerID
	}
	return gb.Order[(i-1+len(gb.Order))%len(gb.Order)]
}

// openSwampManSpots lists every zone of every open city and road, except
// those of the feature that holds the spot skip (if any), in the order the
// tiles were placed and by zone on each tile.
func (gb *GameBoard) openSwampManSpots(skip *MeepleSpot) []MeepleSpot {
	if gb.tileMap == nil {
		gb.RebuildTileMap()
	}
	placedAt := make(map[Coord]int, len(gb.Tiles))
	for i, placed := range gb.Tiles {
		placedAt[placed.Coord] = i
	}
	var spots []MeepleSpot
	for _, g := range gb.featuresInBoardOrder() {
		if g.Type != FeatureCity && g.Type != FeatureRoad {
			continue
		}
		if skip != nil && groupHasSpot(g, *skip) {
			continue
		}
		if gb.isFeatureFinished(g) {
			continue
		}
		for _, z := range g.Zones {
			spots = append(spots, MeepleSpot{Coord: z.Coord, ZoneIndex: z.ZoneIndex})
		}
	}
	slices.SortStableFunc(spots, func(a, b MeepleSpot) int {
		if d := placedAt[a.Coord] - placedAt[b.Coord]; d != 0 {
			return d
		}
		return a.ZoneIndex - b.ZoneIndex
	})
	return spots
}

// ValidSwampManSpots lists where the current player may put the Swamp Man
// now: every zone of every open city and road, while the turn is in
// PhaseSwampMan, and nothing otherwise. PlaceSwampMan accepts exactly these.
func (gb *GameBoard) ValidSwampManSpots() []MeepleSpot {
	if gb.State != GameStatePlaying || gb.Turn.Phase != PhaseSwampMan {
		return nil
	}
	return gb.openSwampManSpots(nil)
}

// PlaceSwampMan puts the Swamp Man on spot, in PhaseSwampMan, and moves the
// turn on to its meeple step.
func (gb *GameBoard) PlaceSwampMan(playerID string, spot MeepleSpot) error {
	if gb.State != GameStatePlaying {
		return fmt.Errorf("game is not in progress")
	}
	if !gb.IsPlayersTurn(playerID) {
		return fmt.Errorf("not your turn")
	}
	if gb.Turn.Phase != PhaseSwampMan {
		return fmt.Errorf("the Swamp Man can only be put in when he enters, not during phase %s", gb.Turn.Phase)
	}
	if !slices.Contains(gb.ValidSwampManSpots(), spot) {
		return fmt.Errorf("the Swamp Man must go on an open city or road")
	}
	s, err := gb.SwampMan()
	if err != nil {
		return err
	}
	at := spot
	s.At, s.WaitsFor, s.CameFrom, s.LeftFrom = &at, "", nil, nil
	if err := gb.saveSwampMan(s); err != nil {
		return err
	}
	gb.Turn.Phase = PhaseMeeple
	gb.ReachMeepleStep()
	return nil
}

// AutoPlaceSwampMan puts the Swamp Man on the board for the current player,
// in PhaseSwampMan, on the first of ValidSwampManSpots, and returns that
// spot. The turn goes on to its meeple step, so EndTurn works again. It is
// for a server passing the turn of a player who is away: the engine has no
// clock and never calls it itself. The same board always gives the same spot.
func (gb *GameBoard) AutoPlaceSwampMan() (MeepleSpot, error) {
	if gb.State != GameStatePlaying {
		return MeepleSpot{}, fmt.Errorf("game is not in progress")
	}
	if gb.Turn.Phase != PhaseSwampMan {
		return MeepleSpot{}, fmt.Errorf("the Swamp Man isn't waiting to be put in during phase %s", gb.Turn.Phase)
	}
	spots := gb.ValidSwampManSpots()
	if len(spots) == 0 {
		return MeepleSpot{}, fmt.Errorf("there is no open city or road for the Swamp Man")
	}
	return spots[0], gb.PlaceSwampMan(gb.Turn.PlayerID, spots[0])
}

// ValidSwampManMoves lists where the current player may move the Swamp Man
// instead of placing a meeple: every zone of every other open city and
// road, except the one he was just moved out of, if he stands in an open
// city or road where they have a meeple. It is empty otherwise.
// MoveSwampMan accepts exactly these.
func (gb *GameBoard) ValidSwampManMoves() []MeepleSpot {
	if gb.State != GameStatePlaying || gb.Turn.Phase != PhaseMeeple || !gb.usesSmellySwampMan() {
		return nil
	}
	s, err := gb.SwampMan()
	if err != nil || s.At == nil {
		return nil
	}
	g := gb.featureAtSpot(*s.At)
	if g == nil || gb.isFeatureFinished(g) {
		return nil
	}
	mine := false
	for _, m := range g.Meeples {
		if m.Active && m.PlayerID == gb.Turn.PlayerID {
			mine = true
			break
		}
	}
	if !mine {
		return nil
	}
	spots := gb.openSwampManSpots(s.At)
	if s.CameFrom == nil {
		return spots
	}
	back := gb.featureAtSpot(*s.CameFrom)
	if back == nil {
		return spots
	}
	out := spots[:0]
	for _, sp := range spots {
		if !groupHasSpot(back, sp) {
			out = append(out, sp)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// MoveSwampMan moves the Swamp Man to spot instead of placing a meeple this
// turn. It ends the turn's meeple step.
func (gb *GameBoard) MoveSwampMan(playerID string, spot MeepleSpot) error {
	if gb.State != GameStatePlaying {
		return fmt.Errorf("game is not in progress")
	}
	if !gb.usesSmellySwampMan() {
		return fmt.Errorf("this game has no Swamp Man")
	}
	if !gb.IsPlayersTurn(playerID) {
		return fmt.Errorf("not your turn")
	}
	if gb.Turn.Phase != PhaseMeeple {
		return fmt.Errorf("the Swamp Man moves instead of placing a meeple, in the meeple step")
	}
	moves := gb.ValidSwampManMoves()
	if len(moves) == 0 {
		return fmt.Errorf("you can only move the Swamp Man from an open city or road where you have a meeple")
	}
	if !slices.Contains(moves, spot) {
		return fmt.Errorf("the Swamp Man must move to another open city or road, not straight back to the one he just left")
	}
	s, err := gb.SwampMan()
	if err != nil {
		return err
	}
	at := spot
	s.CameFrom, s.At = s.At, &at
	if err := gb.saveSwampMan(s); err != nil {
		return err
	}
	gb.LastPlacedTile = nil
	gb.Turn.Phase = PhaseScore
	gb.ValidMeeplePlacements = nil
	gb.ValidMeepleSpots = nil
	return nil
}

// FogMonasteryPoints takes the fog tiles' share off a monastery's points:
// a fog tile fills a gap in the monastery's 3x3 square, so it can finish
// it, but scores nothing itself. Each fog tile in the square takes off
// what one tile of an unfinished monastery is worth. It is exported so a
// front end or another expansion with fog tiles can score them the same.
func FogMonasteryPoints(gb *GameBoard, group *FeatureGroup, points int) int {
	if group.Type != FeatureMonastery || len(group.Zones) == 0 {
		return points
	}
	center := group.Zones[0].Coord
	fog := 0
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			placed, ok := gb.TileAt(Coord{X: center.X + dx, Y: center.Y + dy})
			if ok && placed.Tile.isFogTile() {
				fog++
			}
		}
	}
	points -= fog * gb.scoring().OpenMonasteryTile
	if points < 0 {
		return 0
	}
	return points
}

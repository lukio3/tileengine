package tileengine

import (
	"fmt"
	"slices"
)

// The hills and sheep expansion: 18 tiles and a shepherd for each player. In
// short:
//
//   - Shepherd: goes down instead of an ordinary meeple, in a field, with
//     PlacePiece. Farmers may be there already, but no other shepherd; and
//     no farmer may be placed where a shepherd stands. He counts for nothing
//     when players share a field, and scores nothing at the end.
//   - Growing the flock: as he goes down, and whenever his owner carries his
//     field on and chooses to (MoveGrow), a token is drawn from a bag of 18:
//     16 with 1 to 4 sheep, and 2 wolves. Sheep join his flock. A wolf goes
//     back into the bag, and every shepherd in the field goes home with his
//     flock lost.
//   - Herding: instead of growing it, his owner may bring the flock in
//     (MoveHerd). Once they have taken their meeple step, every shepherd in
//     the field scores 1 point for each sheep of all the flocks there, and
//     goes home. The tokens go back into the bag. When his field is enclosed
//     he has to, on his owner's next tile at the latest.
//   - Geese: whoever brings a flock in also scores 1 point for each tile
//     with geese in the 3x3 square round their shepherd. The other shepherds
//     there don't.
//   - Vineyards: a finished monastery scores 3 more points for each vineyard
//     in its 3x3 square. An unfinished one doesn't.
//   - Hills: as a tile with a hill goes down, a tile from the bag is taken
//     out of the game, unseen, to go under it. When players tie for the most
//     meeples in a city, road or field, those with one on a hill tile there
//     win the tie.
//
// The geese graze on the hill tiles. TileMarks says which tile has what.
//
// Switch it on with GameConfig.Expansions:
//
//	cfg.Expansions = []ExpansionRef{HillsSheepExpansion().Ref()}
const (
	// HillsSheepExpansionID names the expansion in GameConfig.Expansions.
	HillsSheepExpansionID = "hills-sheep"
	// HillsSheepVersion is the expansion's current version.
	HillsSheepVersion = 1
	// Shepherd is the kind of the shepherd, for PlacePiece, Player.Supply
	// and Meeple.Type.
	Shepherd = "shepherd"

	// The kinds of Move the expansion offers, once a tile has carried a
	// shepherd's field on. Meeple is the shepherd.
	MoveGrow = "grow"
	MoveHerd = "herd"

	SymbolHill     TileSymbol = "hill"
	SymbolGeese    TileSymbol = "geese"
	SymbolVineyard TileSymbol = "vineyard"

	// vineyardPoints is what each vineyard adds to a finished monastery.
	vineyardPoints = 3
)

// flockTokens is what the bag holds: how many tokens there are with each
// number of sheep. 0 is a wolf.
var flockTokens = [5]int{2, 4, 5, 5, 2}

// HillsSheepExpansion returns the hills and sheep expansion, as registered
// under HillsSheepExpansionID.
func HillsSheepExpansion() *Expansion {
	return hillsSheepExpansion
}

var hillsSheepExpansion = &Expansion{
	ID:      HillsSheepExpansionID,
	Version: HillsSheepVersion,
	Tiles:   hsTiles,
	Marks:   hsMarks,
	Pieces: []PieceKind{{ID: Shepherd, PerPlayer: 1, Bystander: true, Joins: true, Features: []Feature{FeatureField},
		Check: func(_ *GameBoard, _ string, field *FeatureGroup) error {
			if len(shepherdsIn(field)) > 0 {
				return fmt.Errorf("there is a shepherd in that field already")
			}
			return nil
		},
	}},
}

func init() {
	// Set here because the rules refer back to the expansion.
	hillsSheepExpansion.Rules = ExpansionRules{
		AfterPlace:    hsAfterPlace,
		PiecePlaced:   hsPiecePlaced,
		PieceHome:     hsPieceHome,
		Step:          hsStep,
		Moves:         hsMoves,
		Do:            hsDo,
		TieBreak:      hsTieBreak,
		FeaturePoints: hsFeaturePoints,
	}
	RegisterExpansion(hillsSheepExpansion)
}

// HillsSheepState is what the expansion saves with a game, under its ID in
// GameBoard.ExpansionState.
type HillsSheepState struct {
	// Flocks is the tokens beside each player's shepherd, by player ID, as
	// the number of sheep on each. The rest of the tokens are in the bag.
	Flocks map[string][]int `json:"flocks,omitempty"`
	// LastDraw is the last token drawn, for a front end to show.
	LastDraw *FlockDraw `json:"lastDraw,omitempty"`
	// Herding is set for the rest of a turn whose player brings their flock
	// in, until it scores.
	Herding bool `json:"herding,omitempty"`
	// Chosen is set once this turn's player has grown their flock or chosen
	// not to.
	Chosen bool `json:"chosen,omitempty"`
	// UnderHills is how many tiles have gone under hills.
	UnderHills int `json:"underHills,omitempty"`
}

// FlockDraw is one token drawn from the bag. Sheep 0 is a wolf.
type FlockDraw struct {
	PlayerID string `json:"playerId"`
	Sheep    int    `json:"sheep"`
	// Turn is how many tiles were on the board when it was drawn.
	Turn int `json:"turn"`
}

// HillsSheep returns the expansion's saved state: the zero state if the game
// doesn't use the expansion or nothing has happened yet.
func (gb *GameBoard) HillsSheep() (HillsSheepState, error) {
	var s HillsSheepState
	_, err := gb.LoadExpansionState(HillsSheepExpansionID, &s)
	return s, err
}

func (gb *GameBoard) saveHillsSheep(s HillsSheepState) error {
	if len(s.Flocks) == 0 && s.LastDraw == nil && !s.Herding && !s.Chosen && s.UnderHills == 0 {
		return gb.SaveExpansionState(HillsSheepExpansionID, nil)
	}
	return gb.SaveExpansionState(HillsSheepExpansionID, s)
}

// shepherdsIn lists the shepherds in a field, in the order they came.
func shepherdsIn(field *FeatureGroup) []*Meeple {
	var out []*Meeple
	for _, m := range field.Meeples {
		if m.Active && m.Type == Shepherd {
			out = append(out, m)
		}
	}
	return out
}

// shepherdOf is playerID's shepherd on the board, with his index, or nil.
func (gb *GameBoard) shepherdOf(playerID string) (*Meeple, int) {
	for i, m := range gb.Meeples {
		if m.Active && m.Type == Shepherd && m.PlayerID == playerID {
			return m, i
		}
	}
	return nil, 0
}

// hsAfterPlace puts a tile from the bag under a hill: the one at the bottom,
// which nobody has seen.
func hsAfterPlace(gb *GameBoard, _ Coord, tile Tile) error {
	if !hillsSheepExpansion.hasMark(tile.ID, SymbolHill) || len(gb.DrawPile) == 0 {
		return nil
	}
	s, err := gb.HillsSheep()
	if err != nil {
		return err
	}
	gb.DrawPile = gb.DrawPile[:len(gb.DrawPile)-1]
	s.UnderHills++
	return gb.saveHillsSheep(s)
}

// hsPiecePlaced draws the first token for a shepherd who has just gone down.
func hsPiecePlaced(gb *GameBoard, m *Meeple) {
	if m.Type != Shepherd {
		return
	}
	if s, err := gb.HillsSheep(); err == nil {
		gb.growFlock(s, m)
	}
}

// hsPieceHome puts the flock of a shepherd who leaves back into the bag.
func hsPieceHome(gb *GameBoard, m *Meeple) {
	if m.Type != Shepherd {
		return
	}
	s, err := gb.HillsSheep()
	if err != nil {
		return
	}
	delete(s.Flocks, m.PlayerID)
	_ = gb.saveHillsSheep(s)
}

// growFlock draws a token for shepherd m. The tokens in the bag are all of
// them but those beside shepherds.
func (gb *GameBoard) growFlock(s HillsSheepState, m *Meeple) {
	left := flockTokens
	for _, flock := range s.Flocks {
		for _, sheep := range flock {
			left[sheep]--
		}
	}
	total, drawn := 0, 0
	for _, n := range left {
		total += n
	}
	for pick := gb.chance("flock " + m.PlayerID).Intn(total); drawn < len(left)-1; drawn++ {
		if pick < left[drawn] {
			break
		}
		pick -= left[drawn]
	}
	s.LastDraw = &FlockDraw{PlayerID: m.PlayerID, Sheep: drawn, Turn: len(gb.Tiles)}
	if drawn > 0 {
		if s.Flocks == nil {
			s.Flocks = map[string][]int{}
		}
		s.Flocks[m.PlayerID] = append(s.Flocks[m.PlayerID], drawn)
	}
	if gb.saveHillsSheep(s) != nil || drawn > 0 {
		return
	}
	for _, other := range shepherdsIn(gb.featureOf(m)) {
		gb.sendHome(other)
	}
}

// hsStep asks the player who has just carried their shepherd's field on what
// to do with the flock, and brings it in once their meeple step is over.
func hsStep(gb *GameBoard, stage Stage) (wait bool, events []ScoringEvent) {
	s, err := gb.HillsSheep()
	if err != nil {
		return false, nil
	}
	shepherd, _ := gb.shepherdOf(gb.Turn.PlayerID)
	switch stage {
	case StagePlaced:
		if shepherd == nil || s.Chosen || gb.LastPlacedTile == nil {
			return false, nil
		}
		field := gb.featureOf(shepherd)
		if gb.isEnclosed(field) {
			s.Herding, s.Chosen = true, true
			_ = gb.saveHillsSheep(s)
			return false, nil
		}
		return gb.isOn(field, *gb.LastPlacedTile), nil
	case StageScoring:
		herding := s.Herding && shepherd != nil
		s.Herding, s.Chosen = false, false
		if gb.saveHillsSheep(s) == nil && herding {
			events = gb.herd(s, shepherd)
		}
	}
	return false, events
}

// herd scores every flock in shepherd's field and sends the shepherds home.
func (gb *GameBoard) herd(s HillsSheepState, shepherd *Meeple) []ScoringEvent {
	field := gb.featureOf(shepherd)
	all := shepherdsIn(field)
	sheep := 0
	for _, m := range all {
		for _, n := range s.Flocks[m.PlayerID] {
			sheep += n
		}
	}
	var events []ScoringEvent
	score := func(m *Meeple, kind string, points int) {
		e := gb.award(m.PlayerID, kind, points, false)
		e.FeatureZones, e.MeepleCoord, e.MeepleZoneIndex = field.Zones, m.Coord, m.ZoneIndex
		events = append(events, e)
	}
	for _, pid := range gb.orderFrom(shepherd.PlayerID) {
		for _, m := range all {
			if m.PlayerID == pid && sheep > 0 {
				score(m, "sheep", sheep)
			}
		}
	}
	geese := 0
	for _, placed := range gb.around(shepherd.Coord) {
		if hillsSheepExpansion.hasMark(placed.Tile.ID, SymbolGeese) {
			geese++
		}
	}
	if geese > 0 {
		score(shepherd, "geese", geese)
	}
	for _, m := range all {
		gb.sendHome(m)
	}
	return events
}

func hsMoves(gb *GameBoard) []Move {
	if gb.Turn.Phase != PhaseStep || gb.Turn.Stage != StagePlaced {
		return nil
	}
	s, err := gb.HillsSheep()
	m, i := gb.shepherdOf(gb.Turn.PlayerID)
	if err != nil || m == nil || s.Chosen {
		return nil
	}
	move := Move{PlayerID: m.PlayerID, Meeple: i, Coord: m.Coord, ZoneIndex: m.ZoneIndex}
	herd, grow := move, move
	herd.Kind, grow.Kind = MoveHerd, MoveGrow
	return []Move{herd, grow}
}

func hsDo(gb *GameBoard, m Move) ([]ScoringEvent, error) {
	s, err := gb.HillsSheep()
	if err != nil {
		return nil, err
	}
	s.Chosen = true
	s.Herding = m.Kind == MoveHerd
	if m.Kind == MoveGrow {
		gb.growFlock(s, gb.Meeples[m.Meeple])
		return nil, nil
	}
	return nil, gb.saveHillsSheep(s)
}

// hsTieBreak lets those with a meeple on a hill win a tie.
func hsTieBreak(gb *GameBoard, group *FeatureGroup, tied []string) []string {
	uphill := map[string]bool{}
	for _, m := range group.Meeples {
		if m.Active && gb.strengthOf(m) > 0 && hillsSheepExpansion.hasMark(gb.tileMap[m.Coord].Tile.ID, SymbolHill) {
			uphill[m.PlayerID] = true
		}
	}
	return slices.DeleteFunc(tied, func(pid string) bool { return !uphill[pid] })
}

// hsFeaturePoints adds the vineyards round a finished monastery.
func hsFeaturePoints(gb *GameBoard, group *FeatureGroup, final bool, points int) int {
	if group.Type != FeatureMonastery || final || points == 0 {
		return points
	}
	for _, placed := range gb.around(group.Zones[0].Coord) {
		if hillsSheepExpansion.hasMark(placed.Tile.ID, SymbolVineyard) {
			points += vineyardPoints
		}
	}
	return points
}

package tileengine

import (
	"fmt"
	"slices"
)

// The siege and defense expansion: 18 land tiles with siege symbols, 3
// catapults, 2 more ordinary meeples for each player, and a fortress of 12
// tiles on the board from the start. In short:
//
//   - The fortress has three defence posts: for knights, for travelers and for
//     monks. Each has a row, whose length depends on the number of players, and
//     a space beside it with no limit.
//   - A player who places a meeple in a city, on a road or in a monastery may
//     also put an ordinary one in the row of the post it belongs to
//     (MoveDefend). With a farmer it may go to the space beside any post.
//   - Counter-attack: filling a row makes the post strike back. Before the
//     turn's features score, every meeple at the post, those beside the row
//     too, scores 3 points and goes home, and so does the catapult there.
//   - Siege: as the turn of a player who holds a tile with siege symbols
//     begins, each of them brings a catapult to its post; with a question
//     mark, the player chooses which (MoveBesiege). If the post has one
//     already it is attacked instead: every meeple there scores 3 points, and
//     each player with none there takes one of their knights, travelers or
//     monks off the board, of their choice (MoveRetreat). Then the meeples and
//     the catapult leave the post.
//   - When the game ends, each post strikes back once more, however full.
//     A field that lies against the fortress then scores 3 points for it, as
//     for a finished city. It is no city to any other rule, and the dragon and
//     the fairy can't enter it.
//   - A river runs under the fortress, from a spring at (0,0). Without a river
//     expansion it ends in a lake on the far side; with one it goes on from
//     there, and must first bend away from the fortress.
//
// It works with a TileLookahead of 1 only, because a tile takes effect as it
// is drawn. Switch it on with GameConfig.Expansions:
//
//	cfg.Expansions = []ExpansionRef{SiegeExpansion().Ref()}
const (
	// SiegeExpansionID names the expansion in GameConfig.Expansions.
	SiegeExpansionID = "siege-defense"
	// SiegeVersion is the expansion's current version.
	SiegeVersion = 1

	// The defence posts, for Move.Choice and SiegeState.Catapults.
	PostKnights   = "knights"
	PostTravelers = "travelers"
	PostMonks     = "monks"

	// The kinds of Move the expansion offers. Choice is the post for the first
	// two. MoveDefend is open right after placing a meeple. For the others the
	// turn waits; for MoveRetreat Meeple is the one to take home.
	MoveDefend  = "defend"
	MoveBesiege = "besiege"
	MoveRetreat = "retreat"

	SymbolSiegeCity      TileSymbol = "siege_city"
	SymbolSiegeRoad      TileSymbol = "siege_road"
	SymbolSiegeMonastery TileSymbol = "siege_monastery"
	SymbolSiegeAny       TileSymbol = "siege_any"

	defenderPoints = 3
)

type defencePost struct {
	name       string
	feature    Feature
	symbol     TileSymbol // on the tiles that bring a catapult to it
	row, space int        // the fortress's tiles with its row and the space beside it, in sdFortList
	length     [4]int     // how long the row is with 2, 3, 4 and 5 players
}

var sdPosts = []defencePost{
	{PostKnights, FeatureCity, SymbolSiegeCity, 2, 3, [4]int{4, 5, 5, 6}},
	{PostTravelers, FeatureRoad, SymbolSiegeRoad, 10, 9, [4]int{4, 5, 5, 6}},
	{PostMonks, FeatureMonastery, SymbolSiegeMonastery, 4, 0, [4]int{4, 4, 5, 5}},
}

// SiegeExpansion returns the siege and defense expansion, as registered under
// SiegeExpansionID.
func SiegeExpansion() *Expansion {
	return siegeExpansion
}

var siegeExpansion = &Expansion{
	ID:               SiegeExpansionID,
	Version:          SiegeVersion,
	Tiles:            sdTiles,
	Marks:            sdMarks,
	ExtraMeeples:     2,
	MaxTileLookahead: 1,
	Rules: ExpansionRules{
		Deal:        sdDeal,
		CanPlace:    sdCanPlace,
		PiecePlaced: sdPiecePlaced,
		Step:        sdStep,
		Moves:       sdMoves,
		Do:          sdDo,
		BeforeFinal: sdBeforeFinal,
		GameEnd:     sdGameEnd,
	},
}

func init() {
	RegisterExpansion(siegeExpansion)
}

// SiegeState is what the expansion saves with a game, under its ID in
// GameBoard.ExpansionState. The defenders are ordinary meeples on the
// fortress's tiles.
type SiegeState struct {
	// Catapults lists the posts with a catapult.
	Catapults []string `json:"catapults,omitempty"`
	// Met lists the tiles whose siege symbols have had their effect, by tile
	// ID. One can still be in a rack after that.
	Met []string `json:"met,omitempty"`
	// Coming are the symbols on the tile just drawn that are still to have
	// theirs, and Retreating the players who have to take a meeple of a kind
	// off the board first.
	Coming     []TileSymbol `json:"coming,omitempty"`
	Retreating []Retreat    `json:"retreating,omitempty"`
	// Placed is the feature the current player has just put a meeple on, while
	// they may still send another to the fortress.
	Placed Feature `json:"placed,omitempty"`
	// StrikesBack is the post whose row was filled this turn.
	StrikesBack string `json:"strikesBack,omitempty"`
}

// Retreat is a player who has to take one of their meeples on a feature of
// this type off the board.
type Retreat struct {
	PlayerID string  `json:"playerId"`
	Feature  Feature `json:"feature"`
}

// Siege returns the expansion's saved state: the zero state if the game
// doesn't use the expansion or nothing has happened yet.
func (gb *GameBoard) Siege() (SiegeState, error) {
	var s SiegeState
	_, err := gb.LoadExpansionState(SiegeExpansionID, &s)
	return s, err
}

func (gb *GameBoard) saveSiege(s SiegeState) error {
	return gb.SaveExpansionState(SiegeExpansionID, s)
}

// sdDeal puts the fortress on the board, with the spring before it and, if
// there is no other river, the lake behind it.
func sdDeal(gb *GameBoard) error {
	river := slices.ContainsFunc(gb.DrawPile, riverTileKey)
	if river {
		if err := riverDeal(gb); err != nil { // in case it hasn't been yet
			return err
		}
	} else if err := gb.PlaceStartTile(Coord{0, 0}, "sd-spring", 0); err != nil {
		return fmt.Errorf("the fortress's spring: %v", err)
	}
	// Each next to one that is there.
	for _, i := range []int{3, 2, 1, 0, 4, 5, 6, 7, 11, 10, 9, 8} {
		if err := gb.PlaceStartTile(sdFortAt(i), sdFortList[i].ID, fortTurn); err != nil {
			return fmt.Errorf("the fortress: %v", err)
		}
	}
	if !river {
		if err := gb.PlaceStartTile(fortExit, "sd-lake", 0); err != nil {
			return fmt.Errorf("the fortress's lake: %v", err)
		}
	}
	gb.DrawPile = slices.DeleteFunc(gb.DrawPile, func(id string) bool { return id == "sd-spring" || id == "sd-lake" })
	return nil
}

// sdCanPlace keeps a river from bending along the fortress's wall.
func sdCanPlace(_ *GameBoard, coord Coord, tile Tile) error {
	if zi := riverZone(tile); coord == fortExit && zi >= 0 && slices.Contains(tile.Zones[zi].Edges, SouthMid) {
		return fmt.Errorf("the river must bend away from the fortress first")
	}
	return nil
}

func postNamed(name string) int {
	for i, p := range sdPosts {
		if p.name == name {
			return i
		}
	}
	return -1
}

// fortSpot is where meeples stand on the i-th of the fortress's tiles.
func fortSpot(i int) MeepleSpot {
	return MeepleSpot{Coord: sdFortAt(i), ZoneIndex: sdFortList[i].greatCity()}
}

// defenders lists the meeples at a post: those in its row, or also those
// beside it.
func (gb *GameBoard) defenders(post int, besideToo bool) []*Meeple {
	row, space := fortSpot(sdPosts[post].row), fortSpot(sdPosts[post].space)
	var out []*Meeple
	for _, m := range gb.Meeples {
		at := MeepleSpot{Coord: m.Coord, ZoneIndex: m.ZoneIndex}
		if m.Active && (at == row || besideToo && at == space) {
			out = append(out, m)
		}
	}
	return out
}

// DefenceRow is how many spaces the row of a post has in this game, and how
// many are taken.
func (gb *GameBoard) DefenceRow(post string) (length, taken int) {
	i := postNamed(post)
	if i < 0 {
		return 0, 0
	}
	n := min(max(len(gb.Order), 2), 5)
	return sdPosts[i].length[n-2], len(gb.defenders(i, false))
}

// scorePost gives every meeple at a post its points and sends it home, and
// takes the catapult there away.
func (gb *GameBoard) scorePost(s *SiegeState, post int, kind string, final bool) []ScoringEvent {
	all := gb.defenders(post, true)
	var events []ScoringEvent
	for _, pid := range gb.orderFrom(gb.Turn.PlayerID) {
		n := 0
		for _, m := range all {
			if m.PlayerID == pid {
				n++
			}
		}
		if n > 0 {
			e := gb.award(pid, kind, n*defenderPoints, final)
			at := fortSpot(sdPosts[post].row)
			e.MeepleCoord, e.MeepleZoneIndex = at.Coord, at.ZoneIndex
			events = append(events, e)
		}
	}
	for _, m := range all {
		gb.sendHome(m)
	}
	s.Catapults = slices.DeleteFunc(s.Catapults, func(p string) bool { return p == sdPosts[post].name })
	return events
}

// besiege brings a catapult to a post, or attacks it if it has one.
func (gb *GameBoard) besiege(s *SiegeState, post int) []ScoringEvent {
	p := sdPosts[post]
	if !slices.Contains(s.Catapults, p.name) {
		s.Catapults = append(s.Catapults, p.name)
		return nil
	}
	defending := map[string]bool{}
	for _, m := range gb.defenders(post, true) {
		defending[m.PlayerID] = true
	}
	for _, pid := range gb.orderFrom(gb.Turn.PlayerID) {
		if !defending[pid] {
			s.Retreating = append(s.Retreating, Retreat{PlayerID: pid, Feature: p.feature})
		}
	}
	return gb.scorePost(s, post, "attack", false)
}

// retreaters lists the meeples r may take off the board, as indices in
// Meeples. A maiden in a castle isn't a knight.
func (gb *GameBoard) retreaters(r Retreat) []int {
	var out []int
	for i, m := range gb.Meeples {
		if m.Active && m.PlayerID == r.PlayerID && gb.tileMap[m.Coord].Tile.Zones[m.ZoneIndex].Type == r.Feature && !gb.spared(gb.featureOf(m)) {
			out = append(out, i)
		}
	}
	return out
}

// sdPiecePlaced remembers what the current player has just put a meeple on.
func sdPiecePlaced(gb *GameBoard, m *Meeple) {
	if gb.Turn.Phase != PhaseMeeple || m.PlayerID != gb.Turn.PlayerID {
		return
	}
	on := gb.tileMap[m.Coord].Tile.Zones[m.ZoneIndex].Type
	if on != FeatureField && !slices.ContainsFunc(sdPosts, func(p defencePost) bool { return p.feature == on }) {
		return
	}
	if s, err := gb.Siege(); err == nil {
		s.Placed = on
		_ = gb.saveSiege(s)
	}
}

func sdStep(gb *GameBoard, stage Stage) (wait bool, events []ScoringEvent) {
	s, err := gb.Siege()
	if err != nil {
		return false, nil
	}
	switch stage {
	case StageStart:
		events, wait = gb.siegeComes(&s)
	case StageScoring:
		s.Placed = ""
		if post := postNamed(s.StrikesBack); post >= 0 {
			events = gb.scorePost(&s, post, "counter_attack", false)
		}
		s.StrikesBack = ""
	default:
		return false, nil
	}
	return gb.saveSiege(s) == nil && wait, events
}

// siegeComes has the symbols on the tile the current player holds take effect,
// as far as that goes without anyone's choice.
func (gb *GameBoard) siegeComes(s *SiegeState) (events []ScoringEvent, wait bool) {
	if p := gb.Players[gb.Turn.PlayerID]; p != nil && len(p.TileRack) > 0 {
		if id := p.TileRack[0].ID; len(sdMarks[id]) > 0 && !slices.Contains(s.Met, id) {
			s.Met = append(s.Met, id)
			for _, m := range sdMarks[id] {
				s.Coming = append(s.Coming, m.Symbol)
			}
		}
	}
	for {
		if len(s.Retreating) > 0 {
			can := gb.retreaters(s.Retreating[0])
			if len(can) > 1 {
				return events, true
			}
			if len(can) == 1 {
				gb.sendHome(gb.Meeples[can[0]])
			}
			s.Retreating = s.Retreating[1:]
			continue
		}
		if len(s.Coming) == 0 {
			return events, false
		}
		if s.Coming[0] == SymbolSiegeAny {
			return events, true
		}
		for i, p := range sdPosts {
			if p.symbol == s.Coming[0] {
				events = append(events, gb.besiege(s, i)...)
			}
		}
		s.Coming = s.Coming[1:]
	}
}

func sdMoves(gb *GameBoard) []Move {
	s, err := gb.Siege()
	if err != nil {
		return nil
	}
	pid := gb.Turn.PlayerID
	var moves []Move
	switch {
	case gb.Turn.Phase == PhaseStep && gb.Turn.Stage == StageStart && len(s.Retreating) > 0:
		r := s.Retreating[0]
		for _, i := range gb.retreaters(r) {
			m := gb.Meeples[i]
			moves = append(moves, Move{PlayerID: r.PlayerID, Kind: MoveRetreat, Coord: m.Coord, ZoneIndex: m.ZoneIndex, Meeple: i})
		}
	case gb.Turn.Phase == PhaseStep && gb.Turn.Stage == StageStart && len(s.Coming) > 0:
		// A post without a catapult first: that harms nobody.
		for _, attacked := range []bool{false, true} {
			for _, p := range sdPosts {
				if slices.Contains(s.Catapults, p.name) == attacked {
					moves = append(moves, Move{PlayerID: pid, Kind: MoveBesiege, Coord: sdFortAt(p.row), Choice: p.name})
				}
			}
		}
	case gb.Turn.Phase == PhaseScore && s.Placed != "" && gb.Players[pid].Meeples > 0:
		for _, p := range sdPosts {
			at := fortSpot(p.space)
			if s.Placed != FeatureField {
				length, taken := gb.DefenceRow(p.name)
				if p.feature != s.Placed || taken >= length {
					continue
				}
				at = fortSpot(p.row)
			}
			moves = append(moves, Move{PlayerID: pid, Kind: MoveDefend, Coord: at.Coord, ZoneIndex: at.ZoneIndex, Choice: p.name})
		}
	}
	return moves
}

func sdDo(gb *GameBoard, m Move) ([]ScoringEvent, error) {
	s, err := gb.Siege()
	if err != nil {
		return nil, err
	}
	var events []ScoringEvent
	switch m.Kind {
	case MoveBesiege:
		s.Coming = s.Coming[1:]
		events = gb.besiege(&s, postNamed(m.Choice))
	case MoveRetreat:
		s.Retreating = s.Retreating[1:]
		gb.sendHome(gb.Meeples[m.Meeple])
	case MoveDefend:
		inRow := s.Placed != FeatureField
		gb.putPiece(m.PlayerID, OrdinaryMeeple, m.Coord, m.ZoneIndex)
		s.Placed = ""
		if length, taken := gb.DefenceRow(m.Choice); inRow && taken >= length {
			s.StrikesBack = m.Choice
		}
	}
	return events, gb.saveSiege(s)
}

// sdBeforeFinal has each post strike back once more.
func sdBeforeFinal(gb *GameBoard) []ScoringEvent {
	s, err := gb.Siege()
	if err != nil {
		return nil
	}
	var events []ScoringEvent
	for i := range sdPosts {
		events = append(events, gb.scorePost(&s, i, "counter_attack", true)...)
	}
	_ = gb.saveSiege(s)
	return events
}

// sdGameEnd scores the fortress for the fields that lie against its wall.
func sdGameEnd(gb *GameBoard) []ScoringEvent {
	var events []ScoringEvent
	for _, g := range gb.featuresInBoardOrder() {
		if g.Type != FeatureField || !slices.ContainsFunc(g.Zones, func(z FeatureZoneCoord) bool {
			return slices.ContainsFunc(sdFortList[:12], func(t Tile) bool { return t.ID == gb.tileMap[z.Coord].Tile.ID })
		}) {
			continue
		}
		for _, pid := range gb.breakTie(g, gb.majorityOwners(gb.meepleStrength(g))) {
			e := gb.award(pid, "fortress", gb.scoring().FieldCity, true)
			e.FeatureZones = g.Zones
			events = append(events, e)
		}
	}
	return events
}

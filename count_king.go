package tileengine

import "fmt"

// The count, king and robber expansion: 10 land tiles, 5 of them with a
// shrine, rewards for finishing the largest city and the longest road, and a
// great city of 12 tiles, with a count in it, on the board from the start. In
// short:
//
//   - The great city: its four quarters each stand for a feature: the castle
//     for cities, the smithy for roads, the cathedral for monasteries and
//     shrines, and the market for fields. It is no city to any other rule: no
//     field scores it, and the dragon and the fairy can't enter.
//   - Going in: a player whose turn finished something that scored for
//     somebody else, and nothing that scored for them, may put an ordinary
//     meeple in any quarter (MoveQuarter), and may then move the count to any
//     quarter (MoveCount). He starts in the castle.
//   - Coming out: when a city, road or monastery is finished, but before it
//     scores, each player, starting on the current player's left, may move
//     meeples from its quarter onto it (MoveJoin), as long as the count isn't
//     in that quarter. They then count for the majority like any other. Those
//     in the market come out as the game ends, if the count isn't there: each
//     goes by itself to the field where it earns its owner most.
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

	// The great city's quarters, for Move.Choice and CountKingState.Count.
	QuarterCastle    = "castle"    // cities
	QuarterSmithy    = "smithy"    // roads
	QuarterCathedral = "cathedral" // monasteries and shrines
	QuarterMarket    = "market"    // fields

	// The kinds of Move the expansion offers. The turn waits for each. Choice
	// is the quarter to go to, and for MoveJoin the one left; its Coord and
	// ZoneIndex say which feature the meeple joins, and Meeple which it is.
	MoveNoJoin     = "no_join"
	MoveJoin       = "join"
	MoveNoQuarter  = "no_quarter"
	MoveQuarter    = "quarter"
	MoveCountStays = "count_stays"
	MoveCount      = "count"
)

// ckQuarters lists the quarters, with the feature each stands for and the
// tile of the great city it is on.
var ckQuarters = []struct {
	name    string
	feature Feature
	tile    int // its index in ckCityList
}{
	{QuarterCastle, FeatureCity, 2},
	{QuarterSmithy, FeatureRoad, 9},
	{QuarterCathedral, FeatureMonastery, 1},
	{QuarterMarket, FeatureField, 7},
}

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
		Deal:          ckDeal,
		CanPlace:      ckCanPlace,
		AfterPlace:    ckAfterPlace,
		FeatureScored: ckFeatureScored,
		Step:          ckStep,
		Moves:         ckMoves,
		Do:            ckDo,
		BeforeFinal:   ckBeforeFinal,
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
	// Count is the quarter the count is in.
	Count string `json:"count,omitempty"`
	// Joining lists who may still move meeples onto which finished feature
	// before it scores, in order; the turn waits for the first.
	Joining []Joiner `json:"joining,omitempty"`
	// Asked is set once Joining has been worked out for this turn.
	Asked bool `json:"asked,omitempty"`
	// ScoredSelf and ScoredOther say whether what this turn finished has
	// scored for the current player, and for anyone else.
	ScoredSelf  bool `json:"scoredSelf,omitempty"`
	ScoredOther bool `json:"scoredOther,omitempty"`
	// CountMoves is set while the current player, whose meeple has just gone
	// into the city, may move the count.
	CountMoves bool `json:"countMoves,omitempty"`
}

// Joiner is a player who may move meeples onto a finished feature.
type Joiner struct {
	PlayerID string     `json:"playerId"`
	At       MeepleSpot `json:"at"` // where they would stand
	Quarter  string     `json:"quarter"`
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
	if final {
		return nil
	}
	gb.noteWhoScored(group)
	if group.Type != FeatureMonastery {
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

// ckDeal puts the great city on the board, beginning next to (0,0), where
// something may lie already.
func ckDeal(gb *GameBoard) error {
	s, err := gb.CountKing()
	if err != nil {
		return err
	}
	// Each next to one that is there, the one beside (0,0) first.
	for _, i := range []int{7, 11, 10, 9, 8, 4, 5, 6, 2, 1, 0, 3} {
		if err := gb.PlaceStartTile(ckCityAt(i), ckCityList[i].ID, 0); err != nil {
			return fmt.Errorf("the great city: %v", err)
		}
	}
	s.Count = QuarterCastle
	return gb.saveCountKing(s)
}

// quarterSpot is where a quarter's meeples stand.
func quarterSpot(i int) MeepleSpot {
	at := ckQuarters[i].tile
	return MeepleSpot{Coord: ckCityAt(at), ZoneIndex: ckCityList[at].greatCity()}
}

func quarterNamed(name string) int {
	for i, q := range ckQuarters {
		if q.name == name {
			return i
		}
	}
	return -1
}

// inQuarter lists playerID's meeples in a quarter, as indices in Meeples.
func (gb *GameBoard) inQuarter(playerID, quarter string) []int {
	at := quarterSpot(quarterNamed(quarter))
	var out []int
	for i, m := range gb.Meeples {
		if m.Active && m.PlayerID == playerID && m.Coord == at.Coord && m.ZoneIndex == at.ZoneIndex {
			out = append(out, i)
		}
	}
	return out
}

// noteWhoScored notes, for a feature that has just scored, whether it scored
// for the current player and for anyone else.
func (gb *GameBoard) noteWhoScored(group *FeatureGroup) {
	s, err := gb.CountKing()
	if err != nil || gb.finishedPoints(group) <= 0 {
		return
	}
	for _, pid := range gb.breakTie(group, gb.majorityOwners(gb.meepleStrength(group))) {
		if pid == gb.Turn.PlayerID {
			s.ScoredSelf = true
		} else {
			s.ScoredOther = true
		}
	}
	_ = gb.saveCountKing(s)
}

// joiners works out who may move meeples onto what this turn has finished.
func (gb *GameBoard) joiners(s CountKingState) []Joiner {
	if len(gb.Tiles) == 0 {
		return nil
	}
	last := gb.Tiles[len(gb.Tiles)-1].Coord
	finished := gb.finishedBy(last)
	for _, placed := range gb.around(last) {
		if zone, _ := placed.Tile.monasteryOn(); zone >= 0 {
			if g := gb.featureAtSpot(MeepleSpot{Coord: placed.Coord, ZoneIndex: zone}); gb.IsMonasteryComplete(g) {
				finished = append(finished, g)
			}
		}
	}
	order := gb.orderFrom(gb.Turn.PlayerID)
	order = append(order[1:], order[0])
	var out []Joiner
	for _, g := range finished {
		quarter := ""
		for _, q := range ckQuarters {
			if q.feature == g.Type {
				quarter = q.name
			}
		}
		if quarter == s.Count || gb.ScoredFeatures[g.ID] || gb.spared(g) {
			continue
		}
		at := g.Zones[0]
		for _, z := range g.Zones {
			if z.Coord == last {
				at = z
			}
		}
		for _, pid := range order {
			if len(gb.inQuarter(pid, quarter)) > 0 {
				out = append(out, Joiner{PlayerID: pid, At: MeepleSpot{Coord: at.Coord, ZoneIndex: at.ZoneIndex}, Quarter: quarter})
			}
		}
	}
	return out
}

func ckStep(gb *GameBoard, stage Stage) (wait bool, _ []ScoringEvent) {
	s, err := gb.CountKing()
	if err != nil {
		return false, nil
	}
	switch stage {
	case StageScoring:
		if !s.Asked {
			s.Asked, s.Joining = true, gb.joiners(s)
		}
		// Someone may have moved their last meeple there onto another feature.
		for len(s.Joining) > 0 && len(gb.inQuarter(s.Joining[0].PlayerID, s.Joining[0].Quarter)) == 0 {
			s.Joining = s.Joining[1:]
		}
		wait = len(s.Joining) > 0
	case StageScored:
		wait = s.CountMoves || s.ScoredOther && !s.ScoredSelf && gb.Players[gb.Turn.PlayerID].Meeples > 0
	default:
		return false, nil
	}
	if !wait {
		if stage == StageScored {
			s.ScoredSelf, s.ScoredOther = false, false
		}
		s.Asked = false
	}
	return gb.saveCountKing(s) == nil && wait, nil
}

func ckMoves(gb *GameBoard) []Move {
	if gb.Turn.Phase != PhaseStep {
		return nil
	}
	s, err := gb.CountKing()
	if err != nil {
		return nil
	}
	pid := gb.Turn.PlayerID
	switch {
	case gb.Turn.Stage == StageScoring && len(s.Joining) > 0:
		j := s.Joining[0]
		move := Move{PlayerID: j.PlayerID, Kind: MoveNoJoin, Coord: j.At.Coord, ZoneIndex: j.At.ZoneIndex, Choice: j.Quarter}
		moves := []Move{move}
		if in := gb.inQuarter(j.PlayerID, j.Quarter); len(in) > 0 {
			move.Kind, move.Meeple = MoveJoin, in[0]
			moves = append(moves, move)
		}
		return moves
	case gb.Turn.Stage == StageScored && s.CountMoves:
		moves := []Move{{PlayerID: pid, Kind: MoveCountStays, Coord: quarterSpot(quarterNamed(s.Count)).Coord, Choice: s.Count}}
		for i, q := range ckQuarters {
			if q.name != s.Count {
				moves = append(moves, Move{PlayerID: pid, Kind: MoveCount, Coord: quarterSpot(i).Coord, Choice: q.name})
			}
		}
		return moves
	case gb.Turn.Stage == StageScored:
		moves := []Move{{PlayerID: pid, Kind: MoveNoQuarter}}
		for i, q := range ckQuarters {
			at := quarterSpot(i)
			moves = append(moves, Move{PlayerID: pid, Kind: MoveQuarter, Coord: at.Coord, ZoneIndex: at.ZoneIndex, Choice: q.name})
		}
		return moves
	}
	return nil
}

func ckDo(gb *GameBoard, m Move) ([]ScoringEvent, error) {
	s, err := gb.CountKing()
	if err != nil {
		return nil, err
	}
	switch m.Kind {
	case MoveNoJoin:
		s.Joining = s.Joining[1:]
	case MoveJoin:
		moved := gb.Meeples[m.Meeple]
		moved.Coord, moved.ZoneIndex = m.Coord, m.ZoneIndex
	case MoveNoQuarter:
		s.ScoredOther = false
	case MoveQuarter:
		gb.putPiece(m.PlayerID, OrdinaryMeeple, m.Coord, m.ZoneIndex)
		s.ScoredOther, s.CountMoves = false, true
	case MoveCount:
		s.Count = m.Choice
		s.CountMoves = false
	case MoveCountStays:
		s.CountMoves = false
	}
	return nil, gb.saveCountKing(s)
}

// ckBeforeFinal sends the meeples in the market out to the fields, unless the
// count is there: for each player in turn, starting on the current player's
// left, as few as win them a share of the most valuable field they can still
// have one in, and so on while they have any left.
func ckBeforeFinal(gb *GameBoard) []ScoringEvent {
	s, err := gb.CountKing()
	if err != nil || s.Count == QuarterMarket {
		return nil
	}
	order := gb.orderFrom(gb.Turn.PlayerID)
	for _, pid := range append(order[1:], order[0]) {
		for {
			in := gb.inQuarter(pid, QuarterMarket)
			best, need, worth := (*FeatureGroup)(nil), 0, 0.0
			for _, field := range gb.featuresInBoardOrder() {
				if field.Type != FeatureField {
					continue
				}
				value := len(gb.finishedCitiesBeside(field)) * gb.scoring().FieldCity
				strength := gb.meepleStrength(field)
				most := 1
				for other, n := range strength {
					if other != pid {
						most = max(most, n)
					}
				}
				n := most - strength[pid]
				if n < 1 || n > len(in) || value == 0 {
					continue
				}
				if each := float64(value) / float64(n); each > worth {
					best, need, worth = field, n, each
				}
			}
			if best == nil {
				break
			}
			for _, i := range in[:need] {
				gb.Meeples[i].Coord, gb.Meeples[i].ZoneIndex = best.Zones[0].Coord, best.Zones[0].ZoneIndex
			}
		}
	}
	return nil
}

// CountIsIn is where the count stands, for a front end to draw him, or false
// if the game has none.
func (gb *GameBoard) CountIsIn() (Coord, bool) {
	s, err := gb.CountKing()
	i := quarterNamed(s.Count)
	if err != nil || i < 0 {
		return Coord{}, false
	}
	return quarterSpot(i).Coord, true
}

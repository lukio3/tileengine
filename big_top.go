package tileengine

import "slices"

// The big top expansion: 20 tiles with a site for a circus or for acrobats,
// a big top that travels between the circuses, a ringmistress for each
// player and two more ordinary meeples each. In short:
//
//   - Circus sites: a turn that puts one down ends, once its features are
//     scored, with the big top moving there. The show it leaves behind
//     scores: a token is turned over, worth 1 to 7, and every player scores
//     that much for each meeple of theirs, of any kind, in the 3x3 square
//     round the site. No meeple goes home. The last show scores as the game
//     ends, before anything else.
//   - Acrobats: in the meeple step, an ordinary meeple may go on an acrobat
//     site on the tile just placed or on one of the 8 tiles round it
//     (MoveAcrobat). Three make a pyramid, anyone's, and no more fit.
//   - Pyramids: in a later turn, instead of placing a meeple, a player with
//     an acrobat in a finished pyramid may score it (MovePyramid): 5 points
//     for each acrobat to its owner, and they all go home. At the end of the
//     game every acrobat still on a site scores 5.
//   - Ringmistress: goes down like an ordinary meeple, with PlacePiece, and
//     counts as one. When her feature is scored, during play or at the end,
//     her owner also scores 2 points for each site in the 3x3 square round
//     her.
//
// Sites are zones of their own (FeatureCircus, FeatureAcrobats). Roads end at
// them. An acrobat is a Meeple on the site's zone.
//
// Switch it on with GameConfig.Expansions:
//
//	cfg.Expansions = []ExpansionRef{BigTopExpansion().Ref()}
const (
	// BigTopExpansionID names the expansion in GameConfig.Expansions.
	BigTopExpansionID = "big-top"
	// BigTopVersion is the expansion's current version.
	BigTopVersion = 1
	// Ringmistress is the kind of the ringmistress, for PlacePiece,
	// Player.Supply and Meeple.Type.
	Ringmistress = "ringmistress"

	// The kinds of Move the expansion offers in the meeple step. Coord and
	// ZoneIndex are the acrobat site.
	MoveAcrobat = "acrobat"
	MovePyramid = "pyramid"

	pyramidSize        = 3
	acrobatPoints      = 5
	ringmistressPoints = 2
)

// showTokens is how many tokens there are of each value.
var showTokens = [8]int{1: 1, 3: 4, 4: 5, 5: 3, 6: 2, 7: 1}

// BigTopExpansion returns the big top expansion, as registered under
// BigTopExpansionID.
func BigTopExpansion() *Expansion {
	return bigTopExpansion
}

var bigTopExpansion = &Expansion{
	ID:           BigTopExpansionID,
	Version:      BigTopVersion,
	Tiles:        btTiles,
	Pieces:       []PieceKind{{ID: Ringmistress, PerPlayer: 1, Weight: 1}},
	ExtraMeeples: 2,
	Rules: ExpansionRules{
		AfterPlace:    btAfterPlace,
		Step:          btStep,
		Moves:         btMoves,
		Do:            btDo,
		FeatureScored: btFeatureScored,
		BeforeFinal:   btBeforeFinal,
		GameEnd:       btGameEnd,
	},
}

func init() {
	RegisterExpansion(bigTopExpansion)
}

// BigTopState is what the expansion saves with a game, under its ID in
// GameBoard.ExpansionState.
type BigTopState struct {
	// At is the big top's tile, or nil while no circus site is placed.
	At *Coord `json:"at,omitempty"`
	// Next is the site the big top moves to as this turn ends, or nil.
	Next *Coord `json:"next,omitempty"`
	// Shows lists the shows that have scored, in order.
	Shows []Show `json:"shows,omitempty"`
}

// Show is a circus that has scored: its tile, and the token under it.
type Show struct {
	At    Coord `json:"at"`
	Value int   `json:"value"`
}

// BigTop returns the expansion's saved state: the zero state if the game
// doesn't use the expansion or nothing has happened yet.
func (gb *GameBoard) BigTop() (BigTopState, error) {
	var s BigTopState
	_, err := gb.LoadExpansionState(BigTopExpansionID, &s)
	return s, err
}

func (gb *GameBoard) saveBigTop(s BigTopState) error {
	if s.At == nil && s.Next == nil && len(s.Shows) == 0 {
		return gb.SaveExpansionState(BigTopExpansionID, nil)
	}
	return gb.SaveExpansionState(BigTopExpansionID, s)
}

// siteOn is the zone index of a site of this type on t, or -1.
func (t Tile) siteOn(f Feature) int {
	return slices.IndexFunc(t.Zones, func(z FeatureZone) bool { return z.Type == f })
}

func btAfterPlace(gb *GameBoard, coord Coord, tile Tile) error {
	if tile.siteOn(FeatureCircus) < 0 {
		return nil
	}
	s, err := gb.BigTop()
	if err != nil {
		return err
	}
	s.Next = &coord
	return gb.saveBigTop(s)
}

// btStep moves the big top to a new site once the turn's features are
// scored, and scores the show it leaves.
func btStep(gb *GameBoard, stage Stage) (bool, []ScoringEvent) {
	if stage != StageScored {
		return false, nil
	}
	s, err := gb.BigTop()
	if err != nil || s.Next == nil {
		return false, nil
	}
	var events []ScoringEvent
	if s.At != nil {
		events = gb.scoreShow(&s, false)
	}
	s.At, s.Next = s.Next, nil
	_ = gb.saveBigTop(s)
	return false, events
}

// scoreShow turns over the token under the big top and scores it.
func (gb *GameBoard) scoreShow(s *BigTopState, final bool) []ScoringEvent {
	left, total := showTokens, 0
	for _, show := range s.Shows {
		left[show.Value]--
	}
	for _, n := range left {
		total += n
	}
	if total == 0 {
		return nil // more sites than tokens
	}
	value := 0
	for pick := gb.chance("show").Intn(total); value < len(left)-1; value++ {
		if pick < left[value] {
			break
		}
		pick -= left[value]
	}
	s.Shows = append(s.Shows, Show{At: *s.At, Value: value})

	watching := map[string]int{}
	for _, m := range gb.Meeples {
		if dx, dy := m.Coord.X-s.At.X, m.Coord.Y-s.At.Y; m.Active && dx*dx <= 1 && dy*dy <= 1 && !gb.inGreatCity(m) {
			watching[m.PlayerID]++
		}
	}
	var events []ScoringEvent
	for _, pid := range gb.orderFrom(gb.Turn.PlayerID) {
		if watching[pid] > 0 {
			e := gb.award(pid, "show", value*watching[pid], final)
			e.MeepleCoord = *s.At
			events = append(events, e)
		}
	}
	return events
}

// acrobatsOn lists the acrobats on the site at c.
func (gb *GameBoard) acrobatsOn(c Coord, zone int) []*Meeple {
	var out []*Meeple
	for _, m := range gb.Meeples {
		if m.Active && m.Coord == c && m.ZoneIndex == zone {
			out = append(out, m)
		}
	}
	return out
}

func btMoves(gb *GameBoard) []Move {
	if gb.Turn.Phase != PhaseMeeple || gb.LastPlacedTile == nil {
		return nil
	}
	pid := gb.Turn.PlayerID
	player, ok := gb.Players[pid]
	if !ok {
		return nil
	}
	var moves []Move
	if player.Meeples > 0 {
		for _, placed := range gb.around(*gb.LastPlacedTile) {
			if zone := placed.Tile.siteOn(FeatureAcrobats); zone >= 0 && len(gb.acrobatsOn(placed.Coord, zone)) < pyramidSize {
				moves = append(moves, Move{PlayerID: pid, Kind: MoveAcrobat, Coord: placed.Coord, ZoneIndex: zone})
			}
		}
	}
	for _, placed := range gb.Tiles {
		zone := placed.Tile.siteOn(FeatureAcrobats)
		if zone < 0 {
			continue
		}
		acrobats := gb.acrobatsOn(placed.Coord, zone)
		if len(acrobats) == pyramidSize && slices.ContainsFunc(acrobats, func(m *Meeple) bool { return m.PlayerID == pid }) {
			moves = append(moves, Move{PlayerID: pid, Kind: MovePyramid, Coord: placed.Coord, ZoneIndex: zone})
		}
	}
	return moves
}

func btDo(gb *GameBoard, m Move) ([]ScoringEvent, error) {
	if m.Kind == MoveAcrobat {
		gb.putPiece(m.PlayerID, OrdinaryMeeple, m.Coord, m.ZoneIndex)
		gb.endMeepleStep()
		return nil, nil
	}
	acrobats := gb.acrobatsOn(m.Coord, m.ZoneIndex)
	events := gb.scoreAcrobats(acrobats, m.PlayerID, false)
	for _, a := range acrobats {
		gb.sendHome(a)
	}
	gb.endMeepleStep()
	return events, nil
}

// scoreAcrobats scores these acrobats, on one site, for their owners.
func (gb *GameBoard) scoreAcrobats(acrobats []*Meeple, first string, final bool) []ScoringEvent {
	var events []ScoringEvent
	for _, pid := range gb.orderFrom(first) {
		n := 0
		for _, a := range acrobats {
			if a.PlayerID == pid {
				n++
			}
		}
		if n > 0 {
			e := gb.award(pid, "acrobats", n*acrobatPoints, final)
			e.MeepleCoord, e.MeepleZoneIndex = acrobats[0].Coord, acrobats[0].ZoneIndex
			events = append(events, e)
		}
	}
	return events
}

// btFeatureScored scores the sites round a ringmistress whose feature has
// just been scored.
func btFeatureScored(gb *GameBoard, group *FeatureGroup, final bool) []ScoringEvent {
	var events []ScoringEvent
	for _, m := range group.Meeples {
		if !m.Active || m.Type != Ringmistress {
			continue
		}
		sites := 0
		for _, placed := range gb.around(m.Coord) {
			if placed.Tile.siteOn(FeatureCircus) >= 0 || placed.Tile.siteOn(FeatureAcrobats) >= 0 {
				sites++
			}
		}
		if e := gb.award(m.PlayerID, "ringmistress", sites*ringmistressPoints, final); e != nil && sites > 0 {
			e.FeatureZones, e.MeepleCoord, e.MeepleZoneIndex = group.Zones, m.Coord, m.ZoneIndex
			events = append(events, e)
		}
	}
	return events
}

// btBeforeFinal scores the last show.
func btBeforeFinal(gb *GameBoard) []ScoringEvent {
	s, err := gb.BigTop()
	if err != nil || s.At == nil {
		return nil
	}
	events := gb.scoreShow(&s, true)
	s.At = nil
	_ = gb.saveBigTop(s)
	return events
}

// btGameEnd scores the acrobats still on their sites.
func btGameEnd(gb *GameBoard) []ScoringEvent {
	var events []ScoringEvent
	for _, placed := range gb.Tiles {
		if zone := placed.Tile.siteOn(FeatureAcrobats); zone >= 0 {
			if acrobats := gb.acrobatsOn(placed.Coord, zone); len(acrobats) > 0 {
				events = append(events, gb.scoreAcrobats(acrobats, gb.Order[0], true)...)
			}
		}
	}
	return events
}

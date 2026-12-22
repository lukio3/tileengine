package tileengine

import "slices"

// The abbey and mayor expansion: 12 land tiles, and for each player a mayor,
// a messenger, a scarecrow and a town hall tile. In short:
//
//   - Mayor: goes down with PlacePiece in any city on the tile just placed,
//     even one that is taken. He counts for nothing when players share it, so
//     he scores only where nobody has a meeple. When a tile surrounds his
//     tile on all four sides, his owner may first swap one opponent's
//     ordinary meeple in the city for one of their own (MoveFavor), and he
//     goes home either way.
//   - Scarecrow: goes down the same way in any field. He counts for nothing
//     while he stands. When a tile surrounds his tile on all four sides his
//     owner may lay him down, and he counts as a farmer from then on
//     (MoveLieDown), put an ordinary meeple there in his place (MoveFarmer),
//     or take him back (MoveScarecrowHome).
//   - Messenger: a meeple for roads. Once his road is finished and scored he
//     may ride on (MoveRide) to an unfinished road that ends at the same
//     crossing, village, monastery or site, or into an unfinished city at the
//     road's end, taken or not. Otherwise he comes home.
//   - Town hall: placed instead of the tile in the rack (MoveTownHall), next
//     to any tile, whatever that shows. It closes the cities and roads it
//     touches, joins nothing, and takes no meeple. A monastery needs its 8
//     tiles as ever but gets no point for a town hall. Mayors on the four
//     tiles beside it go home at once, with no swap. The game goes on until
//     every town hall is down.
//
// Switch it on with GameConfig.Expansions:
//
//	cfg.Expansions = []ExpansionRef{AbbeyMayorExpansion().Ref()}
const (
	// AbbeyMayorExpansionID names the expansion in GameConfig.Expansions.
	AbbeyMayorExpansionID = "abbey-mayor"
	// AbbeyMayorVersion is the expansion's current version.
	AbbeyMayorVersion = 1
	// TownHallTileID is the ID of every town hall tile. PlacedTile.PlacedBy
	// says whose it is.
	TownHallTileID = "am-town-hall"

	// The kinds of its pieces, for PlacePiece, Player.Supply and Meeple.Type.
	Mayor     = "mayor"
	Messenger = "messenger"
	Scarecrow = "scarecrow"

	// The kinds of Move the expansion offers. MoveTownHall is open while a
	// tile is to be placed, at Coord. For the others the turn waits. Meeple is
	// the piece they are about: for MoveFavor it is the opponent's meeple to
	// swap out. MoveRide's Coord and ZoneIndex say where to; the messenger is
	// off the board by then, so its Meeple and MoveMessengerHome's is the one
	// he was.
	MoveTownHall      = "town_hall"
	MoveFavor         = "favor"
	MoveMayorHome     = "mayor_home"
	MoveLieDown       = "lie_down"
	MoveFarmer        = "farmer"
	MoveScarecrowHome = "scarecrow_home"
	MoveRide          = "ride"
	MoveMessengerHome = "messenger_home"
)

// AbbeyMayorExpansion returns the abbey and mayor expansion, as registered
// under AbbeyMayorExpansionID.
func AbbeyMayorExpansion() *Expansion {
	return abbeyMayorExpansion
}

var abbeyMayorExpansion = &Expansion{
	ID:      AbbeyMayorExpansionID,
	Version: AbbeyMayorVersion,
	Tiles:   amTiles,
}

func init() {
	// Set here because the rules refer back to the expansion.
	abbeyMayorExpansion.Pieces = []PieceKind{
		{ID: Mayor, PerPlayer: 1, Features: []Feature{FeatureCity}, Joins: true},
		{ID: Messenger, PerPlayer: 1, Weight: 1, Features: []Feature{FeatureRoad}},
		{ID: Scarecrow, PerPlayer: 1, Features: []Feature{FeatureField}, Joins: true, Strength: amScarecrowStrength},
	}
	abbeyMayorExpansion.Rules = ExpansionRules{
		AfterPlace:    amAfterPlace,
		Holds:         amHolds,
		Step:          amStep,
		Moves:         amMoves,
		Do:            amDo,
		PieceHome:     amPieceHome,
		FeatureScored: amFeatureScored,
		FeaturePoints: amFeaturePoints,
	}
	RegisterExpansion(abbeyMayorExpansion)
}

// AbbeyMayorState is what the expansion saves with a game, under its ID in
// GameBoard.ExpansionState.
type AbbeyMayorState struct {
	// TownHalls lists the players who have placed their town hall, in the
	// order they did.
	TownHalls []string `json:"townHalls,omitempty"`
	// LyingDown lists the scarecrows who lie down, as indices in
	// GameBoard.Meeples.
	LyingDown []int `json:"lyingDown,omitempty"`
	// Riders are the messengers whose road has just scored and who may still
	// ride on.
	Riders []Rider `json:"riders,omitempty"`
}

// Rider is a messenger at the end of his road.
type Rider struct {
	Meeple int `json:"meeple"` // his index in GameBoard.Meeples while he was on it
	// Ends are the zones of his road that end on their tile.
	Ends []MeepleSpot `json:"ends"`
}

// AbbeyMayor returns the expansion's saved state: the zero state if the game
// doesn't use the expansion or nothing has happened yet.
func (gb *GameBoard) AbbeyMayor() (AbbeyMayorState, error) {
	var s AbbeyMayorState
	_, err := gb.LoadExpansionState(AbbeyMayorExpansionID, &s)
	return s, err
}

func (gb *GameBoard) saveAbbeyMayor(s AbbeyMayorState) error {
	if len(s.TownHalls) == 0 && len(s.LyingDown) == 0 && len(s.Riders) == 0 {
		return gb.SaveExpansionState(AbbeyMayorExpansionID, nil)
	}
	return gb.SaveExpansionState(AbbeyMayorExpansionID, s)
}

// amScarecrowStrength is 1 for a scarecrow lying down and 0 for one standing.
func amScarecrowStrength(gb *GameBoard, m *Meeple) int {
	if s, err := gb.AbbeyMayor(); err == nil && slices.Contains(s.LyingDown, slices.Index(gb.Meeples, m)) {
		return 1
	}
	return 0
}

func amPieceHome(gb *GameBoard, m *Meeple) {
	if m.Type != Scarecrow {
		return
	}
	s, err := gb.AbbeyMayor()
	if at := slices.Index(s.LyingDown, slices.Index(gb.Meeples, m)); err == nil && at >= 0 {
		s.LyingDown = slices.Delete(s.LyingDown, at, at+1)
		_ = gb.saveAbbeyMayor(s)
	}
}

// townHallSpots lists where playerID may put their town hall now, if they
// still have it.
func (gb *GameBoard) townHallSpots(playerID string) []ValidPlacement {
	s, err := gb.AbbeyMayor()
	if err != nil || slices.Contains(s.TownHalls, playerID) {
		return nil
	}
	return gb.GetValidPlacementsForTile(amTiles[TownHallTileID])
}

func amHolds(gb *GameBoard, playerID string) bool {
	return len(gb.townHallSpots(playerID)) > 0
}

// amAfterPlace sends the mayors beside a new town hall home.
func amAfterPlace(gb *GameBoard, coord Coord, tile Tile) error {
	if tile.ID != TownHallTileID {
		return nil
	}
	for _, m := range gb.Meeples {
		if m.Active && m.Type == Mayor && nextTo(m.Coord, coord) {
			gb.sendHome(m)
		}
	}
	return nil
}

// nextTo reports whether two places share a side.
func nextTo(a, b Coord) bool {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx+dy*dy == 1
}

// surrounded lists the mayors and standing scarecrows whose tile the one
// just placed has surrounded on all four sides, as indices in Meeples: the
// current player's first, then the others' in turn order.
func (gb *GameBoard) surrounded(s AbbeyMayorState) []int {
	if gb.LastPlacedTile == nil {
		return nil
	}
	var out []int
	for _, pid := range gb.orderFrom(gb.Turn.PlayerID) {
		for i, m := range gb.Meeples {
			if !m.Active || m.PlayerID != pid || m.Type != Mayor && m.Type != Scarecrow ||
				!nextTo(m.Coord, *gb.LastPlacedTile) || slices.Contains(s.LyingDown, i) {
				continue
			}
			all := true
			for _, d := range sides {
				_, there := gb.tileMap[m.Coord.neighbor(d)]
				all = all && there
			}
			if all {
				out = append(out, i)
			}
		}
	}
	return out
}

func amStep(gb *GameBoard, stage Stage) (wait bool, _ []ScoringEvent) {
	if stage != StagePlaced && stage != StageScored {
		return false, nil
	}
	for {
		moves := amMoves(gb)
		if len(moves) != 1 {
			return len(moves) > 0, nil
		}
		// There is nothing to choose: whoever it is goes home.
		if _, err := amDo(gb, moves[0]); err != nil {
			return false, nil
		}
	}
}

func amMoves(gb *GameBoard) []Move {
	s, err := gb.AbbeyMayor()
	if err != nil {
		return nil
	}
	var moves []Move
	switch {
	case gb.Turn.Phase == PhasePlace:
		for _, o := range gb.townHallSpots(gb.Turn.PlayerID) {
			moves = append(moves, Move{PlayerID: gb.Turn.PlayerID, Kind: MoveTownHall, Coord: o.Coord})
		}
	case gb.Turn.Phase != PhaseStep:
	case gb.Turn.Stage == StagePlaced:
		pieces := gb.surrounded(s)
		if len(pieces) == 0 {
			return nil
		}
		m := gb.Meeples[pieces[0]]
		move := func(kind string, meeple int) {
			at := gb.Meeples[meeple]
			moves = append(moves, Move{PlayerID: m.PlayerID, Kind: kind, Meeple: meeple, Coord: at.Coord, ZoneIndex: at.ZoneIndex})
		}
		hasMeeple := gb.Players[m.PlayerID].Meeples > 0
		if m.Type == Scarecrow {
			move(MoveLieDown, pieces[0])
			if hasMeeple {
				move(MoveFarmer, pieces[0])
			}
			move(MoveScarecrowHome, pieces[0])
			break
		}
		move(MoveMayorHome, pieces[0])
		for _, other := range gb.featureOf(m).Meeples {
			if hasMeeple && other.Active && other.Type == OrdinaryMeeple && other.PlayerID != m.PlayerID {
				move(MoveFavor, slices.Index(gb.Meeples, other))
			}
		}
	case gb.Turn.Stage == StageScored && len(s.Riders) > 0:
		r := s.Riders[0]
		m := gb.Meeples[r.Meeple]
		moves = append(moves, Move{PlayerID: m.PlayerID, Kind: MoveMessengerHome, Meeple: r.Meeple, Coord: m.Coord, ZoneIndex: m.ZoneIndex})
		for _, spot := range gb.beyond(r.Ends) {
			moves = append(moves, Move{PlayerID: m.PlayerID, Kind: MoveRide, Meeple: r.Meeple, Coord: spot.Coord, ZoneIndex: spot.ZoneIndex})
		}
	}
	return moves
}

func amDo(gb *GameBoard, m Move) ([]ScoringEvent, error) {
	s, err := gb.AbbeyMayor()
	if err != nil {
		return nil, err
	}
	switch m.Kind {
	case MoveTownHall:
		if err := gb.placeOwnTile(m.Coord, amTiles[TownHallTileID]); err != nil {
			return nil, err
		}
		if s, err = gb.AbbeyMayor(); err != nil { // placing it may have changed it
			return nil, err
		}
		s.TownHalls = append(s.TownHalls, m.PlayerID)
		return nil, gb.saveAbbeyMayor(s)
	case MoveLieDown:
		s.LyingDown = append(s.LyingDown, m.Meeple)
		return nil, gb.saveAbbeyMayor(s)
	case MoveMayorHome, MoveScarecrowHome:
		gb.sendHome(gb.Meeples[m.Meeple])
	case MoveFarmer:
		gb.sendHome(gb.Meeples[m.Meeple])
		gb.putPiece(m.PlayerID, OrdinaryMeeple, m.Coord, m.ZoneIndex)
	case MoveFavor:
		mayor := gb.Meeples[gb.surrounded(s)[0]]
		gb.sendHome(gb.Meeples[m.Meeple])
		gb.putPiece(m.PlayerID, OrdinaryMeeple, m.Coord, m.ZoneIndex)
		gb.sendHome(mayor)
	case MoveRide, MoveMessengerHome:
		s.Riders = s.Riders[1:]
		if err := gb.saveAbbeyMayor(s); err != nil {
			return nil, err
		}
		if m.Kind == MoveRide {
			gb.putPiece(m.PlayerID, Messenger, m.Coord, m.ZoneIndex)
		}
	}
	return nil, nil
}

// amFeatureScored notes the messengers on a road that has just scored, who
// go home with everyone else there and may then ride on.
func amFeatureScored(gb *GameBoard, group *FeatureGroup, final bool) []ScoringEvent {
	if final || group.Type != FeatureRoad {
		return nil
	}
	s, err := gb.AbbeyMayor()
	if err != nil {
		return nil
	}
	var ends []MeepleSpot
	for _, z := range group.Zones {
		if len(gb.tileMap[z.Coord].Tile.Zones[z.ZoneIndex].Edges) == 1 {
			ends = append(ends, MeepleSpot{Coord: z.Coord, ZoneIndex: z.ZoneIndex})
		}
	}
	n := len(s.Riders)
	for _, m := range group.Meeples {
		if m.Active && m.Type == Messenger {
			s.Riders = append(s.Riders, Rider{Meeple: slices.Index(gb.Meeples, m), Ends: ends})
		}
	}
	if len(s.Riders) == n {
		return nil
	}
	order := gb.orderFrom(gb.Turn.PlayerID)
	slices.SortStableFunc(s.Riders, func(a, b Rider) int {
		return slices.Index(order, gb.Meeples[a.Meeple].PlayerID) - slices.Index(order, gb.Meeples[b.Meeple].PlayerID)
	})
	_ = gb.saveAbbeyMayor(s)
	return nil
}

// beyond lists where a messenger may ride from the ends of his road: the
// unfinished roads that end at the same place, and the unfinished city a
// road's end leads into.
func (gb *GameBoard) beyond(ends []MeepleSpot) []MeepleSpot {
	var out []MeepleSpot
	for _, end := range ends {
		tile := gb.tileMap[end.Coord].Tile
		for _, zi := range tile.meetsAt(end.ZoneIndex) {
			spot := MeepleSpot{Coord: end.Coord, ZoneIndex: zi}
			if slices.Contains(ends, spot) || slices.Contains(out, spot) || gb.isFeatureFinished(gb.featureAtSpot(spot)) {
				continue
			}
			out = append(out, spot)
		}
	}
	return out
}

// meetsAt lists what the road in zone zi, which ends on this tile, ends at:
// the city whose gate it leads to, or else the other roads that end here
// too, at a crossing, village, monastery or site.
//
// Tiles don't say outright where a road ends. It ends at a city if it parts
// two fields that both lie against that city, and there is nothing else in
// the middle of the tile for it to end at.
func (t Tile) meetsAt(zi int) []int {
	side := t.Zones[zi].Edges[0].BaseDirection()
	var roads, beside []int
	middle := false
	for i, z := range t.Zones {
		switch {
		case z.Type == FeatureRoad && i != zi && len(z.Edges) == 1:
			roads = append(roads, i)
		case z.Type == FeatureField && slices.ContainsFunc(z.Edges, func(e EdgeSegment) bool { return e.BaseDirection() == side }):
			beside = append(beside, i)
		case z.Type == FeatureMonastery || z.Type == FeatureAcrobats || z.Type == FeatureCircus || z.Type == FeatureTower:
			middle = true
		}
	}
	if !middle && len(beside) == 2 {
		for i, z := range t.Zones {
			if z.Type == FeatureCity && t.touches(beside[0], i) && t.touches(beside[1], i) {
				return []int{i}
			}
		}
	}
	return roads
}

// touches reports whether a field on this tile lies against a city on it.
func (t Tile) touches(field, city int) bool {
	alone := &GameBoard{Tiles: []PlacedTile{{Tile: t}}}
	alone.RebuildTileMap()
	group := func(zi int) *FeatureGroup {
		return &FeatureGroup{Type: t.Zones[zi].Type, Zones: []FeatureZoneCoord{{ZoneIndex: zi}}}
	}
	return len(alone.getTouchedCompletedCitiesFrom(group(field), []*FeatureGroup{group(city)})) > 0
}

// amFeaturePoints takes back a monastery's points for the town halls round
// it.
func amFeaturePoints(gb *GameBoard, group *FeatureGroup, _ bool, points int) int {
	if group.Type != FeatureMonastery {
		return points
	}
	for _, placed := range gb.around(group.Zones[0].Coord) {
		if placed.Tile.ID == TownHallTileID {
			points -= gb.scoring().OpenMonasteryTile
		}
	}
	return max(points, 0)
}

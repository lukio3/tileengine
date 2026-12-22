package tileengine

import (
	"math"
	"slices"
)

// The bridges, castles and bazaars expansion: 12 tiles, and 12 bridges, 6
// castles and 6 barns that anyone may build with while they last. In short:
//
//   - Bridge: a tile with nothing but field on two opposite sides may be
//     placed with one of them against an open road. A bridge then carries the
//     road straight across it, over whatever is there, without parting the
//     fields. The tile on the board has it as one more road zone, its last,
//     with BonusBridge. No tile has two, and two never touch. A road scores 3
//     points for each bridge when it is finished, and 1 at the end of the game
//     if it isn't, beside 1 for each tile where it runs on the ground.
//   - Castle: whoever's tile finishes a city of exactly two segments may
//     build one on it (MoveCastle), if there is nobody there but at most an
//     ordinary meeple. The city then doesn't score. A meeple in it stays, as a
//     maiden; if it is empty, one may be placed there in the same turn. In a
//     later turn a player may take a maiden of theirs home instead of placing
//     a meeple (MoveRecall), and scores 1 point for each meeple in any city or
//     castle, that maiden included.
//   - Barn: whoever's tile completes a corner where four tiles meet with
//     nothing but field, all of it a field where they have a farmer, may
//     build one there (MoveBarn) and move a farmer of theirs onto it. Once
//     their meeple step is over they score 1 point for each farmer on the
//     board. A farmer moves onto only one barn, and is still a farmer.
//   - A player builds one thing in a turn at most.
//   - Bazaar: a tile with one starts an auction (see MoveOffer).
//
// Switch it on with GameConfig.Expansions:
//
//	cfg.Expansions = []ExpansionRef{BridgesCastlesExpansion().Ref()}
const (
	// BridgesCastlesExpansionID names the expansion in GameConfig.Expansions.
	BridgesCastlesExpansionID = "bridges-castles-bazaars"
	// BridgesCastlesVersion is the expansion's current version.
	BridgesCastlesVersion = 1

	// The kinds of Move the expansion offers. The turn waits for one of the
	// first three when there is something to build. A castle goes on the city
	// at Coord and ZoneIndex. A barn goes on the top right corner of the tile
	// at Coord, and Meeple is the farmer to move there. MoveRecall is open in
	// the meeple step, with Meeple the maiden.
	MoveNoBuilding = "no_building"
	MoveCastle     = "castle"
	MoveBarn       = "barn"
	MoveRecall     = "recall"

	SymbolBazaar TileSymbol = "bazaar"

	bridgeCount = 12
	castleCount = 6
	barnCount   = 6
	// bridgePoints is what a bridge scores on a finished road.
	bridgePoints = 3
)

// BridgesCastlesExpansion returns the bridges, castles and bazaars
// expansion, as registered under BridgesCastlesExpansionID.
func BridgesCastlesExpansion() *Expansion {
	return bridgesCastlesExpansion
}

var bridgesCastlesExpansion = &Expansion{
	ID:      BridgesCastlesExpansionID,
	Version: BridgesCastlesVersion,
	Tiles:   bcTiles,
	Marks:   bcMarks,
}

func init() {
	// Set here because the rules refer back to the expansion.
	bridgesCastlesExpansion.Rules = ExpansionRules{
		Adapt:         bcAdapt,
		Spares:        bcSpares,
		Step:          bcStep,
		Moves:         bcMoves,
		Do:            bcDo,
		FeaturePoints: bcFeaturePoints,
	}
	RegisterExpansion(bridgesCastlesExpansion)
}

// BridgesCastlesState is what the expansion saves with a game, under its ID
// in GameBoard.ExpansionState. The bridges are on the tiles themselves.
type BridgesCastlesState struct {
	// Castles lists a zone of each city with a castle on it.
	Castles []MeepleSpot `json:"castles,omitempty"`
	Barns   []Barn       `json:"barns,omitempty"`
	// Chosen is set once this turn's player has built something or chosen
	// not to.
	Chosen bool `json:"chosen,omitempty"`
	// BarnScores is set while a barn built this turn hasn't scored yet.
	BarnScores bool `json:"barnScores,omitempty"`
	// NewMaiden is the meeple that became a maiden this turn, as an index in
	// GameBoard.Meeples. She can't be taken home yet.
	NewMaiden *int `json:"newMaiden,omitempty"`
	// Auction is the auction under way, if there is one, and Quiet is how
	// many turns must end before a bazaar starts another.
	Auction *Auction `json:"auction,omitempty"`
	Quiet   int      `json:"quiet,omitempty"`
}

// Barn is a barn on the top right corner of the tile at Coord.
type Barn struct {
	Coord  Coord `json:"coord"`
	Meeple int   `json:"meeple"` // the farmer on it, as an index in GameBoard.Meeples
}

// BridgesCastles returns the expansion's saved state: the zero state if the
// game doesn't use the expansion or nothing has been built yet.
func (gb *GameBoard) BridgesCastles() (BridgesCastlesState, error) {
	var s BridgesCastlesState
	_, err := gb.LoadExpansionState(BridgesCastlesExpansionID, &s)
	return s, err
}

func (gb *GameBoard) saveBridgesCastles(s BridgesCastlesState) error {
	if len(s.Castles) == 0 && len(s.Barns) == 0 && !s.Chosen && s.Auction == nil && s.Quiet == 0 {
		return gb.SaveExpansionState(BridgesCastlesExpansionID, nil)
	}
	return gb.SaveExpansionState(BridgesCastlesExpansionID, s)
}

// BridgesLeft is how many bridges are still to be built.
func (gb *GameBoard) BridgesLeft() int {
	left := bridgeCount
	for _, placed := range gb.Tiles {
		if placed.Tile.bridge() >= 0 {
			left--
		}
	}
	return left
}

// bridge is the zone of t that runs over a bridge, or -1.
func (t Tile) bridge() int {
	return slices.IndexFunc(t.Zones, func(z FeatureZone) bool { return z.Bonus != nil && z.Bonus.Type == BonusBridge })
}

// bcAdapt puts a bridge on a tile that would carry an open road on with one.
func bcAdapt(gb *GameBoard, coord Coord, tile Tile) (Tile, bool) {
	if tile.fitsAll() {
		return tile, false
	}
	for _, axis := range [2][2]Direction{{West, East}, {North, South}} {
		meets, blocked := false, false
		for _, d := range axis {
			placed, ok := gb.tileMap[coord.neighbor(d)]
			if !ok {
				continue
			}
			for i, z := range placed.Tile.Zones {
				if z.Type == FeatureRoad && slices.Contains(z.Edges, midOf(oppositeSide(d))) {
					meets = true
					blocked = blocked || i == placed.Tile.bridge()
				}
			}
		}
		if !meets || blocked || gb.BridgesLeft() <= 0 {
			continue
		}
		if bridged, ok := tile.withBridge(axis); ok && gb.fitsAt(coord, bridged) == nil {
			return bridged, true
		}
	}
	return tile, false
}

func midOf(d Direction) EdgeSegment {
	switch d {
	case North:
		return NorthMid
	case East:
		return EastMid
	case South:
		return SouthMid
	}
	return WestMid
}

// withBridge is t with a bridge from one side to the other, if both show
// nothing but field and it has none yet. The zones there keep the rest of
// each side.
func (t Tile) withBridge(axis [2]Direction) (Tile, bool) {
	if t.bridge() >= 0 {
		return t, false
	}
	zones := make([]FeatureZone, len(t.Zones), len(t.Zones)+1)
	for i, z := range t.Zones {
		z.Edges = slices.Clone(z.Edges)
		zones[i] = z
	}
	for _, d := range axis {
		if p := t.sideProfile(d); p.full && p.fullType != FeatureField || !p.full && p.types != [3]Feature{FeatureField, FeatureField, FeatureField} {
			return t, false
		}
		full, mid := map[Direction]EdgeSegment{North: NorthFull, East: EastFull, South: SouthFull, West: WestFull}[d], midOf(d)
		opened := false
		for i := range zones {
			if at := slices.Index(zones[i].Edges, full); at >= 0 {
				a, b := cornersOf(d)
				zones[i].Edges = slices.Replace(zones[i].Edges, at, at+1, a, b)
				opened = true
			} else if at := slices.Index(zones[i].Edges, mid); at >= 0 {
				zones[i].Edges = slices.Delete(zones[i].Edges, at, at+1)
				opened = true
			}
		}
		if !opened { // a side split between two fields
			return t, false
		}
	}
	x, y := t.bridgeSpot(axis[0] == West)
	t.Zones = append(zones, FeatureZone{Type: FeatureRoad, Edges: []EdgeSegment{midOf(axis[0]), midOf(axis[1])}, X: x, Y: y,
		Bonus: &ZoneBonus{Type: BonusBridge, X: 50, Y: 50}})
	return t, true
}

// cornersOf are the segments at either end of a side.
func cornersOf(d Direction) (a, b EdgeSegment) {
	switch d {
	case North:
		return NorthWest, NorthEast
	case East:
		return EastNorth, EastSouth
	case South:
		return SouthWest, SouthEast
	}
	return WestNorth, WestSouth
}

// bridgeSpot is where a meeple stands on the bridge: as far as it can be
// from the tile's other spots. Like every spot it is given for the unturned
// tile, on which a bridge from west to east may run from north to south.
func (t Tile) bridgeSpot(westEast bool) (x, y float64) {
	across := westEast == (t.Rotation%180 == 0)
	best := -1.0
	for _, at := range []float64{50, 30, 70, 12, 88} {
		px, py := 50.0, at
		if across {
			px, py = at, 50.0
		}
		nearest := math.Inf(1)
		for _, z := range t.Zones {
			nearest = min(nearest, math.Hypot(z.X-px, z.Y-py))
		}
		if nearest > best {
			x, y, best = px, py, nearest
		}
	}
	return x, y
}

// bcFeaturePoints scores the bridges of a road. The points it is given
// count 1 for each tile, also for one where the road is only on the bridge.
func bcFeaturePoints(gb *GameBoard, group *FeatureGroup, final bool, points int) int {
	if group.Type != FeatureRoad || points == 0 {
		return points
	}
	each := bridgePoints
	if final {
		each = 1
	}
	for _, z := range group.Zones {
		if gb.tileMap[z.Coord].Tile.bridge() != z.ZoneIndex {
			continue
		}
		points += each
		if !slices.ContainsFunc(group.Zones, func(o FeatureZoneCoord) bool { return o.Coord == z.Coord && o.ZoneIndex != z.ZoneIndex }) {
			points--
		}
	}
	return points
}

// bcSpares keeps a city with a castle on it from scoring, and its maiden
// there.
func bcSpares(gb *GameBoard, group *FeatureGroup) bool {
	if group.Type != FeatureCity {
		return false
	}
	s, err := gb.BridgesCastles()
	return err == nil && s.hasCastle(group)
}

func (s BridgesCastlesState) hasCastle(city *FeatureGroup) bool {
	return slices.ContainsFunc(s.Castles, func(at MeepleSpot) bool {
		return slices.ContainsFunc(city.Zones, func(z FeatureZoneCoord) bool { return z.Coord == at.Coord && z.ZoneIndex == at.ZoneIndex })
	})
}

// bcStep puts the choice of a building to the current player, and scores the
// barn they built once their meeple step is over.
func bcStep(gb *GameBoard, stage Stage) (wait bool, events []ScoringEvent) {
	s, err := gb.BridgesCastles()
	if err != nil {
		return false, nil
	}
	switch stage {
	case StagePlaced:
		return !s.Chosen && len(bcMoves(gb)) > 1, nil
	case StageScoring:
		scores := s.BarnScores
		s.Chosen, s.BarnScores, s.NewMaiden = false, false, nil
		if gb.saveBridgesCastles(s) == nil && scores {
			barn := s.Barns[len(s.Barns)-1]
			farmer := gb.Meeples[barn.Meeple]
			e := gb.award(gb.Turn.PlayerID, "barn", gb.countOn(FeatureField), false)
			e.MeepleCoord, e.MeepleZoneIndex = farmer.Coord, farmer.ZoneIndex
			events = append(events, e)
		}
	case StageScored:
		if s.Auction != nil {
			return true, nil
		}
		if s.Quiet > 0 {
			s.Quiet--
		} else if s.Auction = gb.startAuction(); s.Auction == nil {
			return false, nil
		}
		return gb.saveBridgesCastles(s) == nil && s.Auction != nil, nil
	}
	return false, events
}

// countOn is how many meeples stand on features of this type and take part
// in scoring them, whoever's they are.
func (gb *GameBoard) countOn(t Feature) int {
	n := 0
	for _, m := range gb.Meeples {
		if m.Active && gb.tileMap[m.Coord].Tile.Zones[m.ZoneIndex].Type == t && (t != FeatureField || gb.isFarmer(m)) {
			n++
		}
	}
	return n
}

// isFarmer reports whether m counts for something in its field.
func (gb *GameBoard) isFarmer(m *Meeple) bool {
	k, _ := gb.pieceKind(m.Type)
	return !k.Bystander && gb.strengthOf(m) > 0
}

func bcMoves(gb *GameBoard) []Move {
	s, err := gb.BridgesCastles()
	if err == nil && s.Auction != nil {
		if gb.Turn.Phase == PhaseStep && gb.Turn.Stage == StageScored {
			return gb.auctionMoves(s.Auction)
		}
		return nil
	}
	if err != nil || gb.LastPlacedTile == nil {
		return nil
	}
	pid, last := gb.Turn.PlayerID, *gb.LastPlacedTile
	switch {
	case gb.Turn.Phase == PhaseStep && gb.Turn.Stage == StagePlaced && !s.Chosen:
		moves := []Move{{PlayerID: pid, Kind: MoveNoBuilding, Coord: last}}
		if gb.tileMap[last].Tile.bridge() >= 0 {
			return moves // they have built a bridge
		}
		if len(s.Castles) < castleCount {
			for _, city := range gb.finishedBy(last) {
				if gb.canHoldCastle(city) {
					at := city.Zones[0]
					for _, z := range city.Zones {
						if z.Coord == last {
							at = z
						}
					}
					moves = append(moves, Move{PlayerID: pid, Kind: MoveCastle, Coord: at.Coord, ZoneIndex: at.ZoneIndex})
				}
			}
		}
		if len(s.Barns) < barnCount {
			moves = append(moves, gb.barnMoves(s, pid, last)...)
		}
		return moves
	case gb.Turn.Phase == PhaseMeeple:
		var moves []Move
		for _, at := range s.Castles {
			for _, m := range gb.featureAtSpot(at).Meeples {
				i := slices.Index(gb.Meeples, m)
				if m.PlayerID == pid && (s.NewMaiden == nil || *s.NewMaiden != i) {
					moves = append(moves, Move{PlayerID: pid, Kind: MoveRecall, Coord: m.Coord, ZoneIndex: m.ZoneIndex, Meeple: i})
				}
			}
		}
		return moves
	}
	return nil
}

// canHoldCastle reports whether a castle may be built on a city that has
// just been finished.
func (gb *GameBoard) canHoldCastle(city *FeatureGroup) bool {
	if city.Type != FeatureCity || len(city.Zones) != 2 || gb.SwampManInFeature(city) {
		return false
	}
	tb, err := gb.TradersBuilders()
	if err != nil {
		return false
	}
	for _, m := range city.Meeples {
		if m.Type != OrdinaryMeeple {
			return false
		}
		if b, ok := tb.Builders[m.PlayerID]; ok && b == slices.Index(gb.Meeples, m) || tb.Again == m.PlayerID {
			return false // the builder is there too, or was until this tile
		}
	}
	return len(city.Meeples) < 2
}

// barnMoves lists the barns playerID may build at a corner of the tile at
// last, once for each farmer they could move there.
func (gb *GameBoard) barnMoves(s BridgesCastlesState, playerID string, last Coord) []Move {
	var moves []Move
	for _, at := range []Coord{{last.X - 1, last.Y - 1}, {last.X - 1, last.Y}, {last.X, last.Y - 1}, last} {
		zone, ok := gb.fieldCorner(at)
		if !ok {
			continue
		}
		for _, m := range gb.featureAtSpot(MeepleSpot{Coord: at, ZoneIndex: zone}).Meeples {
			i := slices.Index(gb.Meeples, m)
			if m.PlayerID == playerID && gb.isFarmer(m) && !slices.ContainsFunc(s.Barns, func(b Barn) bool { return b.Meeple == i }) {
				moves = append(moves, Move{PlayerID: playerID, Kind: MoveBarn, Coord: at, ZoneIndex: zone, Meeple: i})
			}
		}
	}
	return moves
}

// fieldCorner reports whether four tiles meet at the top right corner of the
// tile at c with nothing but field there, and which zone of that tile it is.
func (gb *GameBoard) fieldCorner(c Coord) (zone int, ok bool) {
	for i, corner := range []struct {
		at   Coord
		a, b [3]EdgeSegment // what may touch it along either side
	}{
		{c, [3]EdgeSegment{NorthFull, NorthEast, NorthHalfEast}, [3]EdgeSegment{EastFull, EastNorth, EastHalfNorth}},
		{Coord{c.X + 1, c.Y}, [3]EdgeSegment{NorthFull, NorthWest, NorthHalfWest}, [3]EdgeSegment{WestFull, WestNorth, WestHalfNorth}},
		{Coord{c.X, c.Y + 1}, [3]EdgeSegment{SouthFull, SouthEast, SouthHalfEast}, [3]EdgeSegment{EastFull, EastSouth, EastHalfSouth}},
		{Coord{c.X + 1, c.Y + 1}, [3]EdgeSegment{SouthFull, SouthWest, SouthHalfWest}, [3]EdgeSegment{WestFull, WestSouth, WestHalfSouth}},
	} {
		placed, there := gb.tileMap[corner.at]
		if !there {
			return 0, false
		}
		z := slices.IndexFunc(placed.Tile.Zones, func(z FeatureZone) bool {
			touches := func(segs [3]EdgeSegment) bool {
				return slices.ContainsFunc(segs[:], func(seg EdgeSegment) bool { return slices.Contains(z.Edges, seg) })
			}
			return z.Type == FeatureField && touches(corner.a) && touches(corner.b)
		})
		if z < 0 {
			return 0, false
		}
		if i == 0 {
			zone = z
		}
	}
	return zone, true
}

func bcDo(gb *GameBoard, m Move) ([]ScoringEvent, error) {
	s, err := gb.BridgesCastles()
	if err != nil {
		return nil, err
	}
	if m.Kind == MoveRecall {
		e := gb.award(m.PlayerID, "maiden", gb.countOn(FeatureCity), false)
		e.MeepleCoord, e.MeepleZoneIndex = m.Coord, m.ZoneIndex
		gb.sendHome(gb.Meeples[m.Meeple])
		gb.endMeepleStep()
		return []ScoringEvent{e}, nil
	}
	if s.Auction != nil {
		events, over := gb.auctionMove(s.Auction, m)
		if over {
			// This turn is about to be counted too.
			s.Auction, s.Quiet = nil, len(gb.Order)+1
		}
		return events, gb.saveBridgesCastles(s)
	}
	s.Chosen = true
	switch m.Kind {
	case MoveCastle:
		at := MeepleSpot{Coord: m.Coord, ZoneIndex: m.ZoneIndex}
		s.Castles = append(s.Castles, at)
		for _, maiden := range gb.featureAtSpot(at).Meeples {
			i := slices.Index(gb.Meeples, maiden)
			s.NewMaiden = &i
		}
	case MoveBarn:
		s.Barns = append(s.Barns, Barn{Coord: m.Coord, Meeple: m.Meeple})
		s.BarnScores = true
		farmer := gb.Meeples[m.Meeple]
		farmer.Coord, farmer.ZoneIndex = m.Coord, m.ZoneIndex
	}
	return nil, gb.saveBridgesCastles(s)
}

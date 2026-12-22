package tileengine

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBridgesCastlesTiles(t *testing.T) {
	checkTiles(t, BridgesCastlesExpansion(), map[string]string{
		"bc-bazaar-1": "FFFF field:NESW",
		"bc-bazaar-2": "CFRF city:N road:S field:ESW>0",
		"bc-bazaar-3": "RFRF road:N road:S field:NSW field:NES",
		"bc-bazaar-4": "CCCC city:NESW",
		"bc-bazaar-5": "RFRF road:N road:S field:NSW field:NES",
		"bc-bazaar-6": "FCFC city:EW field:N>0 field:S>0",
		"bc-bazaar-7": "FFRF road:S field:NESW",
		"bc-plain-1":  "FRFR monastery: road:EW field:NEW field:ESW",
		"bc-plain-2":  "FCFC monastery: city:EW field:N>1 field:S>1",
		"bc-plain-3":  "CCRC city:N city:E city:W road:S field:S>0>1>2 field:S>1",
		"bc-plain-4":  "FRFC city:W road:E field:N>0 field:E>0 field:ES>0",
	})
	n := 0
	for _, tile := range bcTiles {
		n += tile.Count
	}
	assert.Equal(t, 12, n)
}

func bcState(t *testing.T, b *GameBoard) BridgesCastlesState {
	t.Helper()
	s, err := b.BridgesCastles()
	require.NoError(t, err)
	return s
}

// canGo reports whether tile fits at x, y turned this way.
func canGo(b *GameBoard, x, y int, tile Tile) bool {
	return b.CanPlaceTileAtIgnorePhase(Coord{x, y}, tile) == nil
}

func TestWhereBridgesGo(t *testing.T) {
	b := startedWith(t, BridgesCastlesExpansionID)
	putTile(b, Coord{0, 0}, testRoadStraight, "")
	assert.True(t, canGo(b, 1, 0, testCloister))
	assert.True(t, canGo(b, 1, 0, testCityTube), "over a city")
	assert.False(t, canGo(b, 1, 0, testCityTube.Rotated(90)), "the city side meets the road")
	assert.False(t, canGo(b, 1, 0, testCityCap.Rotated(90)), "the far side isn't field")
	assert.True(t, canGo(b, 1, 0, testRoadStraight.Rotated(90)), "over another road")
	putTile(b, Coord{2, 0}, testCloister, "")
	assert.False(t, canGo(b, 1, 0, testCloister), "it would run into a field")
	assert.True(t, canGo(b, 1, 0, bcTiles["bc-bazaar-7"].Rotated(90)), "no bridge needed")

	// Two can't touch, and a tile takes only one.
	b = startedWith(t, BridgesCastlesExpansionID)
	putTile(b, Coord{0, 0}, testRoadStraight, "")
	play(t, b, 1, 0, testCloister)
	assert.Equal(t, 11, b.BridgesLeft())
	assert.False(t, canGo(b, 2, 0, testCloister), "right behind another")
	assert.True(t, canGo(b, 2, 0, testRoadStraight))
	putTile(b, Coord{2, 0}, testRoadStraight, "")
	assert.True(t, canGo(b, 3, 0, testCloister))
	putTile(b, Coord{3, 1}, testRoadStraight.Rotated(90), "")
	assert.False(t, canGo(b, 3, 0, testCloister), "roads on two sides that aren't opposite")

	b = startedWith(t, BridgesCastlesExpansionID)
	putTile(b, Coord{0, 0}, testRoadStraight, "")
	bridged, ok := testCloister.withBridge([2]Direction{West, East})
	require.True(t, ok)
	for i := 0; i < bridgeCount; i++ {
		assert.True(t, canGo(b, 1, 0, testCloister))
		putTile(b, Coord{0, 5 + i}, bridged, "")
	}
	assert.False(t, canGo(b, 1, 0, testCloister), "none left")

	// Without the expansion there are none.
	b = startedWith(t, InnsCathedralsExpansionID)
	putTile(b, Coord{0, 0}, testRoadStraight, "")
	assert.False(t, canGo(b, 1, 0, testCloister))
}

// The bridge is one more road zone, last on the tile, that parts nothing,
// and it takes a meeple like any road.
func TestABridgeOnATile(t *testing.T) {
	b := startedWith(t, BridgesCastlesExpansionID)
	putTile(b, Coord{0, 0}, testRoadStraight.Rotated(90), "")
	b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 0)
	play(t, b, 0, 1, testCityTube.Rotated(90)) // a road north, over a city from west to east
	placed, _ := b.TileAt(Coord{0, 1})
	require.Len(t, placed.Tile.Zones, 4)
	bridge := placed.Tile.Zones[3]
	assert.Equal(t, []EdgeSegment{NorthMid, SouthMid}, bridge.Edges)
	assert.Equal(t, BonusBridge, bridge.Bonus.Type)
	assert.Equal(t, 50.0, bridge.Y, "on the unturned tile it runs from west to east")
	require.NoError(t, ValidateTileEdgeCoverage(placed.Tile, "board", placed.Tile.ID))
	assert.Equal(t, []int{0, 1, 2}, b.ValidMeeplePlacements, "not on the bridge: p2 has that road")
	assert.Len(t, testCityTube.Zones, 3, "the tile it was made from is as it was")
	assert.Equal(t, []EdgeSegment{WestFull}, testCityTube.Zones[2].Edges)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase, "nothing else to build")
	b = reloadBoard(t, b, true)
	assert.Equal(t, 11, b.BridgesLeft())

	// Over a crossroads' worth of field in one piece, the field stays one.
	b = startedWith(t, BridgesCastlesExpansionID)
	putTile(b, Coord{0, 0}, testRoadStraight, "")
	play(t, b, 1, 0, testCloister)
	assert.Equal(t, []int{0, 1, 2}, b.ValidMeeplePlacements)
	assert.Len(t, groupAt(t, b, Coord{1, 0}, 1).Zones, 3, "and joins both fields beside the road")
}

func TestBridgePoints(t *testing.T) {
	b := startedWith(t, BridgesCastlesExpansionID)
	end := bcTiles["bc-bazaar-7"] // a road from the south that ends here
	putTile(b, Coord{0, 0}, end.Rotated(270), "")
	play(t, b, 1, 0, testCloister)
	b.putPiece("p1", OrdinaryMeeple, Coord{1, 0}, 2)
	b.Turn.Phase = PhasePlace
	open := *reloadBoard(t, b, true)
	open.EndGame()
	assert.Equal(t, 2, open.Players["p1"].TotalScore, "1 for each while the road is open")
	putTile(b, Coord{2, 0}, end.Rotated(90), "")
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, 1+3+1, events[0].GetPoints())

	// The road may run under its own bridge: 1 for the tile and 3 for it.
	group := &FeatureGroup{Type: FeatureRoad}
	under, ok := testRoadStraight.withBridge([2]Direction{North, South})
	require.True(t, ok)
	putTile(b, Coord{9, 9}, under, "")
	group.Zones = []FeatureZoneCoord{{Coord: Coord{9, 9}, ZoneIndex: 0}, {Coord: Coord{9, 9}, ZoneIndex: 3}}
	assert.Equal(t, 4, bcFeaturePoints(b, group, false, 1))
	assert.Equal(t, 2, bcFeaturePoints(b, group, true, 1))
	assert.Equal(t, 0, bcFeaturePoints(b, group, false, 0), "a worthless road stays so")
}

func TestCastles(t *testing.T) {
	b := startedWith(t, BridgesCastlesExpansionID)
	putTile(b, Coord{0, 0}, testCityCap, "")
	b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 0)
	play(t, b, 0, 1, testCityCap.Rotated(180))
	assert.Equal(t, []string{MoveNoBuilding, MoveCastle}, kinds(b))
	doKind(t, b, MoveCastle)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Equal(t, []int{1}, b.ValidMeeplePlacements, "she is taken")
	assert.Empty(t, endTurn(t, b), "the city doesn't score")
	assert.True(t, b.Meeples[0].Active)
	b = reloadBoard(t, b, true)

	// An empty one takes a meeple the turn it is built.
	turnFor(b, "p1")
	putTile(b, Coord{5, 0}, testCityCap, "")
	play(t, b, 5, 1, testCityCap.Rotated(180))
	doKind(t, b, MoveCastle)
	require.NoError(t, b.PlaceMeeple(Coord{5, 1}, 0, "p1"))
	assert.Empty(t, b.ValidMoves())
	endTurn(t, b)

	// Home she goes later, for 1 point for each meeple in a city or castle.
	putTile(b, Coord{8, 0}, testCityTube, "")
	b.putPiece("p2", OrdinaryMeeple, Coord{8, 0}, 0)
	b.putPiece("p2", OrdinaryMeeple, Coord{8, 0}, 1) // a farmer
	turnFor(b, "p1")
	play(t, b, -1, 0, testCloister)
	require.Equal(t, []string{MoveRecall}, kinds(b), "only their own")
	scored := doKind(t, b, MoveRecall)
	require.Len(t, scored, 1)
	assert.Equal(t, []any{"maiden", 3}, []any{scored[0].GetFeatureType(), scored[0].GetPoints()})
	assert.Equal(t, PhaseScore, b.Turn.Phase)
	assert.Equal(t, 7, b.Players["p1"].Meeples)

	// At the end they score nothing, but the city counts for a field.
	b.putPiece("p1", OrdinaryMeeple, Coord{0, 0}, 1)
	before := b.Players["p2"].InGameScore
	b.EndGame()
	assert.Equal(t, before+1, b.Players["p2"].TotalScore, "for the open city")
	assert.GreaterOrEqual(t, b.Players["p1"].TotalScore, 3+3)
}

// Someone who has just become a maiden stays for the turn.
func TestANewMaidenStays(t *testing.T) {
	b := startedWith(t, BridgesCastlesExpansionID)
	putTile(b, Coord{0, 0}, testCityCap, "")
	b.putPiece("p1", OrdinaryMeeple, Coord{0, 0}, 0)
	play(t, b, 0, 1, testCityCap.Rotated(180))
	doKind(t, b, MoveCastle)
	assert.Empty(t, b.ValidMoves())
	endTurn(t, b)
	turnFor(b, "p1")
	play(t, b, 1, 0, testCloister)
	assert.Equal(t, []string{MoveRecall}, kinds(b))
}

func TestWhereNoCastleGoes(t *testing.T) {
	setup := func(ids ...string) *GameBoard {
		b := startedWith(t, append(ids, BridgesCastlesExpansionID)...)
		putTile(b, Coord{0, 0}, testCityCap, "")
		return b
	}
	b := setup()
	putTile(b, Coord{0, 0}, testCityTube, "")
	putTile(b, Coord{0, -1}, testCityCap, "")
	play(t, b, 0, 1, testCityCap.Rotated(180))
	assert.Equal(t, PhaseMeeple, b.Turn.Phase, "a city of three")

	b = setup(InnsCathedralsExpansionID)
	b.putPiece("p1", BigMeeple, Coord{0, 0}, 0)
	play(t, b, 0, 1, testCityCap.Rotated(180))
	assert.Equal(t, PhaseMeeple, b.Turn.Phase, "a big meeple is in it")

	b = setup(TradersBuildersExpansionID)
	m := b.putPiece("p1", OrdinaryMeeple, Coord{0, 0}, 0)
	require.NoError(t, b.saveTradersBuilders(TradersBuildersState{Builders: map[string]int{"p1": slices.Index(b.Meeples, m)}}))
	play(t, b, 0, 1, testCityCap.Rotated(180))
	assert.Equal(t, PhaseMeeple, b.Turn.Phase, "a builder is in it")

	b = setup(SmellySwampManExpansionID)
	setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})
	play(t, b, 0, 1, testCityCap.Rotated(180))
	assert.Equal(t, PhaseMeeple, b.Turn.Phase, "the Swamp Man is in it")

	b = setup()
	require.NoError(t, b.saveBridgesCastles(BridgesCastlesState{Castles: make([]MeepleSpot, castleCount)}))
	assert.False(t, b.State != GameStatePlaying)
	play(t, b, 0, 1, testCityCap.Rotated(180))
	assert.Equal(t, PhaseMeeple, b.Turn.Phase, "none left")
}

func TestBarns(t *testing.T) {
	setup := func(ids ...string) *GameBoard {
		b := startedWith(t, append(ids, BridgesCastlesExpansionID)...)
		putTile(b, Coord{0, 0}, testCloister, "")
		putTile(b, Coord{1, 0}, testCloister, "")
		putTile(b, Coord{0, 1}, testCloister, "")
		b.putPiece("p1", OrdinaryMeeple, Coord{1, 0}, 1)
		b.putPiece("p2", OrdinaryMeeple, Coord{0, 1}, 1)
		return b
	}
	b := setup()
	play(t, b, 1, 1, testCityCap) // field in its bottom left corner
	require.Equal(t, []string{MoveNoBuilding, MoveBarn}, kinds(b), "p2's farmer isn't theirs to move")
	assert.Equal(t, Coord{0, 0}, b.ValidMoves()[1].Coord)
	doKind(t, b, MoveBarn)
	assert.Equal(t, Coord{0, 0}, b.Meeples[0].Coord)
	assert.Equal(t, []Barn{{Coord: Coord{0, 0}, Meeple: 0}}, bcState(t, b).Barns)
	b = reloadBoard(t, b, true)
	b.putPiece("p2", OrdinaryMeeple, Coord{1, 1}, 1)
	scored := endTurn(t, b)
	require.NotEmpty(t, scored)
	assert.Equal(t, []any{"barn", "p1", 3}, []any{scored[0].GetFeatureType(), scored[0].GetPlayerID(), scored[0].GetPoints()})

	// That farmer can't move to another.
	turnFor(b, "p1")
	putTile(b, Coord{2, 0}, testCloister, "")
	play(t, b, 2, 1, testCloister)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)

	// A city in the corner, no farmer, or a field that isn't theirs.
	b = startedWith(t, BridgesCastlesExpansionID)
	putTile(b, Coord{0, 0}, testCloister, "")
	putTile(b, Coord{1, 0}, testCloister, "")
	putTile(b, Coord{0, 1}, testCityCap.Rotated(90), "")
	b.putPiece("p1", OrdinaryMeeple, Coord{1, 0}, 1)
	play(t, b, 1, 1, testCityTube.Rotated(90))
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	b = setup()
	b.sendHome(b.Meeples[0])
	play(t, b, 1, 1, testCloister)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)

	// A shepherd isn't a farmer.
	b = setup(HillsSheepExpansionID)
	b.sendHome(b.Meeples[0])
	b.putPiece("p1", Shepherd, Coord{1, 0}, 1)
	play(t, b, 1, 1, testCloister)
	for _, m := range b.ValidMoves() {
		assert.NotEqual(t, MoveBarn, m.Kind)
	}
}

// Only one thing is built in a turn.
func TestOneBuildingATurn(t *testing.T) {
	b := startedWith(t, BridgesCastlesExpansionID)
	putTile(b, Coord{0, 0}, testCityCap, "")
	for _, c := range []Coord{{1, 1}, {1, 2}, {0, 2}} {
		putTile(b, c, testCloister, "")
	}
	b.putPiece("p1", OrdinaryMeeple, Coord{1, 1}, 1)
	play(t, b, 0, 1, testCityCap.Rotated(180))
	assert.Equal(t, []string{MoveNoBuilding, MoveCastle, MoveBarn}, kinds(b))
	doKind(t, b, MoveCastle)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)

	b = startedWith(t, BridgesCastlesExpansionID)
	putTile(b, Coord{0, 0}, testRoadStraight.Rotated(90), "")
	putTile(b, Coord{1, 0}, testCloister, "")
	putTile(b, Coord{1, 1}, testCloister, "")
	b.putPiece("p1", OrdinaryMeeple, Coord{1, 0}, 1)
	play(t, b, 0, 1, testCloister)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase, "the bridge was it")
}

func TestBridgesCastlesWholeGames(t *testing.T) {
	seen := map[string]int{}
	for _, su := range []struct {
		lookahead int
		ids       []string
	}{
		{1, []string{BridgesCastlesExpansionID}},
		{2, []string{BridgesCastlesExpansionID, InnsCathedralsExpansionID, TradersBuildersExpansionID, AbbeyMayorExpansionID}},
		{1, []string{RiverExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID, InnsCathedralsExpansionID, TradersBuildersExpansionID, HillsSheepExpansionID, BigTopExpansionID, AbbeyMayorExpansionID, BridgesCastlesExpansionID}},
	} {
		for seed := int64(1); seed <= soak(8, 150); seed++ {
			b := pdGame(t, seed, su.lookahead, su.ids...)
			events := playOut(t, b, rand.New(rand.NewSource(seed)), func(b *GameBoard) {
				require.GreaterOrEqual(t, b.BridgesLeft(), 0)
				if n := len(b.Tiles); n > 0 {
					last := b.Tiles[n-1]
					require.NoError(t, ValidateTileEdgeCoverage(last.Tile, "board", last.Tile.ID))
				}
			})
			s := bcState(t, b)
			require.LessOrEqual(t, len(s.Castles), castleCount)
			require.LessOrEqual(t, len(s.Barns), barnCount)
			seen["bridge"] += bridgeCount - b.BridgesLeft()
			seen["castle"] += len(s.Castles)
			for _, e := range events {
				seen[e.GetFeatureType()]++
			}
		}
	}
	for _, kind := range []string{"bridge", "castle", "barn", "maiden"} {
		assert.Positive(t, seen[kind], "%s in %v", kind, seen)
	}
}

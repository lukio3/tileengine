package tileengine

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSiegeTiles(t *testing.T) {
	checkTiles(t, SiegeExpansion(), map[string]string{
		"sd-01":      "CCCC city:NESW",
		"sd-02":      "CFFC city:NW+shield field:ES>0",
		"sd-03":      "CFCF city:N city:S field:W>0>1 field:E>0>1",
		"sd-04":      "CFFF city:N field:ESW>0",
		"sd-05":      "FCFF city:E field:N>0 field:SW>0",
		"sd-06":      "FFFF field:NESW",
		"sd-07":      "FFRR road:W road:S field:NESW field:SW",
		"sd-08":      "FFFF monastery: field:NESW",
		"sd-09":      "RFRF road:N road:S field:NSW field:NES",
		"sd-10":      "FRRR road:W road:ES field:NESW field:ES",
		"sd-11":      "RRRR road:NESW field:NW field:NE field:ES field:SW",
		"sd-12":      "RRFR road:W road:NE field:NE field:NESW",
		"sd-13":      "RRRR monastery: road:NESW field:NW field:NE field:ES field:SW",
		"sd-14":      "RCRC city:EW road:NS field:N>0 field:N>0 field:S>0 field:S>0",
		"sd-15":      "FRRF monastery: road:ES field:NESW field:ES",
		"sd-16":      "CRRR city:N road:W road:E road:S field:EW>0 field:ES field:SW",
		"sd-17":      "CRRF city:N road:ES field:ESW>0 field:ES",
		"sd-18":      "CCRC city:NEW road:S field:S>0 field:S>0",
		"sd-fort-1":  "CGGR city:N road:W field:W>0 field:E>0 field:SW greatcity:ES",
		"sd-fort-2":  "RGGG road:N field:NW field:NE greatcity:ESW",
		"sd-fort-3":  "FGGG field:NEW greatcity:ESW",
		"sd-fort-4":  "RFGG river:N field:NESW greatcity:SW",
		"sd-fort-5":  "GGGF field:NSW greatcity:NES",
		"sd-fort-6":  "GGGG greatcity:NESW",
		"sd-fort-7":  "GGGG greatcity:NESW",
		"sd-fort-8":  "GRGG road:E field:NE field:ES greatcity:NSW",
		"sd-fort-9":  "GGCF city:S field:NEW>0 greatcity:NE",
		"sd-fort-10": "GGFG field:ESW greatcity:NEW",
		"sd-fort-11": "GGRG road:S field:SW field:ES greatcity:NEW",
		"sd-fort-12": "GCRG city:E river:S field:SW field:NS>0 greatcity:NW",
		"sd-spring":  "FRFF river:E field:NESW",
		"sd-lake":    "FFFR river:W field:NESW",
	})
	signs := map[TileSymbol]int{}
	for id, marks := range sdMarks {
		assert.Contains(t, sdTiles, id)
		for _, m := range marks {
			signs[m.Symbol]++
		}
	}
	assert.Len(t, sdMarks, 18)
	assert.Equal(t, map[TileSymbol]int{SymbolSiegeCity: 6, SymbolSiegeRoad: 6, SymbolSiegeMonastery: 6, SymbolSiegeAny: 3}, signs)
}

func sdStateOf(t *testing.T, b *GameBoard) SiegeState {
	t.Helper()
	s, err := b.Siege()
	require.NoError(t, err)
	return s
}

// siegeGame is a game for two, with the fortress on the board and p1 to play.
func siegeGame(t *testing.T, ids ...string) *GameBoard {
	t.Helper()
	b := gameWith(t, 1, append(ids, SiegeExpansionID)...)
	require.NoError(t, b.StartGame())
	b.Order = []string{"p1", "p2"}
	b.DrawPile = slices.DeleteFunc(b.DrawPile, func(id string) bool { return len(sdMarks[id]) > 0 }) // no sieges but ours
	b.Players["p2"].TileRack = []Tile{testCloister}
	require.NoError(t, b.saveSiege(SiegeState{}))
	turnFor(b, "p1")
	return b
}

// defend puts n of pid's meeples in a post's row, or beside it.
func defend(b *GameBoard, pid string, n, tile int) {
	for range n {
		b.putPiece(pid, OrdinaryMeeple, fortSpot(tile).Coord, fortSpot(tile).ZoneIndex)
	}
}

// besieged ends p1's turn with this tile in p2's rack, and returns what the
// start of p2's turn scored, as "who what points".
func besieged(t *testing.T, b *GameBoard, id string) [][]any {
	t.Helper()
	b.Players["p2"].TileRack = []Tile{sdTiles[id]}
	return told(endTurn(t, b))
}

func told(events []ScoringEvent) [][]any {
	var out [][]any
	for _, e := range events {
		out = append(out, []any{e.GetPlayerID(), e.GetFeatureType(), e.GetPoints()})
	}
	return out
}

func TestTheFortress(t *testing.T) {
	b := siegeGame(t)
	assert.Len(t, b.Tiles, 14)
	assert.Equal(t, 9, b.Players["p1"].Meeples)
	kinds := map[Feature]int{}
	for _, g := range b.featuresInBoardOrder() {
		kinds[g.Type]++
	}
	assert.Equal(t, 1, kinds[FeatureGreatCity], "%v", kinds)
	assert.Equal(t, 3, kinds[FeatureCity])
	assert.Equal(t, 4, kinds[FeatureRoad])
	t.Log(kinds)
	assert.Empty(t, openRiverEnds(b))
	assert.True(t, canGo(b, 0, 1, testCloister))
	assert.False(t, canGo(b, 0, -2, testCityTube) && canGo(b, 4, -2, testCityTube) && canGo(b, 2, 1, testCityTube) && canGo(b, 2, -4, testCityTube))

	// A river goes under it, on from the far side, and not back along it.
	for _, ids := range [][]string{{RiverExpansionID, SiegeExpansionID}, {SiegeExpansionID, RiverExpansionID}, {RiverTwoExpansionID, RiverExpansionID, SiegeExpansionID}} {
		b := gameWith(t, 1, ids...)
		require.NoError(t, b.StartGame())
		assert.Len(t, b.Tiles, 13)
		ends := openRiverEnds(b)
		require.Len(t, ends, 1)
		assert.Equal(t, fortExit, ends[0].at)
		assert.EqualValues(t, East, ends[0].heading)
		bend := riverTiles["river-03"]
		n := 0
		for r := 0; r < 360; r += 90 {
			if b.canPlace(fortExit, bend.Rotated(r)) == nil {
				n++
			}
		}
		assert.Equal(t, 1, n, "a bend goes only one way")
	}
}

func TestDefenders(t *testing.T) {
	b := siegeGame(t)
	play(t, b, 0, 1, testCloister)
	assert.Empty(t, b.ValidMoves())
	require.NoError(t, b.PlaceMeeple(Coord{0, 1}, 0, "p1"))
	require.Equal(t, []string{MoveDefend}, kinds(b))
	assert.Equal(t, PostMonks, b.ValidMoves()[0].Choice)
	b = reloadBoard(t, b, true)
	assert.Empty(t, doKind(t, b, MoveDefend))
	assert.Empty(t, b.ValidMoves(), "only one")
	assert.Equal(t, 7, b.Players["p1"].Meeples)
	length, taken := b.DefenceRow(PostMonks)
	assert.Equal(t, []int{4, 1}, []int{length, taken})
	endTurn(t, b)

	// A farmer's friend may go beside any row.
	turnFor(b, "p1")
	play(t, b, 0, 2, testRoadStraight)
	field := slices.IndexFunc(testRoadStraight.Zones, func(z FeatureZone) bool { return z.Type == FeatureField })
	require.NoError(t, b.PlaceMeeple(Coord{0, 2}, field, "p1"))
	require.Len(t, b.ValidMoves(), 3)
	for i, m := range b.ValidMoves() {
		assert.Equal(t, sdPosts[i].name, m.Choice)
		assert.Equal(t, fortSpot(sdPosts[i].space).Coord, m.Coord)
	}
	doKind(t, b, MoveDefend)
	_, taken = b.DefenceRow(PostKnights)
	assert.Zero(t, taken, "that is beside the row")

	// Nobody in hand, nobody to send.
	endTurn(t, b)
	turnFor(b, "p1")
	b.Players["p1"].Meeples = 1
	play(t, b, 0, 3, testCloister)
	require.NoError(t, b.PlaceMeeple(Coord{0, 3}, 0, "p1"))
	assert.Empty(t, b.ValidMoves())
}

func TestCounterAttack(t *testing.T) {
	b := siegeGame(t)
	require.NoError(t, b.saveSiege(SiegeState{Catapults: []string{PostKnights, PostMonks}}))
	defend(b, "p2", 3, sdPosts[2].row)
	defend(b, "p1", 1, sdPosts[2].space)
	defend(b, "p1", 1, sdPosts[0].row)
	play(t, b, 0, 1, testCloister)
	require.NoError(t, b.PlaceMeeple(Coord{0, 1}, 0, "p1"))
	doKind(t, b, MoveDefend)
	assert.Equal(t, [][]any{{"p1", "counter_attack", 6}, {"p2", "counter_attack", 9}}, told(endTurn(t, b)))
	assert.Equal(t, 9-2, b.Players["p1"].Meeples, "the monk and the knights' defender stay")
	assert.Equal(t, 9, b.Players["p2"].Meeples)
	assert.Equal(t, SiegeState{Catapults: []string{PostKnights}}, sdStateOf(t, b))

	// The row is as long as the game is full.
	b.Order = []string{"p1", "p2", "p3", "p4", "p5"}
	for post, want := range map[string]int{PostKnights: 6, PostTravelers: 6, PostMonks: 5} {
		length, _ := b.DefenceRow(post)
		assert.Equal(t, want, length)
	}
}

func TestSiege(t *testing.T) {
	b := siegeGame(t)
	defend(b, "p1", 2, sdPosts[0].row)
	defend(b, "p1", 1, sdPosts[0].space)
	play(t, b, 0, 1, testCloister)
	assert.Empty(t, besieged(t, b, "sd-01"), "a first catapult only waits")
	assert.Equal(t, SiegeState{Catapults: []string{PostKnights}, Met: []string{"sd-01"}}, sdStateOf(t, b))
	assert.Equal(t, PhasePlace, b.Turn.Phase)
	b.startPlacing(0)
	assert.Equal(t, []string{PostKnights}, sdStateOf(t, b).Catapults, "a tile has its effect once")

	// The second attacks. p2 has nobody there, and must choose who to recall.
	putTile(b, Coord{8, 0}, testCityCap, "")
	putTile(b, Coord{8, 3}, testCityCap, "")
	b.putPiece("p2", OrdinaryMeeple, Coord{8, 0}, 0)
	b.putPiece("p2", OrdinaryMeeple, Coord{8, 3}, 0)
	turnFor(b, "p1")
	play(t, b, 0, 2, testCloister)
	assert.Equal(t, [][]any{{"p1", "attack", 9}}, besieged(t, b, "sd-06"))
	assert.Equal(t, 9, b.Players["p1"].Meeples)
	require.Equal(t, PhaseStep, b.Turn.Phase)
	require.Equal(t, []string{MoveRetreat, MoveRetreat}, kinds(b))
	b = reloadBoard(t, b, true)
	_, _, err := b.DoMove(b.ValidMoves()[1])
	require.NoError(t, err)
	assert.Equal(t, 8, b.Players["p2"].Meeples)
	assert.Equal(t, PhasePlace, b.Turn.Phase)
	assert.Equal(t, []string{PostTravelers}, sdStateOf(t, b).Catapults, "the tile's second symbol comes after")

	// Someone else may have to choose, or there may be no choice.
	turnFor(b, "p1")
	play(t, b, 0, 3, testCloister)
	putTile(b, Coord{8, 6}, testRoadStraight, "")
	road := slices.IndexFunc(testRoadStraight.Zones, func(z FeatureZone) bool { return z.Type == FeatureRoad })
	b.putPiece("p1", OrdinaryMeeple, Coord{8, 6}, road)
	assert.Empty(t, besieged(t, b, "sd-07"))
	assert.Equal(t, PhasePlace, b.Turn.Phase)
	assert.Equal(t, 9, b.Players["p1"].Meeples)
	assert.Empty(t, sdStateOf(t, b).Catapults)
}

// With a question mark the player whose tile it is decides.
func TestBesiegeAnyPost(t *testing.T) {
	b := siegeGame(t)
	require.NoError(t, b.saveSiege(SiegeState{Catapults: []string{PostKnights}}))
	defend(b, "p1", 1, sdPosts[0].row)
	play(t, b, 0, 1, testCloister)
	assert.Empty(t, besieged(t, b, "sd-05"))
	moves := b.ValidMoves()
	require.Len(t, moves, 3)
	assert.Equal(t, []string{PostTravelers, PostMonks, PostKnights}, []string{moves[0].Choice, moves[1].Choice, moves[2].Choice})
	assert.Equal(t, "p2", moves[0].PlayerID)
	events, _, err := b.DoMove(moves[2])
	require.NoError(t, err)
	assert.Equal(t, [][]any{{"p1", "attack", 3}}, told(events))
	assert.Equal(t, PhasePlace, b.Turn.Phase)
}

func TestSiegeAtTheEnd(t *testing.T) {
	b := siegeGame(t)
	defend(b, "p1", 2, sdPosts[1].row)
	defend(b, "p2", 1, sdPosts[2].space)
	// A field beside the wall, in the notch between the fortress's towers.
	at := MeepleSpot{}
	for _, g := range b.featuresInBoardOrder() {
		if g.Type == FeatureField && len(g.Zones) > 1 {
			at = MeepleSpot{Coord: g.Zones[0].Coord, ZoneIndex: g.Zones[0].ZoneIndex}
		}
	}
	b.putPiece("p1", OrdinaryMeeple, at.Coord, at.ZoneIndex)
	b.EndGame()
	assert.Equal(t, 6+3, b.Players["p1"].TotalScore)
	assert.Equal(t, 3, b.Players["p2"].TotalScore)
}

func TestSiegeWholeGames(t *testing.T) {
	seen := map[string]int{}
	for _, ids := range [][]string{
		{SiegeExpansionID},
		{RiverExpansionID, RiverTwoExpansionID, SiegeExpansionID, CountKingExpansionID, PrincessDragonExpansionID, BigTopExpansionID, TradersBuildersExpansionID, HillsSheepExpansionID},
		{SiegeExpansionID, SmellySwampManExpansionID, InnsCathedralsExpansionID, AbbeyMayorExpansionID, BridgesCastlesExpansionID, TowerExpansionID},
	} {
		for seed := int64(1); seed <= soak(6, 100); seed++ {
			b := pdGame(t, seed, 1, ids...)
			for _, e := range playOut(t, b, rand.New(rand.NewSource(seed)), func(b *GameBoard) {
				if b.Turn.Phase == PhaseStep {
					for _, m := range b.ValidMoves() {
						seen[m.Kind]++
					}
				}
			}) {
				seen[e.GetFeatureType()]++
			}
		}
	}
	for _, kind := range []string{"attack", "counter_attack", "fortress", MoveBesiege, MoveRetreat} {
		assert.Positive(t, seen[kind], "%s in %v", kind, seen)
	}
}

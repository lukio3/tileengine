package tileengine

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCountKingTiles(t *testing.T) {
	checkTiles(t, CountKingExpansion(), map[string]string{
		"ck-shrine-1": "RFRF monastery:+shrine road:N road:S field:NSW field:NES",
		"ck-shrine-2": "FFRF monastery:+shrine road:S field:NESW",
		"ck-shrine-3": "CFRF monastery:+shrine city:N road:S field:ESW>1",
		"ck-shrine-4": "CFFF monastery:+shrine city:N field:ESW>1",
		"ck-shrine-5": "FFFF monastery:+shrine field:NESW",
		"ck-plain-1":  "CRRC city:NW road:E road:S field:E>0 field:E>0 field:S>0 field:S>0",
		"ck-plain-2":  "CFFR city:N road:W field:W>0 field:ESW>0",
		"ck-plain-3":  "CCCC city:NS city:EW field:>0>1 field:>0>1",
		"ck-plain-4":  "CRRR city:N road:W road:ES field:W>0 field:ESW>0 field:ES",
		"ck-plain-5":  "CFFF monastery: city:N field:ESW>1",
		"ck-city-1":   "FGGR road:W field:NEW field:SW greatcity:ES",
		"ck-city-2":   "FGGG field:NEW greatcity:ESW",
		"ck-city-3":   "FGGG field:NEW greatcity:ESW",
		"ck-city-4":   "RFGG road:N field:NW field:NES greatcity:SW",
		"ck-city-5":   "GGGF field:NSW greatcity:NES",
		"ck-city-6":   "GGGG greatcity:NESW",
		"ck-city-7":   "GGGG greatcity:NESW",
		"ck-city-8":   "GFGG field:NES greatcity:NSW",
		"ck-city-9":   "GGCF city:S field:NEW>0 greatcity:NE",
		"ck-city-10":  "GGFG field:ESW greatcity:NEW",
		"ck-city-11":  "GGRG road:S field:SW field:ES greatcity:NEW",
		"ck-city-12":  "GCFG city:E field:NSW>0 greatcity:NW",
	})
}

func ckState(t *testing.T, b *GameBoard) CountKingState {
	t.Helper()
	s, err := b.CountKing()
	require.NoError(t, err)
	return s
}

// The king and the robber go to whoever finishes a larger city or a longer
// road than anyone has, and pay for every one on the board at the end.
func TestKingAndRobber(t *testing.T) {
	b := startedWith(t, CountKingExpansionID)
	putTile(b, Coord{0, 0}, testCityCap, "")
	b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 0)
	play(t, b, 0, 1, testCityCap.Rotated(180))
	assert.Equal(t, &Record{"p1", 2}, ckState(t, b).King, "it is p2's city, but p1 finished it")
	endTurn(t, b)

	putTile(b, Coord{5, 0}, testCityCap, "")
	turnFor(b, "p2")
	play(t, b, 5, 1, testCityCap.Rotated(180))
	assert.Equal(t, "p1", ckState(t, b).King.PlayerID, "one as large isn't enough")
	endTurn(t, b)

	putTile(b, Coord{9, 0}, testCityCap, "")
	putTile(b, Coord{9, 1}, testCityTube, "")
	turnFor(b, "p2")
	play(t, b, 9, 2, testCityCap.Rotated(180))
	assert.Equal(t, &Record{"p2", 3}, ckState(t, b).King)
	endTurn(t, b)

	putTile(b, Coord{0, 5}, roadEnd(b).Rotated(270), "")
	turnFor(b, "p1")
	play(t, b, 1, 5, roadEnd(b).Rotated(90))
	b = reloadBoard(t, b, true)
	assert.Equal(t, &Record{"p1", 2}, ckState(t, b).Robber)
	events := b.EndGame()
	n := len(events)
	require.GreaterOrEqual(t, n, 2)
	assert.Equal(t, []any{"king", "p2", 3}, []any{events[n-2].GetFeatureType(), events[n-2].GetPlayerID(), events[n-2].GetPoints()})
	assert.Equal(t, []any{"robber", "p1", 1}, []any{events[n-1].GetFeatureType(), events[n-1].GetPlayerID(), events[n-1].GetPoints()})
}

func TestShrineAgainstMonastery(t *testing.T) {
	setup := func() *GameBoard {
		b := startedWith(t, CountKingExpansionID)
		for x := -1; x <= 1; x++ {
			for y := -1; y <= 1; y++ {
				c := Coord{x, y}
				tile := b.TileCatalog["tile-E"]
				switch c {
				case Coord{0, 0}:
					tile = testCloister
				case Coord{1, 0}:
					tile = ckTiles["ck-shrine-5"]
				}
				if c != (Coord{-1, 0}) {
					putTile(b, c, tile, "")
				}
			}
		}
		b.putPiece("p1", OrdinaryMeeple, Coord{0, 0}, 0)
		b.putPiece("p2", OrdinaryMeeple, Coord{1, 0}, 0)
		return b
	}
	b := setup()
	putTile(b, Coord{-1, 0}, testCityCap, "")
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 2)
	assert.Equal(t, []any{"completed_monastery", "p1", 9}, []any{events[0].GetFeatureType(), events[0].GetPlayerID(), events[0].GetPoints()})
	assert.Equal(t, []any{"beaten", "p2", 0}, []any{events[1].GetFeatureType(), events[1].GetPlayerID(), events[1].GetPoints()})
	assert.Equal(t, 7, b.Players["p2"].Meeples)

	// One tile that finishes both lets both score.
	b = setup()
	for y := -1; y <= 1; y++ {
		putTile(b, Coord{2, y}, testCityCap, "")
	}
	b.tileMap[Coord{-1, 0}] = PlacedTile{Coord: Coord{-1, 0}, Tile: testCityCap}
	events = b.ScoreCompletedFeatures()
	require.Len(t, events, 2)
	assert.Equal(t, 9, b.Players["p1"].InGameScore)
	assert.Equal(t, 9, b.Players["p2"].InGameScore)
}

func TestWhereShrinesGo(t *testing.T) {
	b := startedWith(t, CountKingExpansionID)
	s := ckTiles["ck-shrine-5"]
	putTile(b, Coord{0, 0}, testCloister, "")
	assert.True(t, canGo(b, 1, 0, s))
	assert.True(t, canGo(b, 1, 0, testCloister), "monasteries may stand together")
	putTile(b, Coord{2, 0}, testCloister, "")
	assert.False(t, canGo(b, 1, 0, s), "two monasteries near it")
	putTile(b, Coord{-1, 0}, s, "")
	assert.False(t, canGo(b, 0, 1, s), "the monastery would have two shrines")
	assert.False(t, canGo(b, -1, 1, testCloister), "the shrine would have two monasteries")
	assert.True(t, canGo(b, -2, 0, s))
}

// countGame is a started game with the great city on the board, p1's turn,
// and p1 left of p2.
func countGame(t *testing.T, ids ...string) *GameBoard {
	t.Helper()
	b := gameWith(t, 1, append(ids, CountKingExpansionID)...)
	require.NoError(t, b.StartGame())
	b.Order = []string{"p1", "p2"}
	turnFor(b, "p1")
	return b
}

func TestTheGreatCity(t *testing.T) {
	b := countGame(t)
	assert.Len(t, b.Tiles, 12)
	assert.Len(t, b.DrawPile, 72+10-2)
	for _, placed := range b.Tiles {
		assert.True(t, placed.Coord.X >= -4 && placed.Coord.X <= -1 && placed.Coord.Y >= -1 && placed.Coord.Y <= 1)
	}
	kinds := map[Feature]int{}
	for _, g := range b.featuresInBoardOrder() {
		kinds[g.Type]++
	}
	assert.Equal(t, map[Feature]int{FeatureRoad: 3, FeatureField: 3, FeatureCity: 2, FeatureGreatCity: 1}, kinds)
	at, ok := b.CountIsIn()
	assert.True(t, ok)
	assert.Equal(t, Coord{-2, 1}, at)
	assert.True(t, canGo(b, 0, 0, testCloister))
	assert.True(t, canGo(b, -5, 1, testRoadStraight), "the road from its west gate goes on")

	// A river starts beside it, whichever the game lists first.
	for _, ids := range [][]string{{RiverExpansionID, CountKingExpansionID}, {CountKingExpansionID, RiverExpansionID}} {
		b := gameWith(t, 1, ids...)
		require.NoError(t, b.StartGame())
		assert.Len(t, b.Tiles, 13)
		spring, _ := b.TileAt(Coord{0, 0})
		assert.Equal(t, riverSpringID, spring.Tile.ID)
	}

	// The dragon and the fairy keep out.
	b = countGame(t, PrincessDragonExpansionID)
	putTile(b, Coord{0, 0}, testCloister, "")
	assert.False(t, b.dragonCanEnter(PrincessDragonState{Journey: &DragonJourney{}}, Coord{-1, 0}))
	assert.True(t, b.dragonCanEnter(PrincessDragonState{Journey: &DragonJourney{}}, Coord{0, 0}))
	b.putPiece("p1", OrdinaryMeeple, quarterSpot(0).Coord, quarterSpot(0).ZoneIndex)
	b.Turn.Phase = PhaseMeeple
	assert.Empty(t, b.ValidFairyMoves())
	assert.Error(t, b.MoveFairy("p1", 0))
}

// Finishing something for someone else alone lets a player into the city.
func TestIntoTheCity(t *testing.T) {
	setup := func() *GameBoard {
		b := countGame(t)
		putTile(b, Coord{5, 0}, testCityCap, "")
		b.putPiece("p2", OrdinaryMeeple, Coord{5, 0}, 0)
		return b
	}
	b := setup()
	play(t, b, 5, 1, testCityCap.Rotated(180))
	_, _, err := b.EndTurn()
	require.NoError(t, err)
	assert.Equal(t, []string{MoveNoQuarter, MoveQuarter, MoveQuarter, MoveQuarter, MoveQuarter}, kinds(b))
	assert.Equal(t, "p1", b.Turn.PlayerID)
	_, _, err = b.DoMove(b.ValidMoves()[2])
	require.NoError(t, err)
	assert.Equal(t, 6, b.Players["p1"].Meeples)
	assert.Len(t, b.inQuarter("p1", QuarterSmithy), 1)
	b = reloadBoard(t, b, true)
	assert.Equal(t, []string{MoveCountStays, MoveCount, MoveCount, MoveCount}, kinds(b))
	_, _, err = b.DoMove(b.ValidMoves()[1])
	require.NoError(t, err)
	assert.Equal(t, QuarterSmithy, ckState(t, b).Count)
	assert.Equal(t, "p2", b.Turn.PlayerID, "play goes on")

	// Not if they scored too, nor with no meeple in hand.
	b = setup()
	putTile(b, Coord{9, 0}, testCityCap, "")
	b.putPiece("p1", OrdinaryMeeple, Coord{9, 0}, 0)
	putTile(b, Coord{9, 1}, testCityCap.Rotated(180), "")
	play(t, b, 5, 1, testCityCap.Rotated(180))
	endTurn(t, b)
	assert.Equal(t, "p2", b.Turn.PlayerID)
	b = setup()
	b.Players["p1"].Meeples = 0
	play(t, b, 5, 1, testCityCap.Rotated(180))
	endTurn(t, b)
	assert.Equal(t, "p2", b.Turn.PlayerID)
	assert.False(t, ckState(t, b).ScoredOther, "that is over with the turn")
}

// Before a feature scores, players may send meeples out to it.
func TestOutOfTheCity(t *testing.T) {
	setup := func(count string) *GameBoard {
		b := countGame(t)
		putTile(b, Coord{5, 0}, testCityCap, "")
		b.putPiece("p1", OrdinaryMeeple, Coord{5, 0}, 0)
		for _, pid := range []string{"p1", "p2", "p2"} {
			b.putPiece(pid, OrdinaryMeeple, quarterSpot(0).Coord, quarterSpot(0).ZoneIndex)
		}
		s := ckState(t, b)
		s.Count = count
		require.NoError(t, b.saveCountKing(s))
		return b
	}
	b := setup(QuarterMarket)
	play(t, b, 5, 1, testCityCap.Rotated(180))
	scored, _, err := b.EndTurn()
	require.NoError(t, err)
	assert.Empty(t, scored)
	assert.Equal(t, []string{MoveNoJoin, MoveJoin}, kinds(b))
	assert.Equal(t, "p2", b.ValidMoves()[0].PlayerID, "the player on the left first")
	doKind(t, b, MoveJoin)
	b = reloadBoard(t, b, true)
	assert.Equal(t, "p2", b.ValidMoves()[0].PlayerID, "with another")
	doKind(t, b, MoveJoin)
	assert.Equal(t, "p1", b.ValidMoves()[0].PlayerID)
	scored, _, err = b.DoMove(b.ValidMoves()[0])
	require.NoError(t, err)
	require.Len(t, scored, 1)
	assert.Equal(t, []any{"p2", 4}, []any{scored[0].GetPlayerID(), scored[0].GetPoints()})
	assert.Equal(t, 7, b.Players["p2"].Meeples)
	assert.Len(t, b.inQuarter("p1", QuarterCastle), 1)
	assert.Equal(t, MoveNoQuarter, b.ValidMoves()[0].Kind, "p1 may go in now")

	b = setup(QuarterCastle)
	play(t, b, 5, 1, testCityCap.Rotated(180))
	assert.Len(t, endTurn(t, b), 1, "the count keeps them in")
	assert.Equal(t, "p2", b.Turn.PlayerID)
}

// Those in the market go out to the fields at the end.
func TestOutOfTheMarket(t *testing.T) {
	setup := func(count string) *GameBoard {
		b := countGame(t)
		putTile(b, Coord{5, 0}, testCityCap, "")
		putTile(b, Coord{5, 1}, testCityCap.Rotated(180), "")
		b.putPiece("p2", OrdinaryMeeple, Coord{5, 0}, 1)
		b.putPiece("p2", OrdinaryMeeple, Coord{5, 0}, 1)
		at := quarterSpot(3)
		b.putPiece("p1", OrdinaryMeeple, at.Coord, at.ZoneIndex)
		s := ckState(t, b)
		s.Count = count
		require.NoError(t, b.saveCountKing(s))
		return b
	}
	b := setup(QuarterCastle)
	b.EndGame()
	assert.Equal(t, 3, b.Players["p1"].TotalScore, "alone in the field above")
	assert.Equal(t, 3, b.Players["p2"].TotalScore)
	b = setup(QuarterMarket)
	b.EndGame()
	assert.Zero(t, b.Players["p1"].TotalScore)
}

func TestCountKingWholeGames(t *testing.T) {
	seen := map[string]int{}
	for _, su := range []struct {
		lookahead int
		ids       []string
	}{
		{1, []string{CountKingExpansionID}},
		{1, []string{RiverExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID, InnsCathedralsExpansionID, TradersBuildersExpansionID, HillsSheepExpansionID, BigTopExpansionID, AbbeyMayorExpansionID, BridgesCastlesExpansionID, CountKingExpansionID}},
	} {
		for seed := int64(1); seed <= soak(8, 100); seed++ {
			b := pdGame(t, seed, su.lookahead, su.ids...)
			for _, e := range playOut(t, b, rand.New(rand.NewSource(seed)), func(b *GameBoard) {
				if b.Turn.Phase == PhaseStep {
					for _, m := range b.ValidMoves() {
						seen[m.Kind]++
					}
				}
			}) {
				seen[e.GetFeatureType()]++
			}
			for _, placed := range b.Tiles {
				if zone, isShrine := placed.Tile.monasteryOn(); zone >= 0 {
					require.LessOrEqual(t, len(b.rivals(placed.Coord, isShrine)), 1)
				}
			}
		}
	}
	if soak(0, 1) == 1 { // too rare for a few games with random moves
		assert.Positive(t, seen[MoveJoin])
	}
	for _, kind := range []string{"king", "robber", MoveQuarter, MoveCount} {
		assert.Positive(t, seen[kind], "%s in %v", kind, seen)
	}
}

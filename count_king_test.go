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
	assert.Equal(t, CountKingState{King: &Record{"p1", 2}}, ckState(t, b), "it is p2's city, but p1 finished it")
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
			for _, e := range playOut(t, b, rand.New(rand.NewSource(seed)), nil) {
				seen[e.GetFeatureType()]++
			}
			for _, placed := range b.Tiles {
				if zone, isShrine := placed.Tile.monasteryOn(); zone >= 0 {
					require.LessOrEqual(t, len(b.rivals(placed.Coord, isShrine)), 1)
				}
			}
		}
	}
	for _, kind := range []string{"king", "robber"} {
		assert.Positive(t, seen[kind], "%s in %v", kind, seen)
	}
}

package tileengine

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBigTopTiles(t *testing.T) {
	checkTiles(t, BigTopExpansion(), map[string]string{
		"bt-acrobats-1": "FFFF acrobats: field:NESW",
		"bt-acrobats-2": "FFRF acrobats: road:S field:NESW",
		"bt-acrobats-3": "FFRR acrobats: road:W road:S field:NESW field:SW",
		"bt-acrobats-4": "RFRF acrobats: road:N road:S field:NSW field:NES",
		"bt-acrobats-5": "RRRF acrobats: road:N road:E road:S field:NSW field:NE field:ES",
		"bt-circus-1":   "FFRF circus: road:S field:NESW",
		"bt-circus-2":   "FRRF circus: road:E road:S field:NESW field:ES",
		"bt-circus-3":   "FRFR circus: road:W road:E field:NEW field:ESW",
		"bt-circus-4":   "FRRR circus: road:W road:E road:S field:NEW field:SW field:ES",
		"bt-circus-5":   "CFFF circus: city:N field:ESW>1",
		"bt-circus-6":   "CFFR circus: city:N road:W field:W>1 field:ESW>1",
		"bt-circus-7":   "CFRF circus: city:N road:S field:SW>1 field:ES>1",
		"bt-circus-8":   "CRFR circus: city:N road:W road:E field:W>1 field:E>1 field:ESW",
		"bt-circus-9":   "CFCF circus: city:N city:S field:W>1>2 field:E>1>2",
		"bt-circus-10":  "CCRF circus: city:N city:E road:S field:SW>1>2 field:S>2",
		"bt-circus-11":  "CRRC circus: city:NW road:E road:S field:E>1 field:ES field:S>1",
	})
	total := map[Feature]int{}
	for _, tile := range btTiles {
		total[tile.Zones[0].Type] += tile.Count
	}
	assert.Equal(t, map[Feature]int{FeatureAcrobats: 8, FeatureCircus: 12}, total)
}

func btState(t *testing.T, b *GameBoard) BigTopState {
	t.Helper()
	s, err := b.BigTop()
	require.NoError(t, err)
	return s
}

// Each player starts with two more meeples and a ringmistress.
func TestBigTopPieces(t *testing.T) {
	b := gameWith(t, 1, BigTopExpansionID)
	require.NoError(t, b.StartGame())
	for _, p := range b.Players {
		assert.Equal(t, 9, p.Meeples)
		assert.Equal(t, map[string]int{Ringmistress: 1}, p.Supply)
	}
}

// Placing the second circus moves the big top there and scores the first
// for the meeples round it, after the turn's own features.
func TestShows(t *testing.T) {
	b := startedWith(t, BigTopExpansionID)
	circus := btTiles["bt-circus-1"].Rotated(180) // road to the north
	play(t, b, 0, 0, circus)
	b.putPiece("p1", OrdinaryMeeple, Coord{0, 0}, 2)
	assert.Empty(t, endTurn(t, b))
	at := Coord{0, 0}
	assert.Equal(t, BigTopState{At: &at}, btState(t, b), "the big top is there; its token is a secret")

	b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 2)
	b.putPiece("p2", Ringmistress, Coord{0, 0}, 2)
	putTile(b, Coord{0, 1}, roadEnd(b), "")
	putTile(b, Coord{3, 0}, testCloister, "")
	b.putPiece("p1", OrdinaryMeeple, Coord{0, 1}, 0) // beside it
	b.putPiece("p1", OrdinaryMeeple, Coord{3, 0}, 1) // too far away
	turnFor(b, "p2")
	play(t, b, 4, 0, btTiles["bt-circus-1"])
	scored := endTurn(t, b)
	s := btState(t, b)
	require.Len(t, s.Shows, 1)
	value := s.Shows[0].Value
	assert.Contains(t, []int{1, 3, 4, 5, 6, 7}, value)
	assert.Equal(t, Coord{4, 0}, *s.At)
	require.Len(t, scored, 2)
	assert.Equal(t, []any{"show", "p2", 2 * value}, []any{scored[0].GetFeatureType(), scored[0].GetPlayerID(), scored[0].GetPoints()})
	assert.Equal(t, []any{"show", "p1", 2 * value}, []any{scored[1].GetFeatureType(), scored[1].GetPlayerID(), scored[1].GetPoints()})
	assert.True(t, b.Meeples[0].Active, "no one goes home")

	final := b.EndGame()
	require.NotEmpty(t, final)
	assert.Equal(t, "show", final[0].GetFeatureType(), "the last show scores first")
	assert.Equal(t, "p1", final[0].GetPlayerID(), "for the meeple beside it")
}

// Acrobats go on the tile placed or on any beside it, up to three; then the
// pyramid can be scored instead of placing a meeple.
func TestPyramids(t *testing.T) {
	b := startedWith(t, BigTopExpansionID)
	play(t, b, 0, 0, btTiles["bt-acrobats-1"])
	assert.Equal(t, []int{1}, b.ValidMeeplePlacements, "an ordinary meeple can't go on the site by itself")
	move := Move{PlayerID: "p1", Expansion: BigTopExpansionID, Kind: MoveAcrobat, Coord: Coord{0, 0}, ZoneIndex: 0}
	assert.Equal(t, []Move{move}, b.ValidMoves())
	doKind(t, b, MoveAcrobat)
	assert.Equal(t, PhaseScore, b.Turn.Phase, "it takes the meeple step")
	assert.Empty(t, b.ValidMoves())
	endTurn(t, b)

	play(t, b, 1, 0, testCloister)
	doKind(t, b, MoveAcrobat)
	endTurn(t, b)
	play(t, b, 1, 1, testCloister) // diagonally beside it
	doKind(t, b, MoveAcrobat)
	endTurn(t, b)

	play(t, b, -1, 0, testCloister)
	assert.Equal(t, []string{MovePyramid}, kinds(b), "it's full")
	scored := doKind(t, b, MovePyramid)
	require.Len(t, scored, 2)
	assert.Equal(t, []any{"acrobats", "p2", 5}, []any{scored[0].GetFeatureType(), scored[0].GetPlayerID(), scored[0].GetPoints()})
	assert.Equal(t, []any{"acrobats", "p1", 10}, []any{scored[1].GetFeatureType(), scored[1].GetPlayerID(), scored[1].GetPoints()})
	assert.Equal(t, 9, b.Players["p1"].Meeples)
	assert.Empty(t, b.ValidMoves())
	endTurn(t, b)

	play(t, b, -1, 1, testCloister)
	assert.Equal(t, []string{MoveAcrobat}, kinds(b), "the site is free again")
	doKind(t, b, MoveAcrobat)
	b.EndGame()
	assert.Equal(t, 15, b.Players["p1"].TotalScore, "5 for the acrobat still up there")

	// Someone with no part in a pyramid can't score it, nor one with no
	// meeple left join one.
	b = startedWith(t, BigTopExpansionID)
	putTile(b, Coord{0, 0}, btTiles["bt-acrobats-1"], "")
	for i := 0; i < 3; i++ {
		b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 0)
	}
	play(t, b, 1, 0, testCloister)
	assert.Empty(t, b.ValidMoves())
}

func TestTheRingmistress(t *testing.T) {
	b := startedWith(t, BigTopExpansionID)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{1, 0}, btTiles["bt-circus-1"], "")
	putTile(b, Coord{-1, -1}, btTiles["bt-acrobats-1"], "")
	putTile(b, Coord{2, 0}, btTiles["bt-acrobats-1"], "") // out of reach
	b.putPiece("p1", Ringmistress, Coord{0, 0}, 0)
	b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 0)
	b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 0)
	putTile(b, Coord{0, 1}, testCityCap.Rotated(180), "")
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 2)
	assert.Equal(t, "p2", events[0].GetPlayerID())
	assert.Equal(t, []any{"ringmistress", "p1", 4}, []any{events[1].GetFeatureType(), events[1].GetPlayerID(), events[1].GetPoints()}, "though p1 lost the city")

	b.putPiece("p1", Ringmistress, Coord{0, 0}, 1)
	b.ScoreIncompleteFeatures()
	assert.Equal(t, 4+3, b.Players["p1"].TotalScore, "a field, at the end")
}

func TestBigTopWholeGames(t *testing.T) {
	seen := map[string]int{}
	for _, su := range []struct {
		lookahead int
		ids       []string
	}{
		{1, []string{BigTopExpansionID}},
		{2, []string{BigTopExpansionID, HillsSheepExpansionID}},
		{1, []string{RiverExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID, InnsCathedralsExpansionID, TradersBuildersExpansionID, HillsSheepExpansionID, BigTopExpansionID}},
	} {
		for seed := int64(1); seed <= soak(8, 150); seed++ {
			b := pdGame(t, seed, su.lookahead, su.ids...)
			events := playOut(t, b, rand.New(rand.NewSource(seed)), func(b *GameBoard) {
				for _, placed := range b.Tiles {
					if zone := placed.Tile.siteOn(FeatureAcrobats); zone >= 0 {
						require.LessOrEqual(t, len(b.acrobatsOn(placed.Coord, zone)), 3)
					}
					if zone := placed.Tile.siteOn(FeatureCircus); zone >= 0 {
						require.Empty(t, b.acrobatsOn(placed.Coord, zone))
					}
				}
			})
			circuses := 0
			for _, placed := range b.Tiles {
				if placed.Tile.siteOn(FeatureCircus) >= 0 {
					circuses++
				}
			}
			require.Len(t, btState(t, b).Shows, circuses, "every show has scored")
			for _, e := range events {
				seen[e.GetFeatureType()]++
			}
		}
	}
	for _, kind := range []string{"show", "acrobats", "ringmistress"} {
		assert.Positive(t, seen[kind], "%s in %v", kind, seen)
	}
}

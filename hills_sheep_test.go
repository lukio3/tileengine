package tileengine

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHillsSheepTiles(t *testing.T) {
	checkTiles(t, HillsSheepExpansion(), map[string]string{
		"hs-hill-1":      "CFRR city:N road:SW field:ESW>0 field:SW",
		"hs-hill-2":      "CRRF city:N road:ES field:ESW>0 field:ES",
		"hs-hill-3":      "CFRF city:N road:S field:SW>0 field:ES>0",
		"hs-hill-4":      "CFFC city:NW field:ES>0",
		"hs-hill-5":      "FFRR road:W road:S field:NESW field:SW",
		"hs-hill-6":      "RFRF road:N road:S field:NSW field:NES",
		"hs-hill-7":      "CFCF city:N city:S field:EW>0>1",
		"hs-hill-8":      "CFFC city:N city:W field:ES>0>1",
		"hs-monastery-1": "CRRF monastery: city:N road:ES field:ESW>1 field:ES",
		"hs-monastery-2": "RRRF monastery: road:S road:NE field:NESW field:NE",
		"hs-vineyard-1":  "FCFF city:E field:NW>0 field:SW>0",
		"hs-vineyard-2":  "CCFC city:NW city:NE field:S>0>1",
		"hs-vineyard-3":  "CFFC city:NW field:ES>0",
		"hs-vineyard-4":  "CFRC city:N city:W road:S field:S>1 field:ES>0",
		"hs-vineyard-5":  "FCFC city:W city:E field:N>0>1 field:S>0>1",
		"hs-vineyard-6":  "FRRR road:EW road:S field:NEW field:ESW",
	})
	copies := map[TileSymbol]int{}
	total := 0
	for id, tile := range hsTiles {
		total += tile.Count
		for _, m := range TileMarks(id) {
			copies[m.Symbol] += tile.Count
		}
	}
	assert.Equal(t, 18, total)
	assert.Equal(t, map[TileSymbol]int{SymbolHill: 8, SymbolGeese: 8, SymbolVineyard: 8}, copies)
}

func hsState(t *testing.T, b *GameBoard) HillsSheepState {
	t.Helper()
	s, err := b.HillsSheep()
	require.NoError(t, err)
	return s
}

// withShepherd puts pid's shepherd in a field with this flock.
func withShepherd(t *testing.T, b *GameBoard, pid string, x, y, zone int, flock ...int) *Meeple {
	t.Helper()
	m := &Meeple{PlayerID: pid, Coord: Coord{x, y}, ZoneIndex: zone, Type: Shepherd, Active: true}
	b.Meeples = append(b.Meeples, m)
	b.Players[pid].Supply[Shepherd]--
	s := hsState(t, b)
	if s.Flocks == nil {
		s.Flocks = map[string][]int{}
	}
	s.Flocks[pid] = flock
	require.NoError(t, b.saveHillsSheep(s))
	return m
}

// A shepherd joins farmers but no other shepherd, and keeps farmers out. He
// draws a token as he goes down.
func TestPlacingAShepherd(t *testing.T) {
	b := startedWith(t, HillsSheepExpansionID)
	putTile(b, Coord{0, 0}, testCityCap, "")
	b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 1)
	play(t, b, 1, 0, testCityCap)
	assert.Equal(t, map[string][]MeepleSpot{Shepherd: {spot(1, 0, 1)}}, b.ValidPiecePlacements())
	require.NoError(t, b.PlacePiece("p1", Shepherd, Coord{1, 0}, 1))
	draw := hsState(t, b).LastDraw
	require.NotNil(t, draw)
	assert.Equal(t, "p1", draw.PlayerID)
	if draw.Sheep == 0 {
		assert.False(t, b.Meeples[1].Active)
		assert.Equal(t, 1, b.Players["p1"].Supply[Shepherd])
	} else {
		assert.Equal(t, []int{draw.Sheep}, hsState(t, b).Flocks["p1"])
	}

	b = startedWith(t, HillsSheepExpansionID)
	putTile(b, Coord{0, 0}, testCityCap, "")
	withShepherd(t, b, "p2", 0, 0, 1, 2)
	play(t, b, 1, 0, testCityCap)
	assert.Empty(t, b.ValidPiecePlacements(), "one shepherd to a field")
	assert.Equal(t, []int{0}, b.ValidMeeplePlacements, "and no farmer beside one")
}

// Every token in the bag comes up about as often as it should, and a wolf
// clears the whole field.
func TestDrawingFromTheBag(t *testing.T) {
	seen := map[int]int{}
	for i := 0; i < 1800; i++ {
		b := startedWith(t, HillsSheepExpansionID)
		b.DrawPile = b.DrawPile[:20]
		rand.New(rand.NewSource(int64(i))).Shuffle(20, func(x, y int) { b.DrawPile[x], b.DrawPile[y] = b.DrawPile[y], b.DrawPile[x] })
		putTile(b, Coord{0, 0}, testCityCap, "")
		mine := withShepherd(t, b, "p1", 0, 0, 1, 1, 1)
		theirs := withShepherd(t, b, "p2", 0, 0, 1, 4)
		b.growFlock(hsState(t, b), mine)
		s := hsState(t, b)
		seen[s.LastDraw.Sheep]++
		if s.LastDraw.Sheep == 0 {
			require.False(t, mine.Active || theirs.Active)
			require.Empty(t, s.Flocks)
		} else {
			require.Equal(t, []int{1, 1, s.LastDraw.Sheep}, s.Flocks["p1"])
		}
	}
	// 15 tokens are in the bag: 2 wolves, 2 ones, 5 twos, 5 threes, 1 four.
	for sheep, want := range map[int]int{0: 240, 1: 240, 2: 600, 3: 600, 4: 120} {
		assert.InDelta(t, want, seen[sheep], 75, "%d sheep", sheep)
	}
}

// Carrying his field on lets his owner grow the flock or bring it in; the
// flock scores for every shepherd there, the geese for whoever brought it in.
func TestHerdingTheFlock(t *testing.T) {
	board := func() *GameBoard {
		b := startedWith(t, HillsSheepExpansionID)
		putTile(b, Coord{0, 0}, hsTiles["hs-hill-7"], "") // one field, west to east, with geese
		putTile(b, Coord{1, 0}, hsTiles["hs-hill-7"], "")
		withShepherd(t, b, "p1", 0, 0, 2, 1, 4)
		withShepherd(t, b, "p2", 1, 0, 2, 3)
		return b
	}
	b := board()
	play(t, b, 0, 1, testCityCap.Rotated(180))
	assert.Equal(t, PhaseMeeple, b.Turn.Phase, "his field isn't carried on")

	b = board()
	play(t, b, -1, 0, testCityCap)
	require.Equal(t, Turn{PlayerID: "p1", Phase: PhaseStep, Stage: StagePlaced}, b.Turn)
	assert.Equal(t, []string{MoveHerd, MoveGrow}, kinds(b))
	b = reloadBoard(t, b, true)
	doKind(t, b, MoveHerd)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Empty(t, b.ValidPiecePlacements(), "his shepherd is still out")
	scored := endTurn(t, b)
	require.Len(t, scored, 3)
	assert.Equal(t, []any{"sheep", "p1", 8}, []any{scored[0].GetFeatureType(), scored[0].GetPlayerID(), scored[0].GetPoints()})
	assert.Equal(t, []any{"sheep", "p2", 8}, []any{scored[1].GetFeatureType(), scored[1].GetPlayerID(), scored[1].GetPoints()})
	assert.Equal(t, []any{"geese", "p1", 2}, []any{scored[2].GetFeatureType(), scored[2].GetPlayerID(), scored[2].GetPoints()})
	assert.Equal(t, HillsSheepState{}, hsState(t, b), "everything is back in the bag")
	for _, p := range b.Players {
		assert.Equal(t, 1, p.Supply[Shepherd])
	}

	b = board()
	play(t, b, -1, 0, testCityCap)
	doKind(t, b, MoveGrow)
	s := hsState(t, b)
	if s.LastDraw.Sheep > 0 {
		assert.Len(t, s.Flocks["p1"], 3)
	}
	assert.Empty(t, endTurn(t, b))
	assert.False(t, hsState(t, b).Chosen)
}

// An enclosed field has to be brought in, wherever the tile went.
func TestAnEnclosedFieldIsHerded(t *testing.T) {
	b := startedWith(t, HillsSheepExpansionID)
	putTile(b, Coord{0, 0}, icTiles["ic-plain-5"], "") // a field closed in by four cities
	withShepherd(t, b, "p1", 0, 0, 4, 3)
	play(t, b, 0, 1, testCityCap.Rotated(180))
	assert.Equal(t, PhaseMeeple, b.Turn.Phase, "no choice to make")
	scored := endTurn(t, b)
	require.Len(t, scored, 1)
	assert.Equal(t, 3, scored[0].GetPoints())
}

// Those with a meeple on a hill win a tie, and only a tie.
func TestHillsBreakTies(t *testing.T) {
	b := startedWith(t, HillsSheepExpansionID)
	putTile(b, Coord{0, 0}, hsTiles["hs-hill-3"], "") // road from the gate to the south
	putTile(b, Coord{0, -1}, roadEnd(b).Rotated(180), "")
	b.putPiece("p1", OrdinaryMeeple, Coord{0, -1}, slices.IndexFunc(roadEnd(b).Zones, func(z FeatureZone) bool { return z.Type == FeatureRoad }))
	b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 1)
	road := groupAt(t, b, Coord{0, 0}, 1)
	require.Len(t, road.Meeples, 2)
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, "p2", events[0].GetPlayerID())

	tied := []string{"p1", "p2"}
	assert.Equal(t, tied, b.breakTie(&FeatureGroup{Meeples: []*Meeple{
		{PlayerID: "p1", Coord: Coord{0, 0}, Active: true}, {PlayerID: "p2", Coord: Coord{0, 0}, Active: true},
	}}, tied), "both are on the hill")
}

// A tile goes under each hill, and vineyards add to a finished monastery.
func TestHillsAndVineyards(t *testing.T) {
	b := startedWith(t, HillsSheepExpansionID)
	n := len(b.DrawPile)
	play(t, b, 0, 0, hsTiles["hs-hill-4"])
	assert.Len(t, b.DrawPile, n-1-1, "one drawn, one under the hill")
	assert.Equal(t, 1, hsState(t, b).UnderHills)

	for want, id := range map[int]string{9: "", 12: "hs-vineyard-3"} {
		b = startedWith(t, HillsSheepExpansionID)
		for _, c := range grid(-1, 1, -1, 1) {
			tile := testCloister
			if c == (Coord{1, 1}) && id != "" {
				tile = hsTiles[id]
			}
			putTile(b, c, tile, "")
		}
		b.putPiece("p1", OrdinaryMeeple, Coord{0, 0}, 0)
		assert.Equal(t, want, b.ScoreCompletedFeatures()[0].GetPoints())
	}
}

func TestHillsSheepWholeGames(t *testing.T) {
	seen := map[string]int{}
	for _, su := range []struct {
		lookahead int
		ids       []string
	}{
		{1, []string{HillsSheepExpansionID}},
		{2, []string{HillsSheepExpansionID, TradersBuildersExpansionID}},
		{1, []string{RiverExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID, InnsCathedralsExpansionID, TradersBuildersExpansionID, HillsSheepExpansionID}},
	} {
		for seed := int64(1); seed <= soak(8, 150); seed++ {
			b := pdGame(t, seed, su.lookahead, su.ids...)
			events := playOut(t, b, rand.New(rand.NewSource(seed)), func(b *GameBoard) {
				s := hsState(t, b)
				for pid, flock := range s.Flocks {
					m, _ := b.shepherdOf(pid)
					require.NotNil(t, m, "a flock without its shepherd")
					require.False(t, slices.Contains(flock, 0))
				}
				if s.LastDraw != nil && s.LastDraw.Sheep == 0 {
					seen["wolf"]++
				}
			})
			for _, e := range events {
				seen[e.GetFeatureType()]++
			}
		}
	}
	for _, kind := range []string{"wolf", "sheep", "geese"} {
		assert.Positive(t, seen[kind], "%s in %v", kind, seen)
	}
}

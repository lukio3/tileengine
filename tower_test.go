package tileengine

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTowerTiles(t *testing.T) {
	checkTiles(t, TowerExpansion(), map[string]string{
		"tw-thief-1":  "RCRC city:EW road:NS field:N>0 field:N>0 field:S>0 field:S>0",
		"tw-thief-2":  "CRCR city:N city:S road:EW field:EW>0 field:EW>1",
		"tw-thief-3":  "CCRC city:NEW road:S field:S>0 field:S>0",
		"tw-thief-4":  "CCCC city:NEW+shield city:S field:>0>1",
		"tw-thief-5":  "RRRR road:NW road:ES field:NW field:NESW field:ES",
		"tw-thief-6":  "CFFF city:N field:ESW>0",
		"tw-thief-7":  "CFFC city:N city:W field:ES>0>1",
		"tw-thief-8":  "CFRF city:N road:S field:SW>0 field:ES>0",
		"tw-thief-9":  "CFRR city:N road:SW field:ESW>0 field:SW",
		"tw-thief-10": "CRFR city:N road:EW field:W>0 field:E>0 field:ESW",
		"tw-thief-11": "CRFC city:NW road:E field:E>0 field:E>0 field:S>0",
		"tw-thief-12": "CFFC city:NW field:ES>0",
		"tw-tower-1":  "FFRR tower: road:W road:S field:NESW field:SW",
		"tw-tower-2":  "RRFR tower: road:N road:E road:W field:NW field:NE field:ESW",
		"tw-tower-3":  "RRRR tower: road:N road:E road:S road:W field:NW field:NE field:ES field:SW",
		"tw-tower-4":  "FFFF tower: field:NESW",
		"tw-tower-5":  "FFFF tower: monastery: field:NESW",
		"tw-tower-6":  "CFFF tower: city:N field:ESW>1",
	})
	values := map[int]int{}
	for id := range twTiles {
		values[thiefOn(id)]++
	}
	assert.Equal(t, map[int]int{0: 6, 1: 2, 2: 2, 3: 2, 4: 2, 5: 2, 6: 2}, values)
	b := gameWith(t, 1, TowerExpansionID)
	assert.Len(t, b.DrawPile, 72+13)
	for _, id := range twAside {
		assert.NotContains(t, b.DrawPile, id)
	}
}

func twState(t *testing.T, b *GameBoard) TowerState {
	t.Helper()
	s, err := b.Towers()
	require.NoError(t, err)
	return s
}

// towerAt puts a tower this high on the board.
func towerAt(t *testing.T, b *GameBoard, c Coord, floors int) {
	t.Helper()
	putTile(b, c, twTiles["tw-tower-4"], "")
	s := twState(t, b)
	s.Towers = append(s.Towers, Tower{Coord: c, Floors: floors})
	require.NoError(t, b.saveTowers(s))
}

// nextTurnWith ends the turn with this tile waiting in p2's rack, and
// returns what the start of p2's turn scored.
func nextTurnWith(t *testing.T, b *GameBoard, id string) []ScoringEvent {
	t.Helper()
	b.Players["p2"].TileRack = []Tile{twTiles[id]}
	return endTurn(t, b)
}

func TestWatchmen(t *testing.T) {
	b := startedWith(t, TowerExpansionID)
	b.DrawPile = slices.DeleteFunc(b.DrawPile, func(id string) bool { return thiefOn(id) > 0 }) // no thieves for now
	b.Players["p2"].TileRack = []Tile{testCloister}
	towerAt(t, b, Coord{0, 0}, 2)
	putTile(b, Coord{1, 0}, testCloister, "")
	putTile(b, Coord{2, 0}, testCloister, "")
	play(t, b, 3, 0, testCloister)
	assert.Empty(t, b.ValidMoves(), "out of reach")
	endTurn(t, b)
	play(t, b, 2, 1, testCloister)
	assert.Empty(t, b.ValidMoves(), "only straight on")
	endTurn(t, b)
	play(t, b, 0, 1, testCloister)
	require.Equal(t, []string{MoveWatchman}, kinds(b))
	assert.Empty(t, doKind(t, b, MoveWatchman))
	assert.Equal(t, PhaseScore, b.Turn.Phase, "it takes the meeple step")
	assert.Equal(t, 6, b.Players["p1"].Meeples)
	endTurn(t, b)

	// An opponent may take the tower, for 2 points to its watchman's owner.
	play(t, b, 0, -1, testCloister)
	scored := doKind(t, b, MoveWatchman)
	require.Len(t, scored, 1)
	assert.Equal(t, []any{"ousted", "p1", 2}, []any{scored[0].GetFeatureType(), scored[0].GetPlayerID(), scored[0].GetPoints()})
	assert.Equal(t, 7, b.Players["p1"].Meeples)
	endTurn(t, b)
	turnFor(b, "p2")
	play(t, b, -1, 0, testCloister)
	assert.Empty(t, b.ValidMoves(), "not against oneself")
}

func TestBuildingATower(t *testing.T) {
	b := startedWith(t, TowerExpansionID)
	play(t, b, 0, 0, twTiles["tw-tower-6"])
	assert.Equal(t, []Tower{{Coord: Coord{0, 0}, Floors: 1}}, twState(t, b).Towers)
	assert.NotContains(t, b.ValidMeeplePlacements, 0)
	assert.Equal(t, []string{MoveWatchman}, kinds(b))
}

func TestThieves(t *testing.T) {
	b := startedWith(t, TowerExpansionID)
	towerAt(t, b, Coord{0, 0}, 1)
	towerAt(t, b, Coord{1, 0}, 5)
	towerAt(t, b, Coord{2, 0}, 3)
	b.putPiece("p1", OrdinaryMeeple, Coord{2, 0}, 0)
	b.putPiece("p1", OrdinaryMeeple, Coord{1, 0}, 0)
	b.sendHome(b.Meeples[1])
	play(t, b, 0, 1, testCloister)
	scored := nextTurnWith(t, b, "tw-thief-4")
	require.Len(t, scored, 1)
	assert.Equal(t, []any{"thieves", "p1", 6}, []any{scored[0].GetFeatureType(), scored[0].GetPlayerID(), scored[0].GetPoints()})
	assert.Equal(t, 7, b.Players["p1"].Meeples)
	s := twState(t, b)
	assert.Equal(t, []Tower{{Coord{0, 0}, 2}, {Coord{1, 0}, 5}, {Coord{2, 0}, 3}}, s.Towers, "the empty ones grow, up to 5")
	assert.Equal(t, "tw-thief-4", b.Players["p2"].TileRack[0].ID, "and the tile is played as usual")
	assert.Empty(t, s.Stolen)
	b = reloadBoard(t, b, true)

	// It has its effect only once.
	assert.Equal(t, PhasePlace, b.Turn.Phase)
	b.startPlacing(0)
	assert.Equal(t, s, twState(t, b))

	// With nobody on a tower the next one is stolen.
	turnFor(b, "p1")
	play(t, b, 0, 2, testCloister)
	assert.Empty(t, nextTurnWith(t, b, "tw-thief-7"))
	s = twState(t, b)
	assert.Equal(t, "tw-thief-7", s.Stolen)
	assert.Equal(t, 3, s.Towers[0].Floors)
	assert.Contains(t, twAside, b.Players["p2"].TileRack[0].ID)
	assert.Equal(t, []string{b.Players["p2"].TileRack[0].ID}, s.Used)

	// Its points go to the next watchmen to score.
	b.putPiece("p1", OrdinaryMeeple, Coord{0, 0}, 0)
	turnFor(b, "p1")
	play(t, b, 0, 3, testCloister)
	scored = nextTurnWith(t, b, "tw-thief-3")
	require.Len(t, scored, 1)
	assert.Equal(t, 5+3, scored[0].GetPoints())
	assert.Empty(t, twState(t, b).Stolen)
}

func TestThievesWithNothingToSwap(t *testing.T) {
	b := startedWith(t, TowerExpansionID)
	require.NoError(t, b.saveTowers(TowerState{Met: []string{"x"}, Used: twAside}))
	b.DrawPile = []string{"tw-thief-1", "tile-A"}
	b.Players["p1"].TileRack = nil
	play(t, b, 0, 0, testCloister)
	b.DrawPile = []string{"tw-thief-1", "tile-A"}
	nextTurnWith(t, b, "tw-thief-2")
	assert.Equal(t, "tile-A", b.Players["p2"].TileRack[0].ID, "the next was a thief too")
	assert.Equal(t, "tw-thief-1", twState(t, b).Stolen, "only the last is kept")

	b.DrawPile = nil
	turnFor(b, "p1")
	play(t, b, 1, 0, testCloister)
	nextTurnWith(t, b, "tw-thief-5")
	assert.Equal(t, "tw-thief-5", b.Players["p2"].TileRack[0].ID, "with no tile to have instead, it is played")
	assert.Equal(t, "tw-thief-1", twState(t, b).Stolen)
}

func TestFloorsRunOut(t *testing.T) {
	b := startedWith(t, TowerExpansionID)
	for i, n := range []int{5, 5, 5, 3, 1} {
		towerAt(t, b, Coord{i, 0}, n)
	}
	assert.Equal(t, 1, twState(t, b).FloorsLeft())
	play(t, b, 0, 1, testCloister)
	nextTurnWith(t, b, "tw-thief-1")
	assert.Equal(t, []Tower{{Coord{3, 0}, 4}, {Coord{4, 0}, 1}}, twState(t, b).Towers[3:], "the older one gets it")
}

func TestWatchmenAtTheEnd(t *testing.T) {
	b := startedWith(t, TowerExpansionID)
	towerAt(t, b, Coord{0, 0}, 1)
	towerAt(t, b, Coord{1, 0}, 1)
	b.putPiece("p1", OrdinaryMeeple, Coord{0, 0}, 0)
	b.putPiece("p1", OrdinaryMeeple, Coord{1, 0}, 0)
	s := twState(t, b)
	s.Stolen = "tw-thief-4"
	require.NoError(t, b.saveTowers(s))
	b.EndGame()
	assert.Equal(t, 2*(5+6), b.Players["p1"].TotalScore)
}

func TestTowerWholeGames(t *testing.T) {
	seen := map[string]int{}
	for _, ids := range [][]string{
		{TowerExpansionID},
		{TowerExpansionID, AbbeyMayorExpansionID, TradersBuildersExpansionID, BridgesCastlesExpansionID},
		{RiverExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID, InnsCathedralsExpansionID, HillsSheepExpansionID, BigTopExpansionID, AbbeyMayorExpansionID, CountKingExpansionID, TowerExpansionID},
	} {
		for seed := int64(1); seed <= soak(6, 100); seed++ {
			b := pdGame(t, seed, 1, ids...)
			for _, e := range playOut(t, b, rand.New(rand.NewSource(seed)), func(b *GameBoard) {
				s := twState(t, b)
				require.GreaterOrEqual(t, s.FloorsLeft(), 0)
				for _, tower := range s.Towers {
					require.LessOrEqual(t, tower.Floors, highestTower)
				}
			}) {
				seen[e.GetFeatureType()]++
			}
		}
	}
	if soak(0, 1) == 1 { // too rare for a few games with random moves
		assert.Positive(t, seen["watchmen"])
	}
	for _, kind := range []string{"thieves", "ousted"} {
		assert.Positive(t, seen[kind], "%s in %v", kind, seen)
	}
}

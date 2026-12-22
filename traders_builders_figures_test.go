package tileengine

import (
	"encoding/json"
	"math/rand"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// kinds lists the kinds of the moves open now.
func kinds(b *GameBoard) []string {
	var out []string
	for _, m := range b.ValidMoves() {
		out = append(out, m.Kind)
	}
	return out
}

// doKind makes the first open move of this kind.
func doKind(t *testing.T, b *GameBoard, kind string) []ScoringEvent {
	t.Helper()
	moves := b.ValidMoves()
	at := slices.IndexFunc(moves, func(m Move) bool { return m.Kind == kind })
	require.GreaterOrEqual(t, at, 0, "no move %s in %v", kind, kinds(b))
	scored, _, err := b.DoMove(moves[at])
	require.NoError(t, err)
	return scored
}

// The builder goes down beside a meeple just put on a road or in a city, and
// nowhere else.
func TestPlacingTheBuilder(t *testing.T) {
	b := startedWith(t, TradersBuildersExpansionID)
	play(t, b, 0, 0, testRoadStraight) // west to east
	assert.Empty(t, b.ValidMoves(), "not without a meeple")
	require.NoError(t, b.PlaceMeeple(Coord{0, 0}, 0, "p1"))
	assert.Equal(t, []Move{{PlayerID: "p1", Expansion: TradersBuildersExpansionID, Kind: MoveBuilder, Meeple: 0}}, b.ValidMoves())
	doKind(t, b, MoveBuilder)
	assert.Equal(t, map[string]int{"p1": 0}, tbState(t, b).Builders)
	assert.Empty(t, b.ValidMoves(), "once")
	endTurn(t, b)
	assert.Equal(t, Turn{PlayerID: "p2", Phase: PhasePlace}, b.Turn, "putting her down earns nothing")

	// p2 carries the road on: nothing for anyone. A meeple can go without her.
	play(t, b, 1, 0, testRoadStraight)
	require.NoError(t, b.PlaceMeeple(Coord{1, 0}, 1, "p2"))
	assert.Equal(t, []string{MovePig}, kinds(b), "it stands in a field")
	endTurn(t, b)
	assert.Equal(t, "p1", b.Turn.PlayerID)
	assert.Empty(t, b.ValidMoves())
	assert.Nil(t, tbState(t, b).Placed)

	// p1 already has her out.
	play(t, b, 0, 1, testCityCap)
	require.NoError(t, b.PlaceMeeple(Coord{0, 1}, 0, "p1"))
	assert.Empty(t, b.ValidMoves())
}

// Carrying her road on earns a second turn, in which she may go down again
// but not earn a third.
func TestTheBuildersSecondTurn(t *testing.T) {
	b := startedWith(t, TradersBuildersExpansionID)
	putTile(b, Coord{0, 0}, testRoadStraight, "p1")
	b.putPiece("p1", OrdinaryMeeple, Coord{0, 0}, 0)
	doBuilder(t, b, "p1", 0)

	play(t, b, 1, 0, testRoadStraight)
	assert.Empty(t, tbState(t, b).Builders)
	assert.Equal(t, "p1", tbState(t, b).Again)
	assert.True(t, b.Meeples[0].Active, "her meeple stays")
	b = reloadBoard(t, b, true)
	endTurn(t, b)
	assert.Equal(t, Turn{PlayerID: "p1", Phase: PhasePlace, Extra: true}, b.Turn)
	play(t, b, 0, 1, testCityCap)
	require.NoError(t, b.PlaceMeeple(Coord{0, 1}, 0, "p1"))
	doKind(t, b, MoveBuilder)
	endTurn(t, b)
	assert.Equal(t, Turn{PlayerID: "p2", Phase: PhasePlace}, b.Turn)
	assert.Equal(t, map[string]int{"p1": 1}, tbState(t, b).Builders)

	// Carrying on something else, or fog beside her city, earns nothing.
	turnFor(b, "p1")
	play(t, b, 2, 0, testRoadStraight)
	endTurn(t, b)
	assert.Equal(t, "p2", b.Turn.PlayerID)
	turnFor(b, "p1")
	play(t, b, 0, 2, testFog)
	assert.Empty(t, tbState(t, b).Again)
}

func doBuilder(t *testing.T, b *GameBoard, pid string, meeple int) {
	t.Helper()
	s := tbState(t, b)
	s.Builders, s.Placed = map[string]int{pid: meeple}, nil
	require.NoError(t, b.saveTradersBuilders(s))
}

// Finishing her feature earns the second turn too, and the dragon eating
// her meeple afterwards doesn't take it away. Eaten before, she goes home.
func TestTheBuilderAndTheDragon(t *testing.T) {
	b := startedWith(t, TradersBuildersExpansionID, PrincessDragonExpansionID)
	for x := 0; x < 3; x++ {
		putTile(b, Coord{x, 0}, testRoadStraight, "")
	}
	at := Coord{0, 0}
	require.NoError(t, b.savePrincessDragon(PrincessDragonState{Dragon: &at}))
	b.putPiece("p1", OrdinaryMeeple, Coord{1, 0}, 0)
	doBuilder(t, b, "p1", 0)
	play(t, b, 3, 0, pdTiles["pd-dragon-9"].Rotated(90)) // carries the road on, and wakes the dragon
	require.Equal(t, PhaseDragon, b.Turn.Phase)
	_, err := b.MoveDragon("p1", East)
	require.NoError(t, err)
	assert.False(t, b.Meeples[0].Active)
	for b.Turn.Phase == PhaseDragon {
		_, err := b.MoveDragon(pdState(t, b).Journey.Mover, b.ValidDragonMoves()[0])
		require.NoError(t, err)
	}
	endTurn(t, b)
	assert.True(t, b.Turn.Extra)

	b.putPiece("p2", OrdinaryMeeple, Coord{2, 0}, 0)
	doBuilder(t, b, "p2", 1)
	b.sendHome(b.Meeples[1])
	assert.Empty(t, tbState(t, b).Builders)
}

// With the river, the lake never comes out while others hold river tiles.
func TestTheBuilderWaitsForTheLake(t *testing.T) {
	b := gameWith(t, 1, RiverExpansionID, TradersBuildersExpansionID)
	require.NoError(t, b.StartGame())
	pid := b.Turn.PlayerID
	b.putPiece(pid, OrdinaryMeeple, Coord{0, 0}, 1)
	doBuilder(t, b, pid, 0)
	rackOf(b, riverLakeID)
	assert.True(t, b.lakeTooSoon(pid))
	b.DrawPile = nil
	for _, p := range b.Players {
		if p.ID != pid {
			p.TileRack = []Tile{b.TileCatalog["tile-B"]}
		}
	}
	assert.False(t, b.lakeTooSoon(pid), "it is the last river tile")
}

// pigBoard has a finished shield city about to be closed at (0,1), and
// farmers of both players in the field below it.
func pigBoard(t *testing.T) *GameBoard {
	b := startedWith(t, TradersBuildersExpansionID)
	putTile(b, Coord{0, 0}, testCityCapShield, "")
	putTile(b, Coord{1, 0}, testCityCap, "")
	putTile(b, Coord{1, 1}, testCityCap.Rotated(180), "") // a finished city in the same field
	b.putPiece("p1", OrdinaryMeeple, Coord{0, 0}, 1)
	b.putPiece("p2", OrdinaryMeeple, Coord{1, 0}, 1)
	b.putPiece("p2", OrdinaryMeeple, Coord{1, 0}, 1)
	s := tbState(t, b)
	s.Pigs, s.Placed = map[string]int{"p1": 0, "p2": 1}, nil
	require.NoError(t, b.saveTradersBuilders(s))
	return b
}

// A finished city with a shield scores every pig, whoever has the most
// farmers; then each owner may take the farmer back.
func TestPigsScore(t *testing.T) {
	b := pigBoard(t)
	turnFor(b, "p2")
	play(t, b, 0, 1, testCityCap.Rotated(180))
	scored := endTurn(t, b)
	require.Len(t, scored, 2)
	for i, pid := range []string{"p2", "p1"} {
		assert.Equal(t, pid, scored[i].GetPlayerID(), "starting with the player on turn")
		assert.Equal(t, "pig", scored[i].GetFeatureType())
		assert.Equal(t, 6, scored[i].GetPoints(), "two finished cities")
	}
	assert.Empty(t, tbState(t, b).Pigs, "the pigs are home")
	assert.Equal(t, []Move{
		{PlayerID: "p2", Expansion: TradersBuildersExpansionID, Kind: MoveKeepFarmer, Meeple: 1, Coord: Coord{1, 0}, ZoneIndex: 1},
		{PlayerID: "p2", Expansion: TradersBuildersExpansionID, Kind: MoveTakeFarmer, Meeple: 1, Coord: Coord{1, 0}, ZoneIndex: 1},
	}, b.ValidMoves())
	b = reloadBoard(t, b, true)
	doKind(t, b, MoveTakeFarmer)
	assert.Equal(t, "p1", b.ValidMoves()[0].PlayerID)
	doKind(t, b, MoveKeepFarmer)
	assert.False(t, b.Meeples[1].Active)
	assert.True(t, b.Meeples[0].Active)
	assert.Equal(t, 6, b.Players["p2"].Meeples)
	assert.Equal(t, Turn{PlayerID: "p1", Phase: PhasePlace}, b.Turn)
}

func TestPigsWaitForAShield(t *testing.T) {
	b := pigBoard(t)
	play(t, b, 2, 0, testCityCap)
	endTurn(t, b)
	turnFor(b, "p1")
	play(t, b, 2, 1, testCityCap.Rotated(180)) // a finished city without a shield
	assert.Empty(t, endTurn(t, b))
	assert.Len(t, tbState(t, b).Pigs, 2)

	total := b.Players["p1"].InGameScore
	b.EndGame()
	assert.Equal(t, total, b.Players["p1"].TotalScore, "nothing for the pig at the end; p2 has the field")
}

// A pig goes home with its farmer, and the big meeple can have one.
func TestPigsFollowTheirFarmers(t *testing.T) {
	b := startedWith(t, TradersBuildersExpansionID, InnsCathedralsExpansionID)
	play(t, b, 0, 0, testCityCap)
	require.NoError(t, b.PlacePiece("p1", BigMeeple, Coord{0, 0}, 1))
	doKind(t, b, MovePig)
	assert.Equal(t, map[string]int{"p1": 0}, tbState(t, b).Pigs)
	b.sendHome(b.Meeples[0])
	assert.Empty(t, tbState(t, b).Pigs)
	raw, err := json.Marshal(b)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "expansionState", "nothing left to save")
}

// soak is how many games to play: a few on every run, more by hand with
// TILEENGINE_SOAK=1.
func soak(few, many int64) int64 {
	if os.Getenv("TILEENGINE_SOAK") != "" {
		return many
	}
	return few
}

// Over whole games, alone and with the others, the tokens held match the
// goods in finished cities, and every builder and pig stands beside a
// meeple of its owner's that is on the board.
func TestTradersBuildersWholeGames(t *testing.T) {
	seen := map[string]int{}
	for _, su := range []struct {
		lookahead int
		ids       []string
	}{
		{1, []string{TradersBuildersExpansionID}},
		{3, []string{TradersBuildersExpansionID, InnsCathedralsExpansionID}},
		{1, []string{RiverExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID, InnsCathedralsExpansionID, TradersBuildersExpansionID}},
	} {
		for seed := int64(1); seed <= soak(8, 150); seed++ {
			b := pdGame(t, seed, su.lookahead, su.ids...)
			events := playOut(t, b, rand.New(rand.NewSource(seed)), func(b *GameBoard) {
				s := tbState(t, b)
				for pid, i := range s.Builders {
					require.True(t, b.Meeples[i].Active && b.Meeples[i].PlayerID == pid)
					seen["builder"]++
				}
				for pid, i := range s.Pigs {
					require.True(t, b.Meeples[i].Active && b.Meeples[i].PlayerID == pid)
					seen["pig out"]++
				}
				if b.Turn.Extra {
					seen["extra"]++
				}
			})
			for _, e := range events {
				seen[e.GetFeatureType()]++
			}
			held, want := map[BonusType]int{}, map[BonusType]int{}
			for _, goods := range tbState(t, b).Goods {
				for kind, n := range goods {
					held[kind] += n
				}
			}
			for _, g := range b.featuresInBoardOrder() {
				if g.Type != FeatureCity || !b.IsCityComplete(g) {
					continue
				}
				for _, z := range g.Zones {
					if bonus := b.tileMap[z.Coord].Tile.Zones[z.ZoneIndex].Bonus; bonus.isGoods() {
						want[bonus.Type]++
					}
				}
			}
			require.Equal(t, want, held, "%v seed %d", su.ids, seed)
		}
	}
	for _, kind := range []string{"builder", "extra", "pig", "goods_wine", "goods_grain", "goods_cloth"} {
		assert.Positive(t, seen[kind], "%s in %v", kind, seen)
	}
}

package tileengine

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// auctionGame is a game of three where p1 has just placed a bazaar.
func auctionGame(t *testing.T) *GameBoard {
	t.Helper()
	b := gameWith(t, 1, BridgesCastlesExpansionID)
	require.NoError(t, b.AddPlayer("p3", "Cleo"))
	require.NoError(t, b.StartGame())
	b.Order = []string{"p1", "p2", "p3"}
	turnFor(b, "p1")
	play(t, b, 0, 0, bcTiles["bc-bazaar-1"])
	b.Players["p1"].TileRack[0] = b.TileCatalog["tile-A"]
	b.Players["p2"].TileRack[0] = b.TileCatalog["tile-B"]
	b.Players["p3"].TileRack[0] = b.TileCatalog["tile-C"]
	for _, p := range b.Players {
		p.InGameScore = 5
	}
	_, _, err := b.EndTurn()
	require.NoError(t, err)
	return b
}

// choose makes the open move of this kind and choice, and checks whose it is.
func choose(t *testing.T, b *GameBoard, pid, kind, choice string) []ScoringEvent {
	t.Helper()
	for _, m := range b.ValidMoves() {
		if m.Kind == kind && m.Choice == choice {
			require.Equal(t, pid, m.PlayerID)
			scored, _, err := b.DoMove(m)
			require.NoError(t, err)
			return scored
		}
	}
	require.Fail(t, "no such move", "%s %s in %+v", kind, choice, b.ValidMoves())
	return nil
}

func firstTile(b *GameBoard, pid string) string { return b.Players[pid].TileRack[0].ID }

func TestAnAuction(t *testing.T) {
	b := auctionGame(t)
	assert.Equal(t, PhaseStep, b.Turn.Phase)
	assert.Equal(t, []string{MoveOffer, MoveOffer, MoveOffer}, kinds(b))
	choose(t, b, "p2", MoveOffer, "tile-C")
	assert.Len(t, b.ValidMoves(), 1+5, "p3 has 5 points to bid")
	choose(t, b, "p3", MoveBid, "2")
	b = reloadBoard(t, b, true)
	assert.Len(t, b.ValidMoves(), 1+3)
	choose(t, b, "p1", MoveBid, "4")
	assert.Equal(t, []string{MoveSell, MoveBuy}, kinds(b))
	scored := choose(t, b, "p2", MoveSell, "4")
	require.Len(t, scored, 2)
	assert.Equal(t, 1, b.Players["p1"].InGameScore)
	assert.Equal(t, 9, b.Players["p2"].InGameScore)

	// p1 has one, so p2 and p3 are left, and p2 still sells first.
	choose(t, b, "p2", MoveOffer, "tile-A")
	choose(t, b, "p3", MoveBid, "1")
	choose(t, b, "p2", MoveBuy, "1")
	assert.Equal(t, 8, b.Players["p2"].InGameScore)
	assert.Equal(t, 6, b.Players["p3"].InGameScore)

	assert.Equal(t, []any{"p2", PhasePlace}, []any{b.Turn.PlayerID, b.Turn.Phase}, "the last one goes for nothing, and play goes on")
	assert.Equal(t, []string{"tile-C", "tile-A", "tile-B"}, []string{firstTile(b, "p1"), firstTile(b, "p2"), firstTile(b, "p3")})
	assert.Equal(t, 3, bcState(t, b).Quiet)

	// No other until each has played theirs.
	next := []Coord{{1, 0}, {2, 0}, {3, 0}, {4, 0}}
	for i := 0; i < 3; i++ {
		play(t, b, next[i].X, next[i].Y, bcTiles["bc-bazaar-1"])
		endTurn(t, b)
		assert.Equal(t, PhasePlace, b.Turn.Phase, "turn %d", i)
	}
	play(t, b, 4, 0, bcTiles["bc-bazaar-1"])
	_, _, err := b.EndTurn()
	require.NoError(t, err)
	assert.Equal(t, MoveOffer, b.ValidMoves()[0].Kind)
}

func TestAnAuctionNobodyBidsIn(t *testing.T) {
	b := auctionGame(t)
	choose(t, b, "p2", MoveOffer, "tile-A")
	choose(t, b, "p3", MovePass, "")
	choose(t, b, "p1", MovePass, "")
	b.Players["p1"].InGameScore = 0
	choose(t, b, "p3", MoveOffer, "tile-B")
	assert.Equal(t, []string{MovePass}, kinds(b), "with no points there is nothing to bid")
	choose(t, b, "p1", MovePass, "")
	assert.Equal(t, []string{"tile-C", "tile-A", "tile-B"}, []string{firstTile(b, "p1"), firstTile(b, "p2"), firstTile(b, "p3")})
}

// Someone always away still gets a tile.
func TestAnAuctionByItself(t *testing.T) {
	b := auctionGame(t)
	for b.Turn.Phase == PhaseStep {
		_, _, _, err := b.AutoMove()
		require.NoError(t, err)
	}
	assert.Equal(t, "p2", b.Turn.PlayerID)
}

func TestNoAuctionWithoutTiles(t *testing.T) {
	b := gameWith(t, 1, BridgesCastlesExpansionID)
	require.NoError(t, b.StartGame())
	b.DrawPile = nil
	b.Players[b.Turn.PlayerID].TileRack = nil
	play(t, b, 0, 0, bcTiles["bc-bazaar-1"])
	endTurn(t, b)
	assert.NotEqual(t, PhaseStep, b.Turn.Phase)
}

func TestAuctionsInWholeGames(t *testing.T) {
	seen := map[string]int{}
	for seed := int64(1); seed <= soak(8, 100); seed++ {
		b := pdGame(t, seed, 1+int(seed%2), BridgesCastlesExpansionID, AbbeyMayorExpansionID, TradersBuildersExpansionID)
		playOut(t, b, rand.New(rand.NewSource(seed)), func(b *GameBoard) {
			for _, m := range b.ValidMoves() {
				seen[m.Kind]++
			}
			for _, p := range b.Players {
				require.GreaterOrEqual(t, p.InGameScore, 0)
			}
		})
	}
	for _, kind := range []string{MoveOffer, MovePass, MoveBid, MoveSell, MoveBuy} {
		assert.Positive(t, seen[kind], kind)
	}
}

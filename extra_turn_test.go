package tileengine

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	// Always asks for an extra turn.
	RegisterExpansion(&Expansion{ID: "test-again", Version: 1,
		Tiles: map[string]Tile{"again": testExtraTile("again")},
		Rules: ExpansionRules{ExtraTurn: func(gb *GameBoard) bool {
			hookLog(gb, "test-again", gb.Turn.PlayerID)
			return true
		}},
	})
}

// Each player gets a second full turn and never a third. The rules for the
// start of a turn run once for the two.
func TestExtraTurn(t *testing.T) {
	b := gameWith(t, 1, "test-again", PrincessDragonExpansionID)
	require.NoError(t, b.StartGame())
	b.Order = []string{"p1", "p2"}
	turnFor(b, "p1")
	play(t, b, 0, 0, testCityTube)
	require.NoError(t, b.PlaceMeeple(Coord{0, 0}, 0, "p1"))
	at, i := Coord{0, 0}, 0
	require.NoError(t, b.savePrincessDragon(PrincessDragonState{Fairy: &at, FairyMeeple: &i}))
	assert.Empty(t, endTurn(t, b))
	assert.Equal(t, Turn{PlayerID: "p1", Phase: PhasePlace, Extra: true}, b.Turn)
	assert.NotEmpty(t, b.Players["p1"].TileRack)

	b = reloadBoard(t, b, true)
	play(t, b, 0, 1, testCityCap.Rotated(180))
	require.NoError(t, b.PlaceMeeple(Coord{0, 1}, 1, "p1"), "a meeple step of its own")
	assert.Empty(t, endTurn(t, b), "no fairy point between the two")
	assert.Equal(t, Turn{PlayerID: "p2", Phase: PhasePlace}, b.Turn)

	play(t, b, 0, -1, testCityCap)
	assert.Len(t, endTurn(t, b), 2, "the first half scores its own features: the city and the fairy's 3")
	assert.True(t, b.Turn.Extra)
}

// With no tile left there is no extra turn, and games with it always end.
func TestExtraTurnsOverWholeGames(t *testing.T) {
	for seed := int64(0); seed < 8; seed++ {
		b := gameWith(t, seed, "test-again", PrincessDragonExpansionID, SmellySwampManExpansionID, InnsCathedralsExpansionID)
		b.Config.TileLookahead = 1 + int(seed%3)
		require.NoError(t, b.StartGame())
		extra := 0
		playOut(t, b, rand.New(rand.NewSource(seed)), func(b *GameBoard) {
			if b.Turn.Extra && b.Turn.Phase == PhasePlace {
				extra++
			}
		})
		assert.Greater(t, extra, 20)
	}
}

package tileengine

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	// Gives the last player in turn order 500 points when the game ends.
	RegisterExpansion(&Expansion{ID: "test-game-end", Version: 1,
		Tiles: map[string]Tile{"game-end": testExtraTile("game-end")},
		Rules: ExpansionRules{GameEnd: func(gb *GameBoard) []ScoringEvent {
			hookLog(gb, "test-game-end", string(gb.State))
			id := gb.Order[len(gb.Order)-1]
			gb.Players[id].TotalScore += 500
			return []ScoringEvent{&FairyTurnScoringEvent{PlayerID: id, Points: 500}}
		}},
	})
}

// GameEnd runs once, after everything else is scored and before the winners
// are worked out, however the game ends.
func TestGameEndHook(t *testing.T) {
	b := gameWith(t, 5, "test-game-end")
	require.NoError(t, b.StartGame())
	mv := rand.New(rand.NewSource(5))
	var final []ScoringEvent
	for b.State == GameStatePlaying {
		pid, held := b.Turn.PlayerID, heldTile(b)
		opts := b.GetValidPlacementsForPlayer()[held.ID]
		var err error
		if len(opts) == 0 {
			_, final, err = b.DiscardUnplayableTile(pid, held.ID)
			require.NoError(t, err)
			continue
		}
		o := opts[mv.Intn(len(opts))]
		require.NoError(t, b.PlaceTileByID(pid, o.Coord, held.ID, o.Rotations[0]))
		if zones := b.GetValidMeeplePlacementsForPlayer(); len(zones) > 0 {
			require.NoError(t, b.PlaceMeeple(o.Coord, zones[0], pid))
		}
		_, final, err = b.EndTurn()
		require.NoError(t, err)
	}
	require.Greater(t, len(final), 1)
	last := final[len(final)-1]
	assert.Equal(t, 500, last.GetPoints())
	assert.Equal(t, []string{b.Order[1]}, b.Winners, "its points count for the win")
	assert.Equal(t, []string{"playing"}, hookLines(t, b, "test-game-end"), "once")
	assert.Nil(t, b.EndGame(), "the game is over")
	assert.Equal(t, []string{"playing"}, hookLines(t, b, "test-game-end"))
}

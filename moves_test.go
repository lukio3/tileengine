package tileengine

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stepState is what the made-up test-steps expansion saves: the stages it
// has reached this turn, and which player it still waits for.
type stepState struct {
	Log  []string `json:"log"`
	Wait []string `json:"wait,omitempty"`
}

func init() {
	// At every stage it asks each player in turn order to say "yes" or
	// "no"; a yes scores a point. It also lets the current player skip
	// their meeple step for 2 points, and notes every piece that comes and
	// goes.
	load := func(gb *GameBoard) (s stepState) {
		_, _ = gb.LoadExpansionState("test-steps", &s)
		return s
	}
	RegisterExpansion(&Expansion{ID: "test-steps", Version: 1,
		Tiles: map[string]Tile{"steps": testExtraTile("steps")},
		Rules: ExpansionRules{
			Step: func(gb *GameBoard, stage Stage) (bool, []ScoringEvent) {
				s := load(gb)
				last := ""
				if len(s.Log) > 0 {
					last = s.Log[len(s.Log)-1]
				}
				if here := fmt.Sprintf("%s %d", stage, len(gb.Tiles)); last != here {
					s.Log, s.Wait = append(s.Log, here), append([]string(nil), gb.Order...)
				}
				_ = gb.SaveExpansionState("test-steps", s)
				return len(s.Wait) > 0, nil
			},
			Moves: func(gb *GameBoard) []Move {
				s := load(gb)
				switch {
				case gb.Turn.Phase == PhaseStep:
					return []Move{{PlayerID: s.Wait[0], Kind: "no"}, {PlayerID: s.Wait[0], Kind: "yes"}}
				case gb.Turn.Phase == PhaseMeeple:
					return []Move{{PlayerID: gb.Turn.PlayerID, Kind: "skip"}}
				}
				return nil
			},
			Do: func(gb *GameBoard, m Move) ([]ScoringEvent, error) {
				if m.Kind == "skip" {
					gb.endMeepleStep()
					return []ScoringEvent{gb.award(m.PlayerID, "skip", 2, false)}, nil
				}
				s := load(gb)
				s.Wait = s.Wait[1:]
				if err := gb.SaveExpansionState("test-steps", s); err != nil {
					return nil, err
				}
				if m.Kind == "yes" {
					return []ScoringEvent{gb.award(m.PlayerID, "yes", 1, false)}, nil
				}
				return nil, nil
			},
			PiecePlaced: func(gb *GameBoard, m *Meeple) { hookLog(gb, "pieces", "down "+m.PlayerID) },
			PieceHome:   func(gb *GameBoard, m *Meeple) { hookLog(gb, "pieces", "home "+m.PlayerID) },
		},
	})
	// Says it waits, but offers nothing.
	RegisterExpansion(&Expansion{ID: "test-stuck", Version: 1,
		Tiles: map[string]Tile{"stuck": testExtraTile("stuck")},
		Rules: ExpansionRules{Step: func(*GameBoard, Stage) (bool, []ScoringEvent) { return true, nil }},
	})
}

// answer has whoever is asked answer until the turn goes on, and returns
// the events.
func answer(t *testing.T, b *GameBoard, kind string) []ScoringEvent {
	t.Helper()
	var events []ScoringEvent
	for b.Turn.Phase == PhaseStep {
		moves := b.ValidMoves()
		at := 0
		for i, m := range moves {
			if m.Kind == kind {
				at = i
			}
		}
		scored, _, err := b.DoMove(moves[at])
		require.NoError(t, err)
		events = append(events, scored...)
	}
	return events
}

// A turn waits at each of its stages, in order, until each player asked has
// answered, and then goes on by itself.
func TestStepsThroughATurn(t *testing.T) {
	b := gameWith(t, 1, "test-extra", "test-steps")
	require.NoError(t, b.StartGame())
	first, second := b.Order[0], b.Order[1]
	stages := func() []string {
		var s stepState
		_, err := b.LoadExpansionState("test-steps", &s)
		require.NoError(t, err)
		return s.Log
	}

	assert.Equal(t, Turn{PlayerID: first, Phase: PhaseStep, Stage: StageStart, StageAt: 1}, b.Turn)
	assert.Empty(t, b.ValidPlacements)
	want := []Move{{PlayerID: first, Expansion: "test-steps", Kind: "no"}, {PlayerID: first, Expansion: "test-steps", Kind: "yes"}}
	assert.Equal(t, want, b.ValidMoves())
	assert.Equal(t, want, b.GameStateResponse().Moves)
	assert.Nil(t, b.Moves, "kept off the board itself")
	_, _, err := b.DoMove(Move{PlayerID: second, Expansion: "test-steps", Kind: "yes"})
	assert.ErrorContains(t, err, "isn't open")
	assert.Error(t, b.PlaceTileByID(first, Coord{0, 0}, heldTile(b).ID, 0), "not before the choice")
	b = reloadBoard(t, b, true)
	assert.Len(t, answer(t, b, "yes"), 2)
	assert.Equal(t, Turn{PlayerID: first, Phase: PhasePlace}, b.Turn)
	assert.NotEmpty(t, b.ValidPlacements)

	rackOf(b, "tile-B")
	require.NoError(t, b.PlaceTileByID(first, Coord{0, 0}, "tile-B", 0))
	assert.Equal(t, StagePlaced, b.Turn.Stage)
	assert.Empty(t, b.ValidMeeplePlacements)
	_, _, err = b.EndTurn()
	assert.ErrorContains(t, err, "before a choice")
	answer(t, b, "no")
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Equal(t, []int{0, 1}, b.ValidMeeplePlacements)

	require.NoError(t, b.PlaceMeeple(Coord{0, 0}, 0, first))
	assert.Equal(t, []string{"down " + first}, hookLines(t, b, "pieces"))
	_, _, err = b.EndTurn()
	require.NoError(t, err)
	assert.Equal(t, StageScoring, b.Turn.Stage)
	assert.Equal(t, first, b.Turn.PlayerID)
	m, _, _, err := b.AutoMove()
	require.NoError(t, err)
	assert.Equal(t, "no", m.Kind, "the first is the safe one")
	_, _, _, err = b.AutoMove()
	require.NoError(t, err)
	assert.Equal(t, StageScored, b.Turn.Stage)
	answer(t, b, "no")
	assert.Equal(t, second, b.Turn.PlayerID)
	assert.Equal(t, []string{"start 0", "placed 1", "scoring 1", "scored 1", "start 1"}, stages())

	// The next turn, whose player skips the meeple step.
	assert.Equal(t, PhasePlace, b.Turn.Phase)
	_, _, _, err = b.AutoMove()
	assert.Error(t, err, "nothing to choose")
	rackOf(b, "tile-B")
	require.NoError(t, b.PlaceTileByID(second, Coord{1, 0}, "tile-B", 0))
	answer(t, b, "no")
	scored, _, err := b.DoMove(b.ValidMoves()[0])
	require.NoError(t, err)
	require.Len(t, scored, 1)
	assert.Equal(t, PhaseScore, b.Turn.Phase)
	assert.Empty(t, b.ValidMoves())
	assert.Equal(t, 3, b.Players[second].InGameScore)
}

func TestAStepWithNothingToChooseIsSkipped(t *testing.T) {
	b := gameWith(t, 1, "test-stuck")
	require.NoError(t, b.StartGame())
	assert.Equal(t, Turn{PlayerID: b.Order[0], Phase: PhasePlace}, b.Turn)
	assert.Empty(t, b.ValidMoves())
}

// A game whose expansions have no moves or steps of their own shows no sign
// of them in its saves.
func TestNoStepsNoTrace(t *testing.T) {
	b := gameWith(t, 1, PrincessDragonExpansionID, SmellySwampManExpansionID, InnsCathedralsExpansionID)
	require.NoError(t, b.StartGame())
	for _, v := range []any{b, b.GameStateResponse()} {
		raw, err := json.Marshal(v)
		require.NoError(t, err)
		assert.NotContains(t, string(raw), `"stage`)
		assert.NotContains(t, string(raw), "validMoves")
	}
}

// Whole games with steps at every stage, and with the dragon and the Swamp
// Man taking steps of their own, end, and count a piece home for each one
// that went down and came back.
func TestStepsOverWholeGames(t *testing.T) {
	for seed := int64(0); seed < 6; seed++ {
		b := gameWith(t, seed, PrincessDragonExpansionID, "test-steps", SmellySwampManExpansionID)
		require.NoError(t, b.StartGame())
		playOut(t, b, rand.New(rand.NewSource(seed)), nil)
		down, home := 0, 0
		for _, line := range hookLines(t, b, "pieces") {
			if line[:4] == "down" {
				down++
			} else {
				home++
			}
		}
		out := 0
		for _, m := range b.Meeples {
			if m.Active {
				out++
			}
		}
		assert.Equal(t, down, home+out)
		assert.Positive(t, home)
	}
}

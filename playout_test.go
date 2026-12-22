package tileengine

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

// playOut plays b to the end with random choices from mv, through every
// call a player has: it tries each expansion's moves as they come up. It
// saves and loads the board now and then, checks after every call that no
// piece is lost or gained, and calls check, if given, too. It returns every
// scoring event.
func playOut(t *testing.T, b *GameBoard, mv *rand.Rand, check func(b *GameBoard)) []ScoringEvent {
	t.Helper()
	var log []ScoringEvent
	for steps := 0; b.State == GameStatePlaying; steps++ {
		require.Less(t, steps, 5000, "the game must end")
		if mv.Intn(60) == 0 {
			*b = *reloadBoard(t, b, true)
		}
		log = append(log, playStep(t, b, mv)...)
		checkPieces(t, b)
		if check != nil {
			check(b)
		}
	}
	return log
}

// playStep makes one random move.
func playStep(t *testing.T, b *GameBoard, mv *rand.Rand) []ScoringEvent {
	t.Helper()
	pid := b.Turn.PlayerID
	moves := b.ValidMoves()
	do := func(m Move) []ScoringEvent {
		scored, final, err := b.DoMove(m)
		require.NoError(t, err, "%+v", m)
		return append(scored, final...)
	}
	switch b.Turn.Phase {
	case PhaseStep:
		require.NotEmpty(t, moves)
		return do(moves[mv.Intn(len(moves))])
	case PhaseDragon:
		dirs := b.ValidDragonMoves()
		_, err := b.MoveDragon(pdState(t, b).Journey.Mover, dirs[mv.Intn(len(dirs))])
		require.NoError(t, err)
		return nil
	case PhaseSwampMan:
		spots := b.ValidSwampManSpots()
		require.NoError(t, b.PlaceSwampMan(pid, spots[mv.Intn(len(spots))]))
		return nil
	case PhasePlace:
		if len(moves) > 0 && (mv.Intn(8) == 0 || len(b.Players[pid].TileRack) == 0) {
			return do(moves[mv.Intn(len(moves))])
		}
		rack := b.Players[pid].TileRack
		require.NotEmpty(t, rack)
		valid := b.GetValidPlacementsForPlayer()
		at := slices.IndexFunc(rack, func(tile Tile) bool { return len(valid[tile.ID]) > 0 })
		if at < 0 {
			scored, final, err := b.DiscardUnplayableTile(pid, rack[0].ID)
			require.NoError(t, err)
			return append(scored, final...)
		}
		o := valid[rack[at].ID][mv.Intn(len(valid[rack[at].ID]))]
		require.NoError(t, b.PlaceTileByID(pid, o.Coord, rack[at].ID, o.Rotations[mv.Intn(len(o.Rotations))]))
		return nil
	}

	// The meeple step, or what may follow placing a meeple.
	if len(moves) > 0 && mv.Intn(3) == 0 {
		return do(moves[mv.Intn(len(moves))])
	}
	if b.Turn.Phase == PhaseMeeple {
		pieces := b.ValidPiecePlacements()
		var kinds []string
		for kind := range pieces {
			kinds = append(kinds, kind)
		}
		slices.Sort(kinds)
		knights, fairy, swamp, spots := b.ValidPrincessRemovals(), b.ValidFairyMoves(), b.ValidSwampManMoves(), b.GetValidMeepleSpotsForPlayer()
		switch n := mv.Intn(12); {
		case n == 0 && len(knights) > 0:
			require.NoError(t, b.PrincessRemoveKnight(pid, knights[mv.Intn(len(knights))]))
			return nil
		case n == 1 && len(fairy) > 0:
			require.NoError(t, b.MoveFairy(pid, fairy[mv.Intn(len(fairy))]))
			return nil
		case n == 2 && len(swamp) > 0:
			require.NoError(t, b.MoveSwampMan(pid, swamp[mv.Intn(len(swamp))]))
			return nil
		case n < 6 && len(kinds) > 0:
			kind := kinds[mv.Intn(len(kinds))]
			s := pieces[kind][mv.Intn(len(pieces[kind]))]
			require.NoError(t, b.PlacePiece(pid, kind, s.Coord, s.ZoneIndex))
			return nil
		case n < 10 && len(spots) > 0:
			s := spots[mv.Intn(len(spots))]
			require.NoError(t, b.PlaceMeeple(s.Coord, s.ZoneIndex, pid))
			return nil
		}
	}
	scored, final, err := b.EndTurn()
	require.NoError(t, err)
	return append(scored, final...)
}

package tileengine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// princessBoard has a city facing west at (0,0) with second's knight in it
// (meeple 0) and first's farmer beside it (meeple 1).
func princessBoard(t *testing.T) (b *GameBoard, first, second string) {
	t.Helper()
	b = pdGame(t, 1, 1, PrincessDragonExpansionID)
	first, second = b.Turn.PlayerID, otherPlayer(b)
	pdPutTile(b, Coord{0, 0}, "pd-dragon-1", 0) // city on the west side
	addMeeple(b, second, Coord{0, 0})
	addMeeple(b, first, Coord{0, 0})
	b.Meeples[1].ZoneIndex = 1 // the field
	return b, first, second
}

func TestPrincessRemovesAKnight(t *testing.T) {
	b, first, second := princessBoard(t)
	assert.Nil(t, b.ValidPrincessRemovals(), "not before the tile is placed")

	rackOf(b, "pd-princess-3") // city on three sides, the east one meeting (0,0)
	require.NoError(t, b.PlaceTileByID(first, Coord{-1, 0}, "pd-princess-3", 0))
	assert.Equal(t, []int{0}, b.ValidPrincessRemovals(), "only the knight, not the farmer")
	assert.ErrorContains(t, b.PrincessRemoveKnight(second, 0), "not your turn")
	assert.ErrorContains(t, b.PrincessRemoveKnight(first, 1), "isn't a knight")

	require.NoError(t, b.PrincessRemoveKnight(first, 0))
	assert.False(t, b.Meeples[0].Active)
	assert.Equal(t, 7, b.Players[second].Meeples)
	assert.Equal(t, PhaseScore, b.Turn.Phase)
	assert.Error(t, b.PlaceMeeple(Coord{-1, 0}, 0, first), "no meeple after the princess")
	assert.Error(t, b.MoveFairy(first, 1), "and no fairy move")
	checkMeeples(t, b)
	_, _, err := b.EndTurn()
	require.NoError(t, err)
}

// The princess stands in her tile's first zone only: on the tile with two
// cities, joining the other city sends no one home.
func TestPrincessIsInOneCityOnly(t *testing.T) {
	b, first, _ := princessBoard(t)
	rackOf(b, "pd-princess-2")
	// Turned 0, the east side is the second city (east and south).
	require.NoError(t, b.PlaceTileByID(first, Coord{-1, 0}, "pd-princess-2", 0))
	assert.Nil(t, b.ValidPrincessRemovals())
	assert.ErrorContains(t, b.PrincessRemoveKnight(first, 0), "isn't a knight")

	b, first, _ = princessBoard(t)
	rackOf(b, "pd-princess-2")
	// Turned 90, the princess's city faces east.
	require.NoError(t, b.PlaceTileByID(first, Coord{-1, 0}, "pd-princess-2", 90))
	assert.Equal(t, []int{0}, b.ValidPrincessRemovals())
}

// A knight the fairy stood beside goes home and leaves the fairy beside no
// one.
func TestPrincessAndTheFairy(t *testing.T) {
	b, first, _ := princessBoard(t)
	s := pdState(t, b)
	at, i := Coord{0, 0}, 0
	s.Fairy, s.FairyMeeple = &at, &i
	require.NoError(t, b.savePrincessDragon(s))
	rackOf(b, "pd-princess-3")
	require.NoError(t, b.PlaceTileByID(first, Coord{-1, 0}, "pd-princess-3", 0))
	require.NoError(t, b.PrincessRemoveKnight(first, 0))
	s = pdState(t, b)
	assert.Nil(t, s.FairyMeeple)
	assert.Equal(t, Coord{0, 0}, *s.Fairy)
}

// The princess only acts on her own turn's tile.
func TestPrincessOnlyWithAPrincessTile(t *testing.T) {
	b, first, _ := princessBoard(t)
	rackOf(b, "pd-portal-3") // city on three sides, not a princess tile
	require.NoError(t, b.PlaceTileByID(first, Coord{-1, 0}, "pd-portal-3", 0))
	assert.Nil(t, b.ValidPrincessRemovals())
	assert.ErrorContains(t, b.PrincessRemoveKnight(first, 0), "only on the turn her tile is placed")
}

// After a portal tile, a meeple may go on any tile in play.
func TestMagicPortal(t *testing.T) {
	b := pdGame(t, 1, 1, PrincessDragonExpansionID)
	pid := b.Turn.PlayerID
	pdPutTile(b, Coord{0, 0}, "pd-dragon-9", 0) // straight road, north to south
	pdPutTile(b, Coord{0, 1}, "pd-dragon-9", 0)
	rackOf(b, "pd-portal-6") // three roads that end; turned 180, one faces south
	require.NoError(t, b.PlaceTileByID(pid, Coord{0, 2}, "pd-portal-6", 180))

	spots := b.GetValidMeepleSpotsForPlayer()
	assert.Equal(t, spots, b.ValidMeepleSpots)
	var far []MeepleSpot
	for _, sp := range spots {
		if sp.Coord == (Coord{0, 0}) {
			far = append(far, sp)
		}
	}
	// The road (one feature across all three tiles) and both fields of
	// (0,0). Each feature is offered on every tile it covers.
	assert.Len(t, far, 3)
	require.NoError(t, b.PlaceMeeple(Coord{0, 0}, 0, pid))
	assert.Equal(t, Coord{0, 0}, b.Meeples[0].Coord)
	_, _, err := b.EndTurn()
	require.NoError(t, err)

	// Without a portal, only the tile just placed.
	other := b.Turn.PlayerID
	rackOf(b, "pd-dragon-9")
	require.NoError(t, b.PlaceTileByID(other, Coord{0, -1}, "pd-dragon-9", 0))
	assert.Nil(t, b.ValidMeepleSpots)
	for _, sp := range b.GetValidMeepleSpotsForPlayer() {
		assert.Equal(t, Coord{0, -1}, sp.Coord)
	}
	assert.Error(t, b.PlaceMeeple(Coord{0, 1}, 1, other))
}

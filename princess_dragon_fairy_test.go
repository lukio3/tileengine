package tileengine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// putTile puts a catalog tile on the board by hand, turned by rot.
func pdPutTile(b *GameBoard, c Coord, id string, rot int) {
	placed := PlacedTile{Coord: c, Tile: b.TileCatalog[id].Rotated(rot)}
	b.Tiles = append(b.Tiles, placed)
	b.tileMap[c] = placed
}

// toMeepleStep places an all-field tile (a volcano, so the dragon flies
// there) for the current player at c, so the turn reaches its meeple step.
func toMeepleStep(t *testing.T, b *GameBoard, c Coord) {
	t.Helper()
	rackOf(b, "pd-volcano-4")
	require.NoError(t, b.PlaceTileByID(b.Turn.PlayerID, c, "pd-volcano-4", 0))
	require.Equal(t, PhaseMeeple, b.Turn.Phase)
}

func TestMoveFairy(t *testing.T) {
	b := pdBoard(t, Coord{0, 0}, grid(-1, 1, -1, 1)...)
	first, second := b.Turn.PlayerID, otherPlayer(b)
	addMeeple(b, second, Coord{1, 1})
	addMeeple(b, first, Coord{-1, 1})
	addMeeple(b, first, Coord{1, -1})
	b.Meeples[2].Active = false // gone home
	b.Players[first].Meeples++

	assert.Nil(t, b.ValidFairyMoves(), "not in the place step")
	assert.ErrorContains(t, b.MoveFairy(first, 1), "meeple step")

	toMeepleStep(t, b, Coord{2, 0})

	assert.Equal(t, []int{1}, b.ValidFairyMoves())
	assert.ErrorContains(t, b.MoveFairy(second, 1), "not your turn")
	assert.ErrorContains(t, b.MoveFairy(first, 0), "your own meeples")
	assert.ErrorContains(t, b.MoveFairy(first, 2), "no meeple 2")
	assert.ErrorContains(t, b.MoveFairy(first, 9), "no meeple 9")

	require.NoError(t, b.MoveFairy(first, 1))
	assert.Equal(t, PhaseScore, b.Turn.Phase)
	assert.Nil(t, b.LastPlacedTile)
	assert.ErrorContains(t, b.PlaceMeeple(Coord{-1, 0}, 0, first), "not in meeple phase", "the fairy took the meeple step")
	s := pdState(t, b)
	assert.Equal(t, Coord{-1, 1}, *s.Fairy)
	assert.Equal(t, 1, *s.FairyMeeple)

	// A game without the expansion has no fairy.
	plain := startedBoard(t, 3)
	assert.Nil(t, plain.ValidFairyMoves())
	assert.Error(t, plain.MoveFairy(plain.Turn.PlayerID, 0))
}

// The fairy can also be moved on a volcano turn, when no meeple may go
// on the tile.
func TestMoveFairyOnAVolcanoTurn(t *testing.T) {
	b := pdBoard(t, Coord{0, 0}, grid(-1, 1, -1, 1)...)
	pid := b.Turn.PlayerID
	addMeeple(b, pid, Coord{-1, -1})
	rackOf(b, "pd-volcano-1")
	require.NoError(t, b.PlaceTileByID(pid, Coord{2, 0}, "pd-volcano-1", 180))
	assert.Empty(t, b.ValidMeeplePlacements)
	assert.Equal(t, []int{0}, b.ValidFairyMoves())
	require.NoError(t, b.MoveFairy(pid, 0))
}

func TestDragonAvoidsTheFairy(t *testing.T) {
	b := pdBoard(t, Coord{0, 0}, grid(-1, 1, -1, 1)...)
	first := b.Turn.PlayerID
	addMeeple(b, first, Coord{1, 0})
	s := pdState(t, b)
	at, i := Coord{1, 0}, 0
	s.Fairy, s.FairyMeeple = &at, &i
	require.NoError(t, b.savePrincessDragon(s))

	placeDragonTile(t, b, Coord{2, 0})
	assert.Equal(t, []Direction{North, South, West}, b.ValidDragonMoves())
	_, err := b.MoveDragon(first, East)
	assert.ErrorContains(t, err, "fairy's tile")
	assert.True(t, b.Meeples[0].Active)
}

// A player whose turn begins with the fairy beside their meeple scores a
// point, listed last in the EndTurn that passed play to them.
func TestFairyTurnPoint(t *testing.T) {
	b := pdBoard(t, Coord{0, 0}, grid(-1, 1, -1, 1)...)
	first, second := b.Turn.PlayerID, otherPlayer(b)
	addMeeple(b, second, Coord{1, 1})
	s := pdState(t, b)
	at, i := Coord{1, 1}, 0
	s.Fairy, s.FairyMeeple = &at, &i
	require.NoError(t, b.savePrincessDragon(s))

	toMeepleStep(t, b, Coord{2, 0})
	scored, _, err := b.EndTurn()
	require.NoError(t, err)
	require.NotEmpty(t, scored)
	last, ok := scored[len(scored)-1].(*FairyTurnScoringEvent)
	require.True(t, ok)
	assert.Equal(t, second, last.PlayerID)
	assert.Equal(t, 1, last.Points)
	assert.Equal(t, "fairy_turn", last.GetFeatureType())
	assert.Equal(t, 1, b.Players[second].InGameScore)
	assert.Equal(t, 0, b.Players[first].InGameScore)

	// The next turn, play passes to the first player, who has no meeple
	// by the fairy: no point.
	toMeepleStep(t, b, Coord{-2, 0})
	scored, _, err = b.EndTurn()
	require.NoError(t, err)
	for _, e := range scored {
		_, fairy := e.(*FairyTurnScoringEvent)
		assert.False(t, fairy)
	}
}

// When the fairy's meeple's feature is finished, its owner scores 3 more
// points; the meeple goes home and the fairy stays, beside no one.
func TestFairyFeaturePoints(t *testing.T) {
	b := pdGame(t, 1, 1, PrincessDragonExpansionID)
	first := b.Turn.PlayerID
	pdPutTile(b, Coord{0, 0}, "pd-volcano-5", 0) // a road from the west that ends
	addMeeple(b, first, Coord{0, 0})             // on the road, zone 0
	s := pdState(t, b)
	at, i := Coord{0, 0}, 0
	s.Fairy, s.FairyMeeple = &at, &i
	require.NoError(t, b.savePrincessDragon(s))

	// Finish the road with another road end facing it.
	rackOf(b, "pd-volcano-5")
	require.NoError(t, b.PlaceTileByID(first, Coord{-1, 0}, "pd-volcano-5", 180))
	scored, _, err := b.EndTurn()
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(scored), 2)
	road, ok := scored[0].(*CompletedRoadScoringEvent)
	require.True(t, ok)
	assert.Equal(t, 2, road.Points)
	bonus, ok := scored[1].(*FairyFeatureScoringEvent)
	require.True(t, ok, "the fairy's points follow the feature's own")
	assert.Equal(t, first, bonus.PlayerID)
	assert.Equal(t, 3, bonus.Points)
	assert.Equal(t, "fairy_feature", bonus.GetFeatureType())
	assert.Equal(t, 5, b.Players[first].InGameScore)

	s = pdState(t, b)
	assert.Equal(t, Coord{0, 0}, *s.Fairy, "the fairy stays")
	assert.Nil(t, s.FairyMeeple, "beside no one")
	assert.False(t, b.Meeples[0].Active)
}

// At the end of the game the fairy's meeple's feature still earns 3
// points, even when the feature scores nothing.
func TestFairyPointsAtGameEnd(t *testing.T) {
	b := pdBoard(t, Coord{0, 0}, grid(-1, 1, -1, 1)...)
	second := otherPlayer(b)
	addMeeple(b, second, Coord{1, 1}) // in the one big field, next to no city
	s := pdState(t, b)
	at, i := Coord{1, 1}, 0
	s.Fairy, s.FairyMeeple = &at, &i
	require.NoError(t, b.savePrincessDragon(s))

	final := b.EndGame()
	var field, fairy ScoringEvent
	for _, e := range final {
		switch e.(type) {
		case *FieldScoringEvent:
			field = e
		case *FairyFeatureScoringEvent:
			fairy = e
		}
	}
	require.NotNil(t, fairy)
	assert.Equal(t, 3, fairy.GetPoints())
	assert.Equal(t, second, fairy.GetPlayerID())
	if field != nil {
		assert.Equal(t, 0, field.GetPoints())
	}
	assert.Equal(t, 3, b.Players[second].TotalScore)
	assert.Equal(t, 0, b.Players[second].InGameScore)
}

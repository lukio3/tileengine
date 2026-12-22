package tileengine

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	// A piece for cities only, that may join others there but not one of
	// its own kind, and counts for nothing until its owner has 10 points.
	RegisterExpansion(&Expansion{ID: "test-guest", Version: 1,
		Tiles: map[string]Tile{"guest": testExtraTile("guest")},
		Marks: map[string][]TileMark{"guest": {{Symbol: "test-mark", X: 20, Y: 30}}},
		Pieces: []PieceKind{{ID: "guest", PerPlayer: 1, Joins: true, Features: []Feature{FeatureCity},
			Strength: func(gb *GameBoard, m *Meeple) int {
				if gb.Players[m.PlayerID].InGameScore >= 10 {
					return 1
				}
				return 0
			},
			Check: func(gb *GameBoard, playerID string, group *FeatureGroup) error {
				for _, m := range group.Meeples {
					if m.Type == "guest" {
						return fmt.Errorf("one guest in a city")
					}
				}
				return nil
			},
		}},
		// Ties go to the last of those who tie.
		Rules: ExpansionRules{TieBreak: func(_ *GameBoard, _ *FeatureGroup, tied []string) []string {
			return tied[len(tied)-1:]
		}},
	})
}

func TestAKindWithRulesOfItsOwn(t *testing.T) {
	b := startedWith(t, "test-guest", InnsCathedralsExpansionID)
	putTile(b, Coord{0, 0}, testCityTube, "")
	b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 0)
	play(t, b, 0, 1, testCityTube) // the same city, and two fields
	assert.Equal(t, []int{1, 2}, b.GetValidMeeplePlacementsForPlayer())
	assert.Equal(t, map[string][]MeepleSpot{
		"guest":   {spot(0, 1, 0)},
		BigMeeple: {spot(0, 1, 1), spot(0, 1, 2)},
	}, b.ValidPiecePlacements())
	assert.ErrorContains(t, b.CanPlacePieceAt("p1", "guest", Coord{0, 1}, 1), "can't be placed on a field")
	assert.ErrorContains(t, b.CanPlacePieceAt("p1", OrdinaryMeeple, Coord{0, 1}, 0), "already has a meeple")
	require.NoError(t, b.PlacePiece("p1", "guest", Coord{0, 1}, 0))
	endTurn(t, b)
	play(t, b, 0, -1, testCityTube)
	assert.ErrorContains(t, b.CanPlacePieceAt("p2", "guest", Coord{0, -1}, 0), "one guest")

	// It counts for nothing now, and for one later.
	g := groupAt(t, b, Coord{0, 0}, 0)
	assert.Equal(t, map[string]int{"p1": 0, "p2": 1}, b.meepleStrength(g))
	b.Players["p1"].InGameScore = 10
	assert.Equal(t, map[string]int{"p1": 1, "p2": 1}, b.meepleStrength(g))
}

// A piece of no strength scores its feature only while no one else has more.
func TestAKindWithNoStrength(t *testing.T) {
	b := startedWith(t, "test-guest")
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, 1}, testCityCap.Rotated(180), "")
	m := b.putPiece("p1", "guest", Coord{0, 0}, 0)
	require.Len(t, b.ScoreCompletedFeatures(), 1)
	assert.Equal(t, 4, b.Players["p1"].InGameScore)
	assert.False(t, m.Active)
	assert.Equal(t, 1, b.Players["p1"].Supply["guest"])

	putTile(b, Coord{3, 0}, testCityCap, "")
	putTile(b, Coord{3, 1}, testCityCap.Rotated(180), "")
	b.putPiece("p1", "guest", Coord{3, 0}, 0)
	b.putPiece("p2", OrdinaryMeeple, Coord{3, 1}, 0)
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, "p2", events[0].GetPlayerID())
}

func TestTieBreak(t *testing.T) {
	for _, final := range []bool{false, true} {
		b := startedWith(t, "test-guest")
		putTile(b, Coord{0, 0}, testCityCap, "")
		if !final {
			putTile(b, Coord{0, 1}, testCityCap.Rotated(180), "")
		}
		b.putPiece("p1", OrdinaryMeeple, Coord{0, 0}, 0)
		b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 0)
		events := b.ScoreCompletedFeatures()
		if final {
			require.Empty(t, events)
			events = b.ScoreIncompleteFeatures()
		}
		require.Len(t, events, 1)
		assert.Equal(t, "p2", events[0].GetPlayerID())
	}
}

func TestTileMarks(t *testing.T) {
	assert.Equal(t, []TileMark{{Symbol: "test-mark", X: 20, Y: 30}}, TileMarks("guest"))
	assert.Nil(t, TileMarks("tile-A"))
	err := ValidateExpansion(&Expansion{ID: "e", Version: 1, Tiles: map[string]Tile{"x": testExtraTile("x")}, Marks: map[string][]TileMark{"y": {{}}}})
	assert.ErrorContains(t, err, "tile 'y'")
}

// Over whole games ValidPiecePlacements lists exactly what PlacePiece
// accepts, for a kind with rules of its own beside an ordinary one.
func TestPieceRulesOverWholeGames(t *testing.T) {
	for seed := int64(0); seed < 6; seed++ {
		b := gameWith(t, seed, PrincessDragonExpansionID, InnsCathedralsExpansionID, "test-guest")
		require.NoError(t, b.StartGame())
		playOut(t, b, rand.New(rand.NewSource(seed)), func(b *GameBoard) {
			valid := b.ValidPiecePlacements()
			for _, k := range b.pieceKinds() {
				require.Equal(t, acceptedFor(b, k.ID), valid[k.ID], k.ID)
			}
			var ordinary []MeepleSpot
			if spots := b.GetValidMeepleSpotsForPlayer(); len(spots) > 0 {
				ordinary = spots
			}
			require.Equal(t, acceptedFor(b, OrdinaryMeeple), ordinary)
		})
	}
}

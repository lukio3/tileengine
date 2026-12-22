package tileengine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	// A cloister tile may turn into a crossroads where it doesn't fit, but not
	// in column 5; and cities in column 3 are never scored.
	RegisterExpansion(&Expansion{ID: "test-adapt", Version: 1,
		Tiles: map[string]Tile{"adapt": testExtraTile("adapt")},
		Rules: ExpansionRules{
			Adapt: func(gb *GameBoard, _ Coord, tile Tile) (Tile, bool) {
				cross := gb.TileCatalog["tile-X"]
				cross.ID = tile.ID
				return cross, tile.ID == testCloister.ID
			},
			CanPlace: func(_ *GameBoard, c Coord, tile Tile) error {
				if c.X == 5 && len(tile.Zones) > 2 {
					return assert.AnError
				}
				return nil
			},
			Spares: func(_ *GameBoard, g *FeatureGroup) bool { return g.Type == FeatureCity && g.Zones[0].Coord.X == 3 },
		},
	})
}

func TestAdaptedTiles(t *testing.T) {
	b := startedWith(t, "test-adapt")
	putTile(b, Coord{0, 0}, testRoadStraight, "")
	b.Players["p1"].TileRack = []Tile{testCloister}
	b.Turn.Phase = PhaseDraw
	b.AdvanceTurn()
	assert.Len(t, b.ValidPlacements[testCloister.ID], 4, "above and below as it is, left and right adapted")
	require.NoError(t, b.CanPlaceTileAt(Coord{1, 0}, testCloister))
	assert.ErrorContains(t, b.CanPlaceTileAt(Coord{0, 0}, testCloister), "already placed")
	require.NoError(t, b.PlaceTileByID("p1", Coord{1, 0}, testCloister.ID, 90))
	placed, _ := b.TileAt(Coord{1, 0})
	assert.Equal(t, testCloister.ID, placed.Tile.ID)
	assert.Len(t, placed.Tile.Zones, 8, "the board has it as it was adapted")
	assert.Len(t, b.Tiles[1].Tile.Zones, 8)
	assert.Contains(t, b.ValidMeeplePlacements, 7)

	putTile(b, Coord{4, 0}, testRoadStraight, "")
	assert.Equal(t, assert.AnError, b.CanPlaceTileAtIgnorePhase(Coord{5, 0}, testCloister), "CanPlace is asked about it as adapted")
	putTile(b, Coord{8, 0}, testCityTube.Rotated(90), "")
	assert.ErrorContains(t, b.CanPlaceTileAtIgnorePhase(Coord{9, 0}, testCloister), "mismatch", "that doesn't fit either")
}

func TestSparedFeatures(t *testing.T) {
	b := startedWith(t, "test-adapt", AbbeyMayorExpansionID)
	putTile(b, Coord{3, 0}, testCityCap, "")
	m := b.putPiece("p1", OrdinaryMeeple, Coord{3, 0}, 0)
	play(t, b, 3, 1, testCityCap.Rotated(180))
	assert.NotContains(t, b.ValidMeeplePlacements, 0)
	assert.NotContains(t, b.ValidPiecePlacements()[Mayor], spot(3, 1, 0), "he can't join it there")
	assert.Empty(t, endTurn(t, b))
	assert.True(t, m.Active)
	b.putPiece("p1", OrdinaryMeeple, Coord{3, 1}, 1)
	events := b.EndGame()
	require.Len(t, events, 1, "only the field below it")
	assert.Equal(t, "field", events[0].GetFeatureType())
	assert.Equal(t, 3, events[0].GetPoints(), "the city is finished all the same")
}

package tileengine

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Shields and cathedrals go in cities and inns on roads, and nowhere else.
func TestBonusesGoOnTheRightFeatures(t *testing.T) {
	allowed := map[BonusType]Feature{BonusShield: FeatureCity, BonusCathedral: FeatureCity, BonusInn: FeatureRoad}
	all := []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}
	for bonus, right := range allowed {
		for _, feature := range []Feature{FeatureCity, FeatureRoad, FeatureField, FeatureMonastery} {
			tile := Tile{ID: "x", Zones: []FeatureZone{{Type: feature, Edges: all, X: 50, Y: 50, Bonus: &ZoneBonus{Type: bonus, X: 20, Y: 30}}}}
			err := ValidateTileCatalog(map[string]Tile{"x": tile}, "test")
			if feature == right {
				assert.NoError(t, err, "%s on a %s", bonus, feature)
			} else {
				assert.Error(t, err, "%s on a %s", bonus, feature)
			}
			tile.Zones[0].Bonus.X = 101
			assert.Error(t, ValidateTileCatalog(map[string]Tile{"x": tile}, "test"), "off the tile")
		}
	}
}

// A marker turns with its road, comes back from a save, and by itself
// changes no score: that is for an expansion's rules.
func TestMarkersOnThePlacedTile(t *testing.T) {
	inn := testRoadStraight
	inn.ID = "test-inn"
	inn.Zones = append([]FeatureZone(nil), inn.Zones...)
	inn.Zones[0].Bonus = &ZoneBonus{Type: BonusInn, X: 30, Y: 70}
	cathedral := testCityCap
	cathedral.ID = "test-cathedral"
	cathedral.Zones = append([]FeatureZone(nil), cathedral.Zones...)
	cathedral.Zones[0].Bonus = &ZoneBonus{Type: BonusCathedral, X: 50, Y: 85}

	b := fogBoard(t)
	b.TileCatalog[inn.ID], b.TileCatalog[cathedral.ID] = inn, cathedral
	rackOf(b, inn.ID)
	require.NoError(t, b.PlaceTileByID("p1", Coord{0, 0}, inn.ID, 90))
	putTile(b, Coord{3, 0}, cathedral, "")

	raw, err := json.Marshal(b)
	require.NoError(t, err)
	var loaded GameBoard
	require.NoError(t, json.Unmarshal(raw, &loaded))
	loaded.TileCatalog = b.TileCatalog
	loaded.RebuildTileMap()
	for _, g := range []*GameBoard{b, &loaded} {
		road := g.Tiles[0].Tile.Zones[0]
		assert.Equal(t, []EdgeSegment{NorthMid, SouthMid}, road.Edges)
		assert.Equal(t, &ZoneBonus{Type: BonusInn, X: 30, Y: 70}, road.Bonus, "in the tile's own space, like a shield")
		assert.Equal(t, &ZoneBonus{Type: BonusCathedral, X: 50, Y: 85}, g.Tiles[1].Tile.Zones[0].Bonus)
	}

	loaded.Meeples = append(loaded.Meeples,
		&Meeple{PlayerID: "p1", Coord: Coord{0, 0}, Active: true},
		&Meeple{PlayerID: "p2", Coord: Coord{3, 0}, Active: true})
	loaded.ScoreIncompleteFeatures()
	assert.Equal(t, 1, loaded.Players["p1"].TotalScore, "a road tile")
	assert.Equal(t, 1, loaded.Players["p2"].TotalScore, "a city tile, no shield")
}

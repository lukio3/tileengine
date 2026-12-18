package tileengine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test tiles for fog: small and explicit, so each test reads on its own.
var (
	testFog = Tile{ID: "test-fog", Zones: []FeatureZone{
		{Type: FeatureFog, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}, X: 50, Y: 50},
	}, Count: 2}
	// city on the north side only
	testCityCap = Tile{ID: "test-city-cap", Zones: []FeatureZone{
		{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}, X: 50, Y: 85},
		{Type: FeatureField, Edges: []EdgeSegment{EastFull, SouthFull, WestFull}, X: 50, Y: 30},
	}}
	// city on the north side with a shield
	testCityCapShield = Tile{ID: "test-city-cap-shield", Zones: []FeatureZone{
		{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}, X: 50, Y: 85, Bonus: &ZoneBonus{Type: BonusShield, X: 50, Y: 85}},
		{Type: FeatureField, Edges: []EdgeSegment{EastFull, SouthFull, WestFull}, X: 50, Y: 30},
	}}
	// city running north to south, fields east and west
	testCityTube = Tile{ID: "test-city-tube", Zones: []FeatureZone{
		{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, SouthFull}, X: 50, Y: 50},
		{Type: FeatureField, Edges: []EdgeSegment{EastFull}, X: 90, Y: 50},
		{Type: FeatureField, Edges: []EdgeSegment{WestFull}, X: 10, Y: 50},
	}}
	// road running west to east through the middle of each side
	testRoadStraight = Tile{ID: "test-road-straight", Zones: []FeatureZone{
		{Type: FeatureRoad, Edges: []EdgeSegment{WestMid, EastMid}, X: 50, Y: 50},
		{Type: FeatureField, Edges: []EdgeSegment{NorthFull, WestNorth, EastNorth}, X: 50, Y: 85},
		{Type: FeatureField, Edges: []EdgeSegment{SouthFull, WestSouth, EastSouth}, X: 50, Y: 15},
	}}
	testCloister = Tile{ID: "test-cloister", Zones: []FeatureZone{
		{Type: FeatureMonastery, Center: true, X: 50, Y: 50},
		{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}, X: 20, Y: 20},
	}}
)

func fogTestCatalog() map[string]Tile {
	cat := StarterCatalog()
	for _, tile := range []Tile{testFog, testCityCap, testCityCapShield, testCityTube, testRoadStraight, testCloister} {
		cat[tile.ID] = tile
	}
	return cat
}

func fogBoard(t *testing.T) *GameBoard {
	t.Helper()
	b := newBoardWithTestCatalog(t, fogTestCatalog())
	b.State = GameStatePlaying
	b.Order = []string{"p1", "p2"}
	b.Turn = Turn{PlayerID: "p1", Phase: PhasePlace}
	return b
}

func groupAt(t *testing.T, b *GameBoard, c Coord, zone int) *FeatureGroup {
	t.Helper()
	placed, ok := b.TileAt(c)
	require.True(t, ok)
	g, _ := b.exploreFeature(c, placed.Tile.Zones[zone], zone)
	return g
}

func TestFogTileValidation(t *testing.T) {
	assert.NoError(t, ValidateTileCatalog(map[string]Tile{"fog": testFog}, "ok"))
	fog := func(edges ...EdgeSegment) FeatureZone {
		return FeatureZone{Type: FeatureFog, Edges: edges, X: 50, Y: 50}
	}
	bad := map[string]Tile{
		"three sides":   {ID: "x", Zones: []FeatureZone{fog(NorthFull, EastFull, SouthFull), {Type: FeatureCity, Edges: []EdgeSegment{WestFull}, X: 10, Y: 50}}},
		"half fog":      {ID: "x", Zones: []FeatureZone{fog(NorthFull, EastFull, SouthFull, WestMid), {Type: FeatureField, Edges: []EdgeSegment{WestNorth, WestSouth}, X: 10, Y: 50}}},
		"only sides":    {ID: "x", Zones: []FeatureZone{fog(NorthFull, EastFull, SouthFull)}},
		"part segments": {ID: "x", Zones: []FeatureZone{fog(NorthMid, EastFull, SouthFull, WestFull)}},
	}
	for name, tile := range bad {
		assert.Error(t, ValidateTileCatalog(map[string]Tile{name: tile}, "bad"), name)
	}
}

// A fog tile fits beside every tile in every rotation, and every tile in
// every rotation fits beside fog.
func TestFogFitsAnything(t *testing.T) {
	for id, base := range StarterCatalog() {
		for _, rot := range []int{0, 90, 180, 270} {
			b := fogBoard(t)
			putTile(b, Coord{0, 0}, base.Rotated(rot), "")
			for _, c := range (Coord{0, 0}).Neighbors() {
				assert.NoError(t, b.canPlace(c, testFog), "fog beside %s at %d", id, rot)
			}

			b = fogBoard(t)
			putTile(b, Coord{0, 0}, testFog, "")
			for _, c := range (Coord{0, 0}).Neighbors() {
				assert.NoError(t, b.canPlace(c, base.Rotated(rot)), "%s at %d beside fog", id, rot)
			}
		}
	}
	b := fogBoard(t)
	putTile(b, Coord{0, 0}, testFog, "")
	assert.NoError(t, b.canPlace(Coord{1, 0}, testFog), "fog beside fog")
}

func TestFogListsOneRotation(t *testing.T) {
	b := fogBoard(t)
	putTile(b, Coord{0, 0}, testCityTube, "")
	putTile(b, Coord{0, 1}, testCityCap.Rotated(180), "")
	got := b.GetValidPlacementsForTile(testFog)
	assert.Len(t, got, len(b.GetEmptyAdjacentPositions()))
	for _, p := range got {
		assert.Equal(t, []int{0}, p.Rotations)
	}
}

// The rulebook's example: a 4-tile city finished with a fog tile scores 6.
func TestFogClosesCity(t *testing.T) {
	b := fogBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, 1}, testCityTube, "")
	putTile(b, Coord{0, 2}, testCityTube, "")
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	assert.False(t, b.IsCityComplete(groupAt(t, b, Coord{0, 0}, 0)))

	putTile(b, Coord{0, 3}, testFog, "")
	g := groupAt(t, b, Coord{0, 0}, 0)
	assert.True(t, b.IsCityComplete(g))
	assert.Len(t, g.Zones, 3, "fog never joins the city")

	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, 6, events[0].GetPoints())
	assert.Equal(t, 6, b.Players["p1"].InGameScore)
}

func TestFogClosesCityWithShield(t *testing.T) {
	b := fogBoard(t)
	putTile(b, Coord{0, 0}, testCityCapShield, "")
	putTile(b, Coord{0, 1}, testFog, "")
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p2", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, 4, events[0].GetPoints(), "one city tile and one shield")
}

// A road leaves through the middle of a side; fog's full side still closes it.
func TestFogClosesRoadThroughMiddleSegment(t *testing.T) {
	b := fogBoard(t)
	putTile(b, Coord{0, 0}, testRoadStraight, "")
	putTile(b, Coord{1, 0}, testRoadStraight, "")
	putTile(b, Coord{-1, 0}, testFog, "")
	assert.False(t, b.IsRoadComplete(groupAt(t, b, Coord{0, 0}, 0)))
	putTile(b, Coord{2, 0}, testFog, "")
	assert.True(t, b.IsRoadComplete(groupAt(t, b, Coord{0, 0}, 0)))

	b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p1", Coord: Coord{1, 0}, ZoneIndex: 0, Active: true})
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, 2, events[0].GetPoints())
}

func TestFogNeverJoinsFields(t *testing.T) {
	b := fogBoard(t)
	putTile(b, Coord{0, 0}, testRoadStraight, "")
	putTile(b, Coord{0, 1}, testFog, "")
	putTile(b, Coord{0, 2}, testRoadStraight, "")
	north := groupAt(t, b, Coord{0, 0}, 1)
	for _, z := range north.Zones {
		assert.Equal(t, Coord{0, 0}, z.Coord, "the field stops at the fog")
	}
}

func TestNoMeepleOnFog(t *testing.T) {
	b := fogBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, 1}, testFog, "")
	b.Turn.Phase = PhaseMeeple
	last := Coord{0, 1}
	b.LastPlacedTile = &last
	assert.Empty(t, b.GetValidMeeplePlacementsForPlayer())
	assert.Error(t, b.CanPlaceMeepleAt("p1", last, 0))
}

func TestFogFillsMonasteryRing(t *testing.T) {
	b := fogBoard(t)
	putTile(b, Coord{0, 0}, testCloister, "")
	for _, c := range grid(-1, 1, -1, 1) {
		if c == (Coord{0, 0}) {
			continue
		}
		putTile(b, c, testFog, "")
	}
	assert.True(t, b.IsMonasteryComplete(groupAt(t, b, Coord{0, 0}, 0)))
}

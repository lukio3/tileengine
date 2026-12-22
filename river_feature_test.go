package tileengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testRiverStraight is a river running west to east with a field on each bank.
var testRiverStraight = Tile{
	ID: "test-river",
	Zones: []FeatureZone{
		{Type: FeatureRiver, Edges: []EdgeSegment{WestMid, EastMid}, X: 50, Y: 50},
		{Type: FeatureField, Edges: []EdgeSegment{NorthFull, WestNorth, EastNorth}, X: 50, Y: 85},
		{Type: FeatureField, Edges: []EdgeSegment{SouthFull, WestSouth, EastSouth}, X: 50, Y: 15},
	},
	Count: 2,
}

const riverFeatureCatalogID = "test-river-feature"

func init() {
	cat := StarterCatalog()
	cat[testRiverStraight.ID] = testRiverStraight
	RegisterTileCatalog(&TileCatalogInfo{ID: riverFeatureCatalogID, Tiles: cat})
}

// putTile puts a tile on the board directly, for building a position.
func putTile(b *GameBoard, c Coord, tile Tile, by string) {
	placed := PlacedTile{Coord: c, Tile: tile, PlacedBy: by}
	b.Tiles = append(b.Tiles, placed)
	b.tileMap[c] = placed
}

func TestValidateRiverZones(t *testing.T) {
	field := func(edges ...EdgeSegment) FeatureZone {
		return FeatureZone{Type: FeatureField, Edges: edges, X: 10, Y: 10}
	}
	ok := map[string]Tile{
		"straight": testRiverStraight,
		"spring": {ID: "spring", Zones: []FeatureZone{
			{Type: FeatureRiver, Edges: []EdgeSegment{EastMid}, X: 70, Y: 50},
			field(NorthFull, WestFull, SouthFull, EastNorth, EastSouth),
		}},
		"bend": {ID: "bend", Zones: []FeatureZone{
			{Type: FeatureRiver, Edges: []EdgeSegment{WestMid, SouthMid}, X: 35, Y: 35},
			field(WestSouth, SouthWest),
			field(NorthFull, EastFull, WestNorth, SouthEast),
		}},
	}
	for name, tile := range ok {
		assert.NoError(t, ValidateTileCatalog(map[string]Tile{name: tile}, "ok"), name)
	}

	bad := map[string]struct {
		tile Tile
		want string
	}{
		"corner segment": {Tile{ID: "x", Zones: []FeatureZone{
			{Type: FeatureRiver, Edges: []EdgeSegment{WestNorth, EastMid}, X: 50, Y: 50},
			field(NorthFull, WestMid, WestSouth, EastNorth, EastSouth, SouthFull),
		}}, "middle segment, not WestNorth"},
		"full side": {Tile{ID: "x", Zones: []FeatureZone{
			{Type: FeatureRiver, Edges: []EdgeSegment{WestFull}, X: 50, Y: 50},
			field(NorthFull, EastFull, SouthFull),
		}}, "middle segment, not WestFull"},
		"four sides": {Tile{ID: "x", Zones: []FeatureZone{
			{Type: FeatureRiver, Edges: []EdgeSegment{NorthMid, EastMid, SouthMid, WestMid}, X: 50, Y: 50},
			field(NorthWest, NorthEast, EastNorth, EastSouth, SouthEast, SouthWest, WestSouth, WestNorth),
		}}, "1 to 3 sides, not 4"},
		"no sides": {Tile{ID: "x", Zones: []FeatureZone{
			{Type: FeatureRiver, X: 50, Y: 50},
			field(NorthFull, EastFull, SouthFull, WestFull),
		}}, "1 to 3 sides, not 0"},
		"centre": {Tile{ID: "x", Zones: []FeatureZone{
			{Type: FeatureRiver, Edges: []EdgeSegment{EastMid}, Center: true, X: 50, Y: 50},
			field(NorthFull, WestFull, SouthFull, EastNorth, EastSouth),
		}}, "centre zone"},
	}
	for name, c := range bad {
		err := ValidateTileCatalog(map[string]Tile{"x": c.tile}, "bad")
		if assert.Error(t, err, name) {
			assert.Contains(t, err.Error(), c.want, name)
		}
	}
}

// riverGame starts a two-player game on the river feature test catalog and
// gives the first player the river tile.
func riverGame(t *testing.T) *GameBoard {
	t.Helper()
	cfg := DefaultGameConfig()
	cfg.TileCatalogID = riverFeatureCatalogID
	b, err := NewGame("p1", cfg)
	require.NoError(t, err)
	require.NoError(t, b.AddPlayer("p1", "Alice"))
	require.NoError(t, b.AddPlayer("p2", "Bob"))
	b.SetRNG(rand.New(rand.NewSource(1)))
	require.NoError(t, b.StartGame())
	rackOf(b, testRiverStraight.ID)
	return b
}

func TestNoMeepleOnARiver(t *testing.T) {
	b := riverGame(t)
	pid := b.Turn.PlayerID
	require.NoError(t, b.PlaceTileByID(pid, Coord{0, 0}, testRiverStraight.ID, 90))

	// Both fields may be claimed; the river (zone 0) may not.
	assert.Equal(t, []int{1, 2}, b.GetValidMeeplePlacementsForPlayer())
	assert.ErrorContains(t, b.CanPlaceMeepleAt(pid, Coord{0, 0}, 0), "river")
	assert.ErrorContains(t, b.PlaceMeeple(Coord{0, 0}, 0, pid), "river")
	assert.Empty(t, b.Meeples)
	assert.Equal(t, 7, b.Players[pid].Meeples)

	// A field on the same tile is still fine.
	require.NoError(t, b.PlaceMeeple(Coord{0, 0}, 1, pid))
}

func TestRiverSplitsFieldsAndScoresNothing(t *testing.T) {
	b := riverGame(t)
	cityUp := b.TileCatalog["tile-E"]                // city to the north, field to the south
	cityDown := b.TileCatalog["tile-E"].Rotated(180) // city to the south
	putTile(b, Coord{0, 0}, testRiverStraight, "p1")
	putTile(b, Coord{1, 0}, testRiverStraight, "p2")
	putTile(b, Coord{0, 1}, cityUp, "p1")
	putTile(b, Coord{0, 2}, cityDown, "p2")
	for c, tile := range map[Coord]Tile{{0, 0}: testRiverStraight, {1, 0}: testRiverStraight, {0, 1}: cityUp, {0, 2}: cityDown} {
		for _, d := range sides {
			if n, ok := b.TileAt(c.neighbor(d)); ok {
				require.Equal(t, tile.sideProfile(d), n.Tile.sideProfile(oppositeSide(d)), "the position is a legal one")
			}
		}
	}

	// The river runs across both tiles as one feature; each bank is its own field.
	byZone := map[zoneRef]*FeatureGroup{}
	for _, g := range b.featuresInBoardOrder() {
		for _, z := range g.Zones {
			byZone[zoneRef{z.Coord, z.ZoneIndex}] = g
		}
	}
	river := byZone[zoneRef{Coord{0, 0}, 0}]
	assert.Equal(t, Feature(FeatureRiver), river.Type)
	assert.Same(t, river, byZone[zoneRef{Coord{1, 0}, 0}])
	north, south := byZone[zoneRef{Coord{0, 0}, 1}], byZone[zoneRef{Coord{0, 0}, 2}]
	assert.Same(t, north, byZone[zoneRef{Coord{1, 0}, 1}])
	assert.Same(t, north, byZone[zoneRef{Coord{0, 1}, 1}], "the north bank meets the city tile's field")
	assert.Same(t, south, byZone[zoneRef{Coord{1, 0}, 2}])
	assert.NotSame(t, north, south)

	// A meeple on each bank, and one on the river itself (as an old or
	// hand-edited save might hold). Only the bank beside the finished city
	// scores, and no event ever names the river.
	b.Meeples = []*Meeple{
		{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 1, Type: "default", Active: true},
		{PlayerID: "p2", Coord: Coord{1, 0}, ZoneIndex: 2, Type: "default", Active: true},
		{PlayerID: "p2", Coord: Coord{1, 0}, ZoneIndex: 0, Type: "default", Active: true},
	}
	events := append(b.ScoreCompletedFeatures(), b.ScoreIncompleteFeatures()...)
	require.Len(t, events, 1)
	assert.Equal(t, "field", events[0].GetFeatureType())
	assert.Equal(t, "p1", events[0].GetPlayerID())
	assert.Equal(t, DefaultScoringRules().FieldCity, events[0].GetPoints())
	for _, e := range events {
		assert.False(t, strings.Contains(e.GetFeatureType(), "river"))
	}
}

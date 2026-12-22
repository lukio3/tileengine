package tileengine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	// A city in the west and one in the east that both reach the north
	// side, where a field comes to a point between them.
	testSplitCity = Tile{ID: "test-split-city", Zones: []FeatureZone{
		{Type: FeatureCity, Edges: []EdgeSegment{WestFull, NorthHalfWest}, X: 15, Y: 50},
		{Type: FeatureCity, Edges: []EdgeSegment{EastFull, NorthHalfEast}, X: 85, Y: 50},
		{Type: FeatureField, Edges: []EdgeSegment{SouthFull}, X: 50, Y: 30},
	}}
	// A field in the north and one in the south that both reach the west
	// side, where a city from the east comes to a point between them.
	testSplitField = Tile{ID: "test-split-field", Zones: []FeatureZone{
		{Type: FeatureCity, Edges: []EdgeSegment{EastFull}, X: 70, Y: 50},
		{Type: FeatureField, Edges: []EdgeSegment{NorthFull, WestHalfNorth}, X: 30, Y: 85},
		{Type: FeatureField, Edges: []EdgeSegment{SouthFull, WestHalfSouth}, X: 30, Y: 15},
	}}
)

func TestSplitSideValidation(t *testing.T) {
	assert.NoError(t, ValidateTileCatalog(map[string]Tile{"a": testSplitCity, "b": testSplitField}, "c"))
	field := func(edges ...EdgeSegment) FeatureZone { return FeatureZone{Type: FeatureField, Edges: edges} }
	for want, tile := range map[string]Tile{
		"must be split into both":        {ID: "x", Zones: []FeatureZone{field(NorthHalfWest, EastFull, SouthFull, WestFull)}},
		"nothing else":                   {ID: "x", Zones: []FeatureZone{field(NorthHalfWest, NorthHalfEast, NorthMid, EastFull, SouthFull, WestFull)}},
		"between two different features": {ID: "x", Zones: []FeatureZone{field(NorthHalfWest, EastFull, SouthFull, WestFull), {Type: FeatureCity, Edges: []EdgeSegment{NorthHalfEast}}}},
	} {
		assert.ErrorContains(t, ValidateTileCatalog(map[string]Tile{"x": tile}, "c"), want)
	}
}

func TestSplitSidesTurn(t *testing.T) {
	for seg := range quarterTurn {
		assert.Equal(t, seg, RotateSegment(seg, 360))
		assert.Equal(t, seg, RotateSegment(RotateSegment(seg, 270), 90))
		assert.Equal(t, RotateSegment(seg, 180).BaseDirection(), oppositeSide(seg.BaseDirection()))
	}
	assert.Equal(t, EastHalfNorth, RotateSegment(NorthHalfWest, 90))
	assert.Equal(t, WestHalfSouth, RotateSegment(NorthHalfWest, 270))
}

// A tile with one feature along the whole side joins the two halves; a tile
// split the same way keeps them apart. Both fit, however they are turned.
func TestSplitSidesJoin(t *testing.T) {
	for _, rot := range []int{0, 90, 180, 270} {
		turn := func(c Coord) Coord { // turns a position with the tiles
			for r := rot; r > 0; r -= 90 {
				c = Coord{c.Y, -c.X}
			}
			return c
		}
		b := fogBoard(t)
		putTile(b, Coord{0, 0}, testSplitCity.Rotated(rot), "")
		assert.Len(t, b.featuresInBoardOrder(), 3)
		cap := testCityCap.Rotated(180 + rot)
		north := turn(Coord{0, 1})
		require.NoError(t, b.fitsAt(north, cap))
		putTile(b, north, cap, "")
		g := groupAt(t, b, Coord{0, 0}, 0)
		assert.Len(t, g.Zones, 3, "one city now")
		assert.Equal(t, g.ID != "", b.isOn(g, north))
		assert.False(t, b.IsCityComplete(g))
		putTile(b, turn(Coord{-1, 0}), testCityCap.Rotated(90+rot), "")
		putTile(b, turn(Coord{1, 0}), testCityCap.Rotated(270+rot), "")
		assert.True(t, b.IsCityComplete(groupAt(t, b, Coord{0, 0}, 0)))
		assert.True(t, b.IsCityComplete(groupAt(t, b, north, 0)))
		b.putPiece("p1", OrdinaryMeeple, Coord{0, 0}, 0)
		assert.Equal(t, 8, b.ScoreCompletedFeatures()[0].GetPoints(), "4 tiles")

		b = fogBoard(t)
		putTile(b, Coord{0, 0}, testSplitCity.Rotated(rot), "")
		twin := testSplitCity.Rotated(180 + rot)
		require.NoError(t, b.fitsAt(north, twin))
		putTile(b, north, twin, "")
		assert.Len(t, groupAt(t, b, Coord{0, 0}, 0).Zones, 2)
		assert.Len(t, groupAt(t, b, Coord{0, 0}, 1).Zones, 2)
		assert.Error(t, b.fitsAt(turn(Coord{0, -1}), testSplitCity.Rotated(rot)), "a city beside a field")

		b = fogBoard(t)
		putTile(b, Coord{0, 0}, testSplitField.Rotated(rot), "")
		putTile(b, turn(Coord{-1, 0}), testCloister.Rotated(rot), "")
		assert.Len(t, groupAt(t, b, Coord{0, 0}, 1).Zones, 3, "the monastery's field joins the two")
	}
}

// The fields on both sides of the point touch the city.
func TestFieldsBesideASplitSide(t *testing.T) {
	for id, want := range map[string]string{
		"split city":  "CCFC city:NW city:NE field:S>0>1",
		"split field": "FCFF city:E field:NW>0 field:SW>0",
	} {
		tile := testSplitCity
		if id == "split field" {
			tile = testSplitField
		}
		assert.Equal(t, want, describeTile(t, tile))
	}
}

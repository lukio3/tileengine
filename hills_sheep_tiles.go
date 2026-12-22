package tileengine

// The hills and sheep expansion's 18 tiles: 8 with a hill, where geese graze
// too, 8 with a vineyard, two pairs of which are alike, and 2 with a
// monastery. Their sides and features follow a physical set, read tile by
// tile; the art itself is not part of this package.
//
// On hs-vineyard-1 two fields reach the west side, where a city comes to a
// point between them, and on hs-vineyard-2 two cities reach the north side,
// where a field does. Those sides are split between the two zones.

func cloister(x, y float64) FeatureZone {
	return FeatureZone{Type: FeatureMonastery, Edges: []EdgeSegment{}, Center: true, X: x, Y: y}
}

var hsTileList = []Tile{
	{ID: "hs-hill-1", Zones: []FeatureZone{ // city in the north, road bending west to south
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureRoad, 25, 35, WestMid, SouthMid),
		icZone(FeatureField, 84, 25, EastFull, WestNorth, SouthEast),
		icZone(FeatureField, 12, 12, WestSouth, SouthWest),
	}},
	{ID: "hs-hill-2", Zones: []FeatureZone{ // city in the north, road bending east to south
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureRoad, 62, 40, EastMid, SouthMid),
		icZone(FeatureField, 18, 22, WestFull, EastNorth, SouthWest),
		icZone(FeatureField, 84, 18, EastSouth, SouthEast),
	}},
	{ID: "hs-hill-3", Zones: []FeatureZone{ // road from the city's gate to the south
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureRoad, 36, 42, SouthMid),
		icZone(FeatureField, 14, 45, WestFull, SouthWest),
		icZone(FeatureField, 82, 20, EastFull, SouthEast),
	}},
	{ID: "hs-hill-4", Zones: []FeatureZone{
		icZone(FeatureCity, 30, 72, NorthFull, WestFull),
		icZone(FeatureField, 45, 18, EastFull, SouthFull),
	}},
	{ID: "hs-hill-5", Zones: []FeatureZone{ // two roads ending at a village
		icZone(FeatureRoad, 18, 52, WestMid),
		icZone(FeatureRoad, 52, 15, SouthMid),
		icZone(FeatureField, 80, 28, NorthFull, EastFull, WestNorth, SouthEast),
		icZone(FeatureField, 20, 18, WestSouth, SouthWest),
	}},
	{ID: "hs-hill-6", Zones: []FeatureZone{ // two roads ending at a house
		icZone(FeatureRoad, 46, 84, NorthMid),
		icZone(FeatureRoad, 58, 28, SouthMid),
		icZone(FeatureField, 18, 28, WestFull, NorthWest, SouthWest),
		icZone(FeatureField, 85, 40, EastFull, NorthEast, SouthEast),
	}},
	{ID: "hs-hill-7", Zones: []FeatureZone{ // cities in the north and south
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureCity, 50, 8, SouthFull),
		icZone(FeatureField, 84, 45, EastFull, WestFull),
	}},
	{ID: "hs-hill-8", Zones: []FeatureZone{ // separate cities in the north and west
		icZone(FeatureCity, 60, 90, NorthFull),
		icZone(FeatureCity, 10, 40, WestFull),
		icZone(FeatureField, 42, 20, EastFull, SouthFull),
	}},

	{ID: "hs-monastery-1", Zones: []FeatureZone{
		cloister(27, 50),
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureRoad, 62, 40, EastMid, SouthMid),
		icZone(FeatureField, 22, 18, WestFull, EastNorth, SouthWest),
		icZone(FeatureField, 84, 18, EastSouth, SouthEast),
	}},
	{ID: "hs-monastery-2", Zones: []FeatureZone{ // a road that ends at the monastery, and one passing by
		cloister(30, 45),
		icZone(FeatureRoad, 50, 12, SouthMid),
		icZone(FeatureRoad, 65, 60, NorthMid, EastMid),
		icZone(FeatureField, 18, 78, WestFull, NorthWest, SouthWest, SouthEast, EastSouth),
		icZone(FeatureField, 85, 85, NorthEast, EastNorth),
	}},

	{ID: "hs-vineyard-1", Count: 2, Zones: []FeatureZone{ // a city from the east, coming to a point in the west
		icZone(FeatureCity, 60, 58, EastFull),
		icZone(FeatureField, 30, 88, NorthFull, WestHalfNorth),
		icZone(FeatureField, 16, 20, SouthFull, WestHalfSouth),
	}},
	{ID: "hs-vineyard-2", Count: 2, Zones: []FeatureZone{ // cities in the west and east, a field coming to a point in the north
		icZone(FeatureCity, 16, 50, WestFull, NorthHalfWest),
		icZone(FeatureCity, 88, 45, EastFull, NorthHalfEast),
		icZone(FeatureField, 50, 62, SouthFull),
	}},
	{ID: "hs-vineyard-3", Zones: []FeatureZone{
		icZone(FeatureCity, 30, 72, NorthFull, WestFull),
		icZone(FeatureField, 80, 25, EastFull, SouthFull),
	}},
	{ID: "hs-vineyard-4", Zones: []FeatureZone{ // separate cities, a road from the northern one's gate to the south
		icZone(FeatureCity, 58, 86, NorthFull),
		icZone(FeatureCity, 6, 50, WestFull),
		icZone(FeatureRoad, 42, 34, SouthMid),
		icZone(FeatureField, 24, 20, SouthWest),
		// Two halves, not EastFull: a full side would count as touching the
		// city on the side facing it, which the road keeps apart.
		icZone(FeatureField, 88, 50, EastHalfNorth, EastHalfSouth, SouthEast),
	}},
	{ID: "hs-vineyard-5", Zones: []FeatureZone{ // two cities that touch wall to wall in the middle
		icZone(FeatureCity, 16, 50, WestFull),
		icZone(FeatureCity, 84, 50, EastFull),
		icZone(FeatureField, 50, 86, NorthFull),
		icZone(FeatureField, 26, 9, SouthFull),
	}},
	{ID: "hs-vineyard-6", Zones: []FeatureZone{ // a second road ends at a village south of the first
		icZone(FeatureRoad, 25, 52, WestMid, EastMid),
		icZone(FeatureRoad, 50, 11, SouthMid),
		icZone(FeatureField, 30, 80, NorthFull, WestNorth, EastNorth),
		icZone(FeatureField, 80, 22, EastSouth, SouthEast, SouthWest, WestSouth),
	}},
}

// hsMarks says where each tile's hill (with its geese) or vineyard is drawn.
var hsMarks = map[string][]TileMark{
	"hs-hill-1": hill(66, 42),
	"hs-hill-2": hill(36, 46),
	"hs-hill-3": hill(68, 45),
	"hs-hill-4": hill(70, 24),
	"hs-hill-5": hill(68, 60),
	"hs-hill-6": hill(70, 65),
	"hs-hill-7": hill(45, 45),
	"hs-hill-8": hill(68, 28),

	"hs-vineyard-1": {{Symbol: SymbolVineyard, X: 48, Y: 20}},
	"hs-vineyard-2": {{Symbol: SymbolVineyard, X: 55, Y: 22}},
	"hs-vineyard-3": {{Symbol: SymbolVineyard, X: 55, Y: 25}},
	"hs-vineyard-4": {{Symbol: SymbolVineyard, X: 68, Y: 35}},
	"hs-vineyard-5": {{Symbol: SymbolVineyard, X: 54, Y: 20}},
	"hs-vineyard-6": {{Symbol: SymbolVineyard, X: 68, Y: 78}},
}

func hill(x, y float64) []TileMark {
	return []TileMark{{Symbol: SymbolHill, X: x, Y: y}, {Symbol: SymbolGeese, X: x - 14, Y: y - 10}}
}

var hsTiles = tileSet(hsTileList)

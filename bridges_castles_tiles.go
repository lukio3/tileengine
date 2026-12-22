package tileengine

// The bridges, castles and bazaars expansion's 12 tiles. Their sides and
// features follow a physical set, read tile by tile; the art itself is not
// part of this package. Eight show a bazaar, which is a mark on the tile and
// has no rule of its own: like a village, a road ends at it.
var bcTileList = []Tile{
	{ID: "bc-bazaar-1", Zones: []FeatureZone{ // nothing but field round it
		icZone(FeatureField, 74, 66, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "bc-bazaar-2", Zones: []FeatureZone{ // city in the north, a road to the south
		icZone(FeatureCity, 50, 92, NorthFull),
		icZone(FeatureRoad, 48, 14, SouthMid),
		icZone(FeatureField, 16, 40, EastFull, SouthWest, SouthEast, WestFull),
	}},
	{ID: "bc-bazaar-3", Zones: []FeatureZone{ // roads to the north and south
		icZone(FeatureRoad, 52, 92, NorthMid),
		icZone(FeatureRoad, 50, 22, SouthMid),
		icZone(FeatureField, 18, 40, NorthWest, SouthWest, WestFull),
		icZone(FeatureField, 86, 72, NorthEast, EastFull, SouthEast),
	}},
	{ID: "bc-bazaar-4", Count: 2, Zones: []FeatureZone{ // city on every side
		icZone(FeatureCity, 24, 70, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "bc-bazaar-5", Zones: []FeatureZone{ // roads to the north and south again
		icZone(FeatureRoad, 50, 90, NorthMid),
		icZone(FeatureRoad, 54, 24, SouthMid),
		icZone(FeatureField, 18, 24, NorthWest, SouthWest, WestFull),
		icZone(FeatureField, 84, 62, NorthEast, EastFull, SouthEast),
	}},
	{ID: "bc-bazaar-6", Zones: []FeatureZone{ // city from west to east
		icZone(FeatureCity, 18, 50, WestFull, EastFull),
		icZone(FeatureField, 40, 93, NorthFull),
		icZone(FeatureField, 50, 7, SouthFull),
	}},
	{ID: "bc-bazaar-7", Zones: []FeatureZone{ // a road to the south
		icZone(FeatureRoad, 52, 20, SouthMid),
		icZone(FeatureField, 20, 78, NorthFull, EastFull, SouthWest, SouthEast, WestFull),
	}},
	{ID: "bc-plain-1", Zones: []FeatureZone{ // a road passes below the monastery
		cloister(48, 60),
		icZone(FeatureRoad, 50, 20, WestMid, EastMid),
		icZone(FeatureField, 18, 84, NorthFull, EastNorth, WestNorth),
		icZone(FeatureField, 84, 10, EastSouth, SouthFull, WestSouth),
	}},
	{ID: "bc-plain-2", Zones: []FeatureZone{ // a monastery inside a city
		cloister(50, 52),
		icZone(FeatureCity, 14, 50, WestFull, EastFull),
		icZone(FeatureField, 50, 93, NorthFull),
		icZone(FeatureField, 50, 7, SouthFull),
	}},
	{ID: "bc-plain-3", Zones: []FeatureZone{ // three cities, and a road to the gate of the one in the east
		icZone(FeatureCity, 50, 92, NorthFull),
		icZone(FeatureCity, 92, 50, EastFull),
		icZone(FeatureCity, 8, 50, WestFull),
		icZone(FeatureRoad, 46, 40, SouthMid),
		tbCentre(icZone(FeatureField, 32, 66, SouthWest)),
		icZone(FeatureField, 72, 14, SouthEast),
	}},
	{ID: "bc-plain-4", Zones: []FeatureZone{ // city in the west, a road from its gate to the east
		icZone(FeatureCity, 24, 64, WestFull),
		icZone(FeatureRoad, 72, 42, EastMid),
		icZone(FeatureField, 40, 95, NorthFull),
		tbCentre(icZone(FeatureField, 88, 64, EastNorth)),
		icZone(FeatureField, 40, 12, EastSouth, SouthFull),
	}},
}

var bcTiles = tileSet(bcTileList)

// bcMarks says where the bazaars are.
var bcMarks = map[string][]TileMark{
	"bc-bazaar-1": {{Symbol: SymbolBazaar, X: 38, Y: 64}},
	"bc-bazaar-2": {{Symbol: SymbolBazaar, X: 50, Y: 42}},
	"bc-bazaar-3": {{Symbol: SymbolBazaar, X: 42, Y: 66}},
	"bc-bazaar-4": {{Symbol: SymbolBazaar, X: 56, Y: 42}},
	"bc-bazaar-5": {{Symbol: SymbolBazaar, X: 40, Y: 64}},
	"bc-bazaar-6": {{Symbol: SymbolBazaar, X: 58, Y: 46}},
	"bc-bazaar-7": {{Symbol: SymbolBazaar, X: 58, Y: 64}},
}

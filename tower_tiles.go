package tileengine

// The tower expansion's 18 tiles: 12 with a thief, 1 with the foundation of a
// tower in the draw pile, and 5 with one that are kept beside it. Their sides
// and features follow a physical set, read tile by tile; the art itself is
// not part of this package.
var twTileList = []Tile{
	{ID: "tw-thief-1", Zones: []FeatureZone{ // a road crosses a city on a bridge
		icZone(FeatureCity, 18, 50, WestFull, EastFull),
		icZone(FeatureRoad, 56, 52, NorthMid, SouthMid),
		icZone(FeatureField, 36, 94, NorthWest),
		icZone(FeatureField, 78, 94, NorthEast),
		icZone(FeatureField, 26, 8, SouthWest),
		icZone(FeatureField, 76, 8, SouthEast),
	}},
	{ID: "tw-thief-2", Zones: []FeatureZone{ // a road between two cities
		icZone(FeatureCity, 50, 92, NorthFull),
		icZone(FeatureCity, 50, 9, SouthFull),
		icZone(FeatureRoad, 50, 42, WestMid, EastMid),
		icZone(FeatureField, 16, 66, WestNorth, EastNorth),
		icZone(FeatureField, 90, 28, WestSouth, EastSouth),
	}},
	{ID: "tw-thief-3", Zones: []FeatureZone{ // city on three sides, a road from its gate
		icZone(FeatureCity, 24, 64, NorthFull, EastFull, WestFull),
		icZone(FeatureRoad, 62, 11, SouthMid),
		icZone(FeatureField, 36, 9, SouthWest),
		icZone(FeatureField, 84, 7, SouthEast),
	}},
	{ID: "tw-thief-4", Zones: []FeatureZone{ // a second city below it, and a strip of field between
		icMark(icZone(FeatureCity, 24, 58, NorthFull, EastFull, WestFull), BonusShield, 14, 88),
		icZone(FeatureCity, 50, 5, SouthFull),
		tbCentre(icZone(FeatureField, 50, 22)),
	}},
	{ID: "tw-thief-5", Zones: []FeatureZone{ // two bends
		icZone(FeatureRoad, 36, 70, NorthMid, WestMid),
		icZone(FeatureRoad, 74, 28, EastMid, SouthMid),
		icZone(FeatureField, 14, 86, NorthWest, WestNorth),
		icZone(FeatureField, 24, 24, NorthEast, EastNorth, SouthWest, WestSouth),
		icZone(FeatureField, 90, 10, EastSouth, SouthEast),
	}},
	{ID: "tw-thief-6", Zones: []FeatureZone{ // city in the north
		icZone(FeatureCity, 50, 92, NorthFull),
		icZone(FeatureField, 24, 26, EastFull, SouthFull, WestFull),
	}},
	{ID: "tw-thief-7", Zones: []FeatureZone{ // two cities
		icZone(FeatureCity, 54, 92, NorthFull),
		icZone(FeatureCity, 9, 46, WestFull),
		icZone(FeatureField, 40, 24, EastFull, SouthFull),
	}},
	{ID: "tw-thief-8", Zones: []FeatureZone{ // a road from a city's gate to the south
		icZone(FeatureCity, 50, 88, NorthFull),
		icZone(FeatureRoad, 50, 20, SouthMid),
		icZone(FeatureField, 12, 40, WestFull, SouthWest),
		icZone(FeatureField, 88, 28, EastFull, SouthEast),
	}},
	{ID: "tw-thief-9", Zones: []FeatureZone{ // a bend below a city
		icZone(FeatureCity, 54, 86, NorthFull),
		icZone(FeatureRoad, 38, 46, WestMid, SouthMid),
		icZone(FeatureField, 12, 66, WestNorth, EastFull, SouthEast),
		icZone(FeatureField, 16, 14, SouthWest, WestSouth),
	}},
	{ID: "tw-thief-10", Zones: []FeatureZone{ // the road runs along the city's wall and parts the field above it
		icZone(FeatureCity, 50, 86, NorthFull),
		icZone(FeatureRoad, 30, 54, WestMid, EastMid),
		icZone(FeatureField, 10, 70, WestNorth),
		icZone(FeatureField, 91, 70, EastNorth),
		icZone(FeatureField, 80, 16, EastSouth, SouthFull, WestSouth),
	}},
	{ID: "tw-thief-11", Zones: []FeatureZone{ // a big city with a gate to the east
		icZone(FeatureCity, 20, 36, NorthFull, WestFull),
		icZone(FeatureRoad, 92, 48, EastMid),
		icZone(FeatureField, 94, 76, EastNorth),
		tbCentre(icZone(FeatureField, 94, 20, EastSouth)),
		icZone(FeatureField, 50, 5, SouthFull),
	}},
	{ID: "tw-thief-12", Zones: []FeatureZone{ // a big city
		icZone(FeatureCity, 24, 78, NorthFull, WestFull),
		icZone(FeatureField, 40, 20, EastFull, SouthFull),
	}},
	{ID: "tw-tower-1", Count: -1, Zones: []FeatureZone{ // two roads end at it
		site(FeatureTower, 50, 44),
		icZone(FeatureRoad, 10, 50, WestMid),
		icZone(FeatureRoad, 50, 9, SouthMid),
		icZone(FeatureField, 80, 80, WestNorth, NorthFull, EastFull, SouthEast),
		icZone(FeatureField, 14, 14, SouthWest, WestSouth),
	}},
	{ID: "tw-tower-2", Count: -1, Zones: []FeatureZone{ // three
		site(FeatureTower, 50, 50),
		icZone(FeatureRoad, 50, 92, NorthMid),
		icZone(FeatureRoad, 91, 50, EastMid),
		icZone(FeatureRoad, 9, 50, WestMid),
		icZone(FeatureField, 16, 84, NorthWest, WestNorth),
		icZone(FeatureField, 84, 84, NorthEast, EastNorth),
		icZone(FeatureField, 50, 12, EastSouth, SouthFull, WestSouth),
	}},
	{ID: "tw-tower-3", Count: -1, Zones: []FeatureZone{ // four
		site(FeatureTower, 50, 50),
		icZone(FeatureRoad, 50, 92, NorthMid),
		icZone(FeatureRoad, 91, 50, EastMid),
		icZone(FeatureRoad, 50, 9, SouthMid),
		icZone(FeatureRoad, 9, 50, WestMid),
		icZone(FeatureField, 16, 84, NorthWest, WestNorth),
		icZone(FeatureField, 84, 84, NorthEast, EastNorth),
		icZone(FeatureField, 84, 16, EastSouth, SouthEast),
		icZone(FeatureField, 16, 16, SouthWest, WestSouth),
	}},
	{ID: "tw-tower-4", Count: -1, Zones: []FeatureZone{ // none
		site(FeatureTower, 54, 40),
		icZone(FeatureField, 18, 74, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "tw-tower-5", Count: -1, Zones: []FeatureZone{ // beside a monastery
		site(FeatureTower, 74, 74),
		cloister(38, 34),
		icZone(FeatureField, 16, 78, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "tw-tower-6", Zones: []FeatureZone{ // below a city
		site(FeatureTower, 72, 34),
		icZone(FeatureCity, 50, 92, NorthFull),
		icZone(FeatureField, 20, 26, EastFull, SouthFull, WestFull),
	}},
}

var twTiles = tileSet(twTileList)

// twAside are the tiles with a tower that are kept beside the draw pile.
var twAside = []string{"tw-tower-1", "tw-tower-2", "tw-tower-3", "tw-tower-4", "tw-tower-5"}

// twMarks says where each thief is, and what he is worth.
var twMarks = map[string][]TileMark{
	"tw-thief-1":  {{Symbol: SymbolThief, X: 84, Y: 66, Value: 4}},
	"tw-thief-2":  {{Symbol: SymbolThief, X: 62, Y: 66, Value: 2}},
	"tw-thief-3":  {{Symbol: SymbolThief, X: 72, Y: 62, Value: 5}},
	"tw-thief-4":  {{Symbol: SymbolThief, X: 72, Y: 66, Value: 6}},
	"tw-thief-5":  {{Symbol: SymbolThief, X: 66, Y: 72, Value: 1}},
	"tw-thief-6":  {{Symbol: SymbolThief, X: 72, Y: 40, Value: 1}},
	"tw-thief-7":  {{Symbol: SymbolThief, X: 72, Y: 50, Value: 3}},
	"tw-thief-8":  {{Symbol: SymbolThief, X: 72, Y: 56, Value: 2}},
	"tw-thief-9":  {{Symbol: SymbolThief, X: 76, Y: 32, Value: 3}},
	"tw-thief-10": {{Symbol: SymbolThief, X: 36, Y: 22, Value: 4}},
	"tw-thief-11": {{Symbol: SymbolThief, X: 50, Y: 70, Value: 6}},
	"tw-thief-12": {{Symbol: SymbolThief, X: 76, Y: 40, Value: 5}},
}

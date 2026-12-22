package tileengine

// The count, king and robber expansion's 10 land tiles, one of each: 5 with a
// shrine and 5 without, and the 12 tiles of the great city. Their sides and features follow a physical set, read
// tile by tile; the art itself is not part of this package.

// shrine is a monastery zone that is a shrine.
func shrine(x, y float64) FeatureZone {
	return icMark(cloister(x, y), BonusShrine, x, y)
}

var ckTileList = []Tile{
	{ID: "ck-shrine-1", Zones: []FeatureZone{ // roads to the north and south
		shrine(50, 56),
		icZone(FeatureRoad, 50, 92, NorthMid),
		icZone(FeatureRoad, 50, 12, SouthMid),
		icZone(FeatureField, 14, 50, NorthWest, WestFull, SouthWest),
		icZone(FeatureField, 86, 50, NorthEast, EastFull, SouthEast),
	}},
	{ID: "ck-shrine-2", Zones: []FeatureZone{ // a road to the south
		shrine(50, 56),
		icZone(FeatureRoad, 50, 12, SouthMid),
		icZone(FeatureField, 14, 76, NorthFull, EastFull, SouthEast, SouthWest, WestFull),
	}},
	{ID: "ck-shrine-3", Zones: []FeatureZone{ // city in the north, a road to the south
		shrine(50, 46),
		icZone(FeatureCity, 50, 92, NorthFull),
		icZone(FeatureRoad, 50, 9, SouthMid),
		icZone(FeatureField, 14, 30, EastFull, SouthEast, SouthWest, WestFull),
	}},
	{ID: "ck-shrine-4", Zones: []FeatureZone{ // city in the north
		shrine(50, 46),
		icZone(FeatureCity, 50, 92, NorthFull),
		icZone(FeatureField, 14, 24, EastFull, SouthFull, WestFull),
	}},
	{ID: "ck-shrine-5", Zones: []FeatureZone{ // nothing but field round it
		shrine(46, 62),
		icZone(FeatureField, 20, 16, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "ck-plain-1", Zones: []FeatureZone{ // a big city with a gate to the east and one to the south
		icZone(FeatureCity, 34, 66, NorthFull, WestFull),
		icZone(FeatureRoad, 92, 54, EastMid),
		icZone(FeatureRoad, 50, 14, SouthMid),
		icZone(FeatureField, 94, 80, EastNorth),
		tbCentre(icZone(FeatureField, 94, 24, EastSouth)),
		icZone(FeatureField, 26, 8, SouthWest),
		tbCentre(icZone(FeatureField, 74, 8, SouthEast)),
	}},
	{ID: "ck-plain-2", Zones: []FeatureZone{ // city in the north, a road from its gate to the west
		icZone(FeatureCity, 50, 92, NorthFull),
		icZone(FeatureRoad, 36, 52, WestMid),
		icZone(FeatureField, 14, 70, WestNorth),
		icZone(FeatureField, 78, 40, EastFull, SouthFull, WestSouth),
	}},
	{ID: "ck-plain-3", Zones: []FeatureZone{ // one city over a bridge across another
		icZone(FeatureCity, 72, 94, NorthFull, SouthFull),
		icZone(FeatureCity, 14, 50, WestFull, EastFull),
		tbCentre(icZone(FeatureField, 26, 72)),
		tbCentre(icZone(FeatureField, 74, 26)),
	}},
	{ID: "ck-plain-4", Zones: []FeatureZone{ // a road from the city's gate, and another in the corner
		icZone(FeatureCity, 50, 92, NorthFull),
		icZone(FeatureRoad, 34, 50, WestMid),
		icZone(FeatureRoad, 66, 30, EastMid, SouthMid),
		icZone(FeatureField, 12, 70, WestNorth),
		icZone(FeatureField, 24, 18, EastNorth, SouthWest, WestSouth),
		icZone(FeatureField, 88, 14, EastSouth, SouthEast),
	}},
	{ID: "ck-plain-5", Zones: []FeatureZone{ // monastery below a city
		cloister(56, 40),
		icZone(FeatureCity, 50, 92, NorthFull),
		icZone(FeatureField, 16, 30, EastFull, SouthFull, WestFull),
	}},
}

var ckTiles = tileSet(append(ckTileList, ckCityList...))

// The great city: twelve tiles, four wide and three high, that stand on the
// board from the start. A road ends at its gate in the west, one in the north
// and one in the south, and two small cities lie against the block's own
// sides. Inside its wall every tile has one FeatureGreatCity zone; the field
// outside the wall is in three parts, between the roads.
var ckCityList = []Tile{
	{ID: "ck-city-1", Zones: []FeatureZone{ // top left
		icZone(FeatureRoad, 12, 56, WestMid),
		icZone(FeatureField, 20, 84, WestNorth, NorthFull, EastNorth),
		icZone(FeatureField, 12, 14, WestSouth, SouthWest),
		icZone(FeatureGreatCity, 70, 40, EastMid, EastSouth, SouthMid, SouthEast),
	}},
	{ID: "ck-city-2", Zones: []FeatureZone{ // the cathedral
		icZone(FeatureField, 50, 90, WestNorth, NorthFull, EastNorth),
		icZone(FeatureGreatCity, 46, 36, WestMid, WestSouth, SouthFull, EastMid, EastSouth),
	}},
	{ID: "ck-city-3", Zones: []FeatureZone{ // the castle
		icZone(FeatureField, 50, 90, WestNorth, NorthFull, EastNorth),
		icZone(FeatureGreatCity, 56, 36, WestMid, WestSouth, SouthFull, EastMid, EastSouth),
	}},
	{ID: "ck-city-4", Zones: []FeatureZone{ // top right
		icZone(FeatureRoad, 48, 80, NorthMid),
		icZone(FeatureField, 16, 88, WestNorth, NorthWest),
		icZone(FeatureField, 86, 60, NorthEast, EastFull, SouthEast),
		icZone(FeatureGreatCity, 32, 30, WestMid, WestSouth, SouthWest, SouthMid),
	}},
	{ID: "ck-city-5", Zones: []FeatureZone{ // middle left
		icZone(FeatureField, 12, 50, NorthWest, WestFull, SouthWest),
		icZone(FeatureGreatCity, 70, 50, NorthMid, NorthEast, EastFull, SouthMid, SouthEast),
	}},
	{ID: "ck-city-6", Zones: []FeatureZone{ // the middle
		icZone(FeatureGreatCity, 50, 50, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "ck-city-7", Zones: []FeatureZone{
		icZone(FeatureGreatCity, 50, 50, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "ck-city-8", Zones: []FeatureZone{ // the market
		icZone(FeatureField, 90, 50, NorthEast, EastFull, SouthEast),
		icZone(FeatureGreatCity, 40, 50, NorthWest, NorthMid, WestFull, SouthWest, SouthMid),
	}},
	{ID: "ck-city-9", Zones: []FeatureZone{ // bottom left
		icZone(FeatureCity, 44, 8, SouthFull),
		icZone(FeatureField, 12, 52, NorthWest, WestFull, EastSouth),
		icZone(FeatureGreatCity, 76, 76, NorthMid, NorthEast, EastNorth, EastMid),
	}},
	{ID: "ck-city-10", Zones: []FeatureZone{ // the smithy
		icZone(FeatureField, 50, 10, WestSouth, SouthFull, EastSouth),
		icZone(FeatureGreatCity, 46, 64, WestNorth, WestMid, NorthFull, EastNorth, EastMid),
	}},
	{ID: "ck-city-11", Zones: []FeatureZone{
		icZone(FeatureRoad, 52, 14, SouthMid),
		icZone(FeatureField, 14, 12, WestSouth, SouthWest),
		icZone(FeatureField, 86, 12, SouthEast, EastSouth),
		icZone(FeatureGreatCity, 50, 64, WestNorth, WestMid, NorthFull, EastNorth, EastMid),
	}},
	{ID: "ck-city-12", Zones: []FeatureZone{ // bottom right
		icZone(FeatureCity, 92, 46, EastFull),
		icZone(FeatureField, 40, 12, WestSouth, SouthFull, NorthEast),
		icZone(FeatureGreatCity, 24, 76, WestNorth, WestMid, NorthWest, NorthMid),
	}},
}

// ckCityStart is where the city's top left tile lies. The city keeps to the
// left of (0,0), so that a river can start there.
var ckCityStart = Coord{X: -4, Y: 1}

// ckCityAt is where the i-th of ckCityList lies.
func ckCityAt(i int) Coord {
	return Coord{X: ckCityStart.X + i%4, Y: ckCityStart.Y - i/4}
}

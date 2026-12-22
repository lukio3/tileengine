package tileengine

// The count, king and robber expansion's 10 land tiles, one of each: 5 with a
// shrine and 5 without. Their sides and features follow a physical set, read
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

var ckTiles = tileSet(ckTileList)

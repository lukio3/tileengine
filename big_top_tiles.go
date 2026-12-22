package tileengine

// The big top expansion's 20 tiles: 8 with a site for acrobats and 12 with a
// site for the circus. Their sides and features follow a physical set, read
// tile by tile; the art itself is not part of this package.
//
// A site ends every road that reaches it and keeps the fields between them
// apart. Where it stands right at a city's wall, it keeps the fields on
// either side of it apart too.

func site(t Feature, x, y float64) FeatureZone {
	return FeatureZone{Type: t, Edges: []EdgeSegment{}, Center: true, X: x, Y: y}
}

var btTileList = []Tile{
	{ID: "bt-acrobats-1", Zones: []FeatureZone{
		site(FeatureAcrobats, 46, 46),
		icZone(FeatureField, 84, 20, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "bt-acrobats-2", Zones: []FeatureZone{
		site(FeatureAcrobats, 46, 56),
		icZone(FeatureRoad, 68, 16, SouthMid),
		icZone(FeatureField, 88, 60, NorthFull, EastFull, SouthEast, SouthWest, WestFull),
	}},
	{ID: "bt-acrobats-3", Count: 3, Zones: []FeatureZone{
		site(FeatureAcrobats, 46, 60),
		icZone(FeatureRoad, 10, 50, WestMid),
		icZone(FeatureRoad, 50, 14, SouthMid),
		icZone(FeatureField, 86, 26, NorthFull, EastFull, WestNorth, SouthEast),
		icZone(FeatureField, 18, 18, WestSouth, SouthWest),
	}},
	{ID: "bt-acrobats-4", Count: 2, Zones: []FeatureZone{
		site(FeatureAcrobats, 48, 50),
		icZone(FeatureRoad, 42, 90, NorthMid),
		icZone(FeatureRoad, 54, 9, SouthMid),
		icZone(FeatureField, 12, 72, WestFull, NorthWest, SouthWest),
		icZone(FeatureField, 88, 48, EastFull, NorthEast, SouthEast),
	}},
	{ID: "bt-acrobats-5", Zones: []FeatureZone{
		site(FeatureAcrobats, 44, 48),
		icZone(FeatureRoad, 62, 84, NorthMid),
		icZone(FeatureRoad, 88, 46, EastMid),
		icZone(FeatureRoad, 46, 9, SouthMid),
		icZone(FeatureField, 12, 72, WestFull, NorthWest, SouthWest),
		icZone(FeatureField, 88, 82, NorthEast, EastNorth),
		icZone(FeatureField, 86, 18, SouthEast, EastSouth),
	}},

	{ID: "bt-circus-1", Zones: []FeatureZone{
		site(FeatureCircus, 40, 62),
		icZone(FeatureRoad, 60, 22, SouthMid),
		icZone(FeatureField, 86, 30, NorthFull, EastFull, SouthEast, SouthWest, WestFull),
	}},
	{ID: "bt-circus-2", Zones: []FeatureZone{
		site(FeatureCircus, 45, 46),
		icZone(FeatureRoad, 88, 57, EastMid),
		icZone(FeatureRoad, 48, 8, SouthMid),
		icZone(FeatureField, 16, 84, NorthFull, WestFull, SouthWest, EastNorth),
		icZone(FeatureField, 86, 18, SouthEast, EastSouth),
	}},
	{ID: "bt-circus-3", Zones: []FeatureZone{
		site(FeatureCircus, 48, 54),
		icZone(FeatureRoad, 10, 45, WestMid),
		icZone(FeatureRoad, 89, 57, EastMid),
		icZone(FeatureField, 80, 86, NorthFull, WestNorth, EastNorth),
		icZone(FeatureField, 20, 14, SouthFull, WestSouth, EastSouth),
	}},
	{ID: "bt-circus-4", Zones: []FeatureZone{
		site(FeatureCircus, 48, 52),
		icZone(FeatureRoad, 9, 52, WestMid),
		icZone(FeatureRoad, 90, 52, EastMid),
		icZone(FeatureRoad, 50, 10, SouthMid),
		icZone(FeatureField, 14, 84, NorthFull, WestNorth, EastNorth),
		icZone(FeatureField, 16, 16, SouthWest, WestSouth),
		icZone(FeatureField, 86, 16, SouthEast, EastSouth),
	}},
	{ID: "bt-circus-5", Zones: []FeatureZone{
		site(FeatureCircus, 50, 46),
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureField, 82, 10, EastFull, SouthFull, WestFull),
	}},
	{ID: "bt-circus-6", Zones: []FeatureZone{
		site(FeatureCircus, 50, 48),
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureRoad, 9, 50, WestMid),
		icZone(FeatureField, 9, 70, WestNorth),
		icZone(FeatureField, 82, 12, EastFull, SouthFull, WestSouth),
	}},
	{ID: "bt-circus-7", Count: 2, Zones: []FeatureZone{
		site(FeatureCircus, 48, 40),
		icZone(FeatureCity, 50, 88, NorthFull),
		icZone(FeatureRoad, 50, 7, SouthMid),
		icZone(FeatureField, 12, 52, WestFull, SouthWest),
		icZone(FeatureField, 88, 40, EastFull, SouthEast),
	}},
	{ID: "bt-circus-8", Zones: []FeatureZone{
		site(FeatureCircus, 48, 50),
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureRoad, 9, 50, WestMid),
		icZone(FeatureRoad, 90, 50, EastMid),
		icZone(FeatureField, 9, 72, WestNorth),
		icZone(FeatureField, 91, 72, EastNorth),
		icZone(FeatureField, 50, 12, SouthFull, WestSouth, EastSouth),
	}},
	{ID: "bt-circus-9", Zones: []FeatureZone{
		site(FeatureCircus, 48, 48),
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureCity, 50, 8, SouthFull),
		icZone(FeatureField, 10, 48, WestFull),
		icZone(FeatureField, 90, 62, EastFull),
	}},
	{ID: "bt-circus-10", Zones: []FeatureZone{
		site(FeatureCircus, 48, 50),
		icZone(FeatureCity, 45, 90, NorthFull),
		icZone(FeatureCity, 92, 45, EastFull),
		icZone(FeatureRoad, 52, 9, SouthMid),
		icZone(FeatureField, 12, 34, WestFull, SouthWest),
		icZone(FeatureField, 72, 12, SouthEast),
	}},
	{ID: "bt-circus-11", Zones: []FeatureZone{
		site(FeatureCircus, 52, 32),
		icZone(FeatureCity, 25, 80, NorthFull, WestFull),
		icZone(FeatureRoad, 88, 46, EastMid),
		icZone(FeatureRoad, 50, 5, SouthMid),
		icZone(FeatureField, 88, 66, EastNorth),
		icZone(FeatureField, 84, 16, EastSouth, SouthEast),
		icZone(FeatureField, 22, 8, SouthWest),
	}},
}

var btTiles = tileSet(btTileList)

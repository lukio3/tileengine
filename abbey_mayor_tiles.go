package tileengine

// The abbey and mayor expansion's 12 land tiles, one of each, and the town
// hall, which is never in the draw pile. Their sides and features follow a
// physical set, read tile by tile; the art itself is not part of this
// package.
//
// On am-2 and am-4 a city runs from the north side over a bridge, across a
// second city that runs from west to east below it. The strips of field in
// between touch no side, but do touch both cities. On am-11 the road goes
// through a tunnel under the city, so it is one road.
var amTileList = []Tile{
	{ID: "am-1", Zones: []FeatureZone{ // monastery at a crossroads
		cloister(48, 52),
		icZone(FeatureRoad, 50, 90, NorthMid),
		icZone(FeatureRoad, 90, 48, EastMid),
		icZone(FeatureRoad, 50, 10, SouthMid),
		icZone(FeatureRoad, 10, 50, WestMid),
		icZone(FeatureField, 16, 82, NorthWest, WestNorth),
		icZone(FeatureField, 82, 80, NorthEast, EastNorth),
		icZone(FeatureField, 84, 18, EastSouth, SouthEast),
		icZone(FeatureField, 18, 18, SouthWest, WestSouth),
	}},
	{ID: "am-2", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 72, 94, NorthFull, SouthFull), BonusShield, 50, 88),
		icZone(FeatureCity, 14, 50, WestFull, EastFull),
		tbCentre(icZone(FeatureField, 26, 72)),
		tbCentre(icZone(FeatureField, 74, 24)),
	}},
	{ID: "am-3", Zones: []FeatureZone{ // city on every side, with two shields
		icMark(icZone(FeatureCity, 62, 30, NorthFull, EastFull, SouthFull, WestFull), BonusTwoShields, 12, 52),
	}},
	{ID: "am-4", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 72, 94, NorthFull), BonusShield, 50, 88),
		icZone(FeatureCity, 14, 50, WestFull, EastFull),
		tbCentre(icZone(FeatureField, 26, 72)),
		tbCentre(icZone(FeatureField, 74, 8, SouthFull)),
	}},
	{ID: "am-5", Zones: []FeatureZone{ // city in the north, a road from its gate to the west
		icZone(FeatureCity, 50, 92, NorthFull),
		icZone(FeatureRoad, 36, 42, WestMid),
		icZone(FeatureField, 14, 72, WestNorth),
		icZone(FeatureField, 82, 24, EastFull, SouthFull, WestSouth),
	}},
	{ID: "am-6", Zones: []FeatureZone{ // two cities, each with a road from its gate
		icZone(FeatureCity, 40, 92, NorthFull),
		icZone(FeatureCity, 92, 42, EastFull),
		icZone(FeatureRoad, 20, 50, WestMid),
		icZone(FeatureRoad, 52, 26, SouthMid),
		icZone(FeatureField, 9, 72, WestNorth),
		tbCentre(icZone(FeatureField, 18, 18, WestSouth, SouthWest)),
		icZone(FeatureField, 74, 14, SouthEast),
	}},
	{ID: "am-7", Zones: []FeatureZone{ // a road from the south ends at a village
		icZone(FeatureRoad, 46, 26, SouthMid),
		icZone(FeatureField, 80, 62, NorthFull, EastFull, SouthWest, SouthEast, WestFull),
	}},
	{ID: "am-8", Zones: []FeatureZone{ // city in the west, a field on each other side
		icMark(icZone(FeatureCity, 50, 50, WestFull), BonusShield, 12, 50),
		icZone(FeatureField, 50, 92, NorthFull),
		icZone(FeatureField, 94, 50, EastFull),
		icZone(FeatureField, 50, 8, SouthFull),
	}},
	{ID: "am-9", Zones: []FeatureZone{ // the road runs along the city wall, so it parts the field above it
		icZone(FeatureCity, 50, 88, NorthFull),
		icZone(FeatureRoad, 48, 44, EastMid, SouthMid),
		icZone(FeatureField, 18, 36, WestFull, SouthWest),
		icZone(FeatureField, 88, 68, EastNorth),
		icZone(FeatureField, 78, 20, SouthEast, EastSouth),
	}},
	{ID: "am-10", Zones: []FeatureZone{ // the other way round
		icZone(FeatureCity, 50, 88, NorthFull),
		icZone(FeatureRoad, 52, 48, WestMid, SouthMid),
		icZone(FeatureField, 82, 36, EastFull, SouthEast),
		icZone(FeatureField, 12, 68, WestNorth),
		icZone(FeatureField, 22, 20, SouthWest, WestSouth),
	}},
	{ID: "am-11", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 78, 50, WestFull, EastFull), BonusShield, 12, 52),
		icZone(FeatureRoad, 50, 84, NorthMid, SouthMid),
		icZone(FeatureField, 22, 90, NorthWest),
		icZone(FeatureField, 80, 90, NorthEast),
		icZone(FeatureField, 28, 10, SouthWest, SouthEast),
	}},
	{ID: "am-12", Zones: []FeatureZone{ // three roads meet at a roundabout
		icZone(FeatureRoad, 48, 86, NorthMid),
		icZone(FeatureRoad, 50, 16, SouthMid),
		icZone(FeatureRoad, 14, 50, WestMid),
		icZone(FeatureField, 84, 50, NorthEast, EastFull, SouthEast),
		icZone(FeatureField, 16, 82, NorthWest, WestNorth),
		icZone(FeatureField, 18, 18, SouthWest, WestSouth),
	}},
	{ID: TownHallTileID, Count: -1, Zones: []FeatureZone{
		icZone(FeatureTownHall, 50, 50, NorthFull, EastFull, SouthFull, WestFull),
	}},
}

var amTiles = tileSet(amTileList)

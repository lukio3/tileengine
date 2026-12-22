package tileengine

// The traders and builders expansion's 24 tiles, one of each. 20 have a
// city with goods in it: 9 wine, 6 grain and 5 cloth. Their sides and
// features follow a physical set, read tile by tile; the art itself is not
// part of this package.
//
// On a tile with two or three cities, the goods are in the first zone's
// city. A field with the centre flag touches every city on its tile, either
// because it is closed in between them, or because a long wall runs along it
// without sharing a corner of the tile.

// tileSet makes a catalog of tiles, keyed by ID: one of each, unless its
// Count says otherwise.
func tileSet(list []Tile) map[string]Tile {
	tiles := make(map[string]Tile, len(list))
	for _, t := range list {
		if t.Count == 0 {
			t.Count = 1
		}
		tiles[t.ID] = t
	}
	return tiles
}

// tbCentre marks a field that touches every city on its tile.
func tbCentre(z FeatureZone) FeatureZone {
	z.Center = true
	return z
}

var tbTileList = []Tile{
	{ID: "tb-wine-1", Zones: []FeatureZone{ // city across east and south, a road to its gates from north and west
		icMark(icZone(FeatureCity, 70, 28, EastFull, SouthFull), BonusWine, 88, 12),
		icZone(FeatureRoad, 48, 82, NorthMid),
		icZone(FeatureRoad, 16, 50, WestMid),
		tbCentre(icZone(FeatureField, 20, 80, NorthWest, WestNorth)),
		icZone(FeatureField, 75, 90, NorthEast),
		icZone(FeatureField, 8, 25, WestSouth),
	}},
	{ID: "tb-wine-2", Zones: []FeatureZone{ // two cities across the corners, a field closed in between them
		icMark(icZone(FeatureCity, 75, 25, EastFull, SouthFull), BonusWine, 88, 12),
		icZone(FeatureCity, 25, 75, NorthFull, WestFull),
		tbCentre(icZone(FeatureField, 50, 50)),
	}},
	{ID: "tb-wine-3", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 65, 65, NorthFull, EastFull), BonusWine, 86, 86),
		icZone(FeatureField, 22, 25, SouthFull, WestFull),
	}},
	{ID: "tb-wine-4", Zones: []FeatureZone{ // city from west to east, a second one north of it
		icMark(icZone(FeatureCity, 40, 45, WestFull, EastFull), BonusWine, 80, 45),
		icZone(FeatureCity, 50, 93, NorthFull),
		tbCentre(icZone(FeatureField, 50, 76)),
		icZone(FeatureField, 50, 10, SouthFull),
	}},
	{ID: "tb-wine-5", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 50, 60, NorthFull, WestFull, EastFull), BonusWine, 15, 85),
		icZone(FeatureRoad, 50, 14, SouthMid),
		icZone(FeatureField, 28, 10, SouthWest),
		icZone(FeatureField, 72, 10, SouthEast),
	}},
	{ID: "tb-wine-6", Zones: []FeatureZone{ // city across north and west, fields to the south and beside the east road
		icMark(icZone(FeatureCity, 40, 58, NorthFull, WestFull), BonusWine, 14, 86),
		icZone(FeatureRoad, 88, 50, EastMid),
		icZone(FeatureField, 92, 72, EastNorth),
		tbCentre(icZone(FeatureField, 92, 28, EastSouth)),
		icZone(FeatureField, 50, 10, SouthFull),
	}},
	{ID: "tb-wine-7", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 50, 60, NorthFull, SouthFull), BonusWine, 50, 22),
		icZone(FeatureField, 10, 50, WestFull),
		icZone(FeatureField, 90, 50, EastFull),
	}},
	{ID: "tb-wine-8", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 50, 45, NorthFull, SouthFull), BonusWine, 50, 82),
		icZone(FeatureRoad, 14, 50, WestMid),
		icZone(FeatureRoad, 86, 50, EastMid),
		icZone(FeatureField, 9, 70, WestNorth),
		icZone(FeatureField, 9, 30, WestSouth),
		icZone(FeatureField, 91, 70, EastNorth),
		icZone(FeatureField, 91, 30, EastSouth),
	}},
	{ID: "tb-wine-9", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 52, 45, NorthFull, SouthFull), BonusWine, 52, 82),
		icZone(FeatureRoad, 14, 50, WestMid),
		icZone(FeatureField, 9, 70, WestNorth),
		icZone(FeatureField, 9, 30, WestSouth),
		icZone(FeatureField, 91, 50, EastFull),
	}},

	{ID: "tb-grain-1", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 35, 38, WestFull, SouthFull), BonusGrain, 14, 14),
		icZone(FeatureField, 78, 75, NorthFull, EastFull),
	}},
	{ID: "tb-grain-2", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 55, 55, WestFull, EastFull), BonusGrain, 18, 55),
		icZone(FeatureRoad, 50, 14, SouthMid),
		icZone(FeatureField, 50, 91, NorthFull),
		icZone(FeatureField, 28, 10, SouthWest),
		icZone(FeatureField, 72, 10, SouthEast),
	}},
	{ID: "tb-grain-3", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 35, 38, WestFull, SouthFull), BonusGrain, 14, 14),
		icZone(FeatureRoad, 80, 53, EastMid),
		icZone(FeatureField, 68, 82, NorthFull, EastNorth),
		icZone(FeatureField, 88, 28, EastSouth),
	}},
	{ID: "tb-grain-4", Zones: []FeatureZone{ // two cities, a road from the north to the gate of the first
		icMark(icZone(FeatureCity, 35, 35, WestFull, SouthFull), BonusGrain, 14, 14),
		icZone(FeatureCity, 94, 50, EastFull),
		icZone(FeatureRoad, 50, 78, NorthMid),
		icZone(FeatureField, 27, 90, NorthWest),
		tbCentre(icZone(FeatureField, 75, 70, NorthEast)),
	}},
	{ID: "tb-grain-5", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 50, 60, NorthFull, WestFull, EastFull), BonusGrain, 15, 85),
		icZone(FeatureField, 50, 10, SouthFull),
	}},
	{ID: "tb-grain-6", Zones: []FeatureZone{ // city across east and south, fields to the west and beside the north road
		icMark(icZone(FeatureCity, 60, 40, EastFull, SouthFull), BonusGrain, 86, 14),
		icZone(FeatureRoad, 50, 86, NorthMid),
		tbCentre(icZone(FeatureField, 28, 90, NorthWest)),
		icZone(FeatureField, 72, 90, NorthEast),
		icZone(FeatureField, 8, 50, WestFull),
	}},

	{ID: "tb-cloth-1", Zones: []FeatureZone{ // city across east and south, its wall reaching the opposite corner
		icMark(icZone(FeatureCity, 60, 40, EastFull, SouthFull), BonusCloth, 86, 14),
		icZone(FeatureRoad, 50, 86, NorthMid),
		icZone(FeatureRoad, 14, 50, WestMid),
		tbCentre(icZone(FeatureField, 30, 91, NorthWest)),
		icZone(FeatureField, 72, 90, NorthEast),
		tbCentre(icZone(FeatureField, 8, 70, WestNorth)),
		icZone(FeatureField, 9, 28, WestSouth),
	}},
	{ID: "tb-cloth-2", Zones: []FeatureZone{ // three cities round a field
		icMark(icZone(FeatureCity, 30, 70, NorthFull, WestFull), BonusCloth, 14, 86),
		icZone(FeatureCity, 94, 45, EastFull),
		icZone(FeatureCity, 45, 6, SouthFull),
		tbCentre(icZone(FeatureField, 62, 36)),
	}},
	{ID: "tb-cloth-3", Zones: []FeatureZone{ // city from west to east, a second one south of it
		icMark(icZone(FeatureCity, 60, 58, WestFull, EastFull), BonusCloth, 18, 58),
		icZone(FeatureCity, 50, 6, SouthFull),
		tbCentre(icZone(FeatureField, 50, 25)),
		icZone(FeatureField, 50, 91, NorthFull),
	}},
	{ID: "tb-cloth-4", Zones: []FeatureZone{
		icMark(icZone(FeatureCity, 35, 38, WestFull, SouthFull), BonusCloth, 14, 14),
		icZone(FeatureRoad, 48, 80, NorthMid),
		icZone(FeatureField, 26, 88, NorthWest),
		icZone(FeatureField, 80, 72, NorthEast, EastFull),
	}},
	{ID: "tb-cloth-5", Zones: []FeatureZone{ // two cities, a road from the east to the gate of the first
		icMark(icZone(FeatureCity, 35, 68, NorthFull, WestFull), BonusCloth, 14, 86),
		icZone(FeatureCity, 50, 6, SouthFull),
		icZone(FeatureRoad, 78, 50, EastMid),
		icZone(FeatureField, 90, 75, EastNorth),
		tbCentre(icZone(FeatureField, 70, 26, EastSouth)),
	}},

	{ID: "tb-plain-1", Zones: []FeatureZone{ // the south road crosses the other on a bridge and ends at a house
		icZone(FeatureCity, 7, 50, WestFull),
		icZone(FeatureRoad, 78, 48, EastMid),
		icZone(FeatureRoad, 50, 22, SouthMid),
		icZone(FeatureField, 65, 80, NorthFull, EastNorth),
		icZone(FeatureField, 80, 22, EastSouth, SouthEast),
		icZone(FeatureField, 26, 14, SouthWest),
	}},
	{ID: "tb-plain-2", Zones: []FeatureZone{ // monastery where three roads end
		{Type: FeatureMonastery, Edges: []EdgeSegment{}, Center: true, X: 50, Y: 58},
		icZone(FeatureRoad, 16, 50, WestMid),
		icZone(FeatureRoad, 50, 18, SouthMid),
		icZone(FeatureRoad, 84, 50, EastMid),
		icZone(FeatureField, 50, 88, NorthFull, WestNorth, EastNorth),
		icZone(FeatureField, 80, 18, SouthEast, EastSouth),
		icZone(FeatureField, 20, 18, SouthWest, WestSouth),
	}},
	{ID: "tb-plain-3", Zones: []FeatureZone{ // two roads crossing on a bridge
		icZone(FeatureRoad, 50, 82, NorthMid, SouthMid),
		icZone(FeatureRoad, 18, 50, WestMid, EastMid),
		icZone(FeatureField, 20, 82, NorthWest, WestNorth),
		icZone(FeatureField, 80, 82, NorthEast, EastNorth),
		icZone(FeatureField, 80, 18, SouthEast, EastSouth),
		icZone(FeatureField, 20, 18, SouthWest, WestSouth),
	}},
	{ID: "tb-plain-4", Zones: []FeatureZone{ // road from the south to the gate of the city in the east
		icZone(FeatureCity, 93, 50, EastFull),
		icZone(FeatureRoad, 55, 38, SouthMid),
		icZone(FeatureField, 76, 14, SouthEast),
		icZone(FeatureField, 28, 70, NorthFull, WestFull, SouthWest),
	}},
}

var tbTiles = tileSet(tbTileList)

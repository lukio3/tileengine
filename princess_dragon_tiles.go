package tileengine

// The princess and dragon expansion's 30 tiles, one of each: 6 volcano
// tiles, 12 dragon tiles, 6 princess tiles and 6 magic portal tiles. Each
// carries exactly one symbol. Their sides and features follow a physical
// set, read tile by tile; the art itself is not part of this package.
//
// Two layouts are special. pd-dragon-8 is a tunnel: the road passes under
// the city and is one road, while the fields on either side of it stay
// apart. pd-dragon-3 has a monastery inside its city: a meeple may claim
// the city or the monastery, and the monastery scores on its own, when the
// eight tiles around it are down, whether or not the city is finished.

// pdTile is one tile of the expansion with the symbol it carries.
type pdTile struct {
	tile   Tile
	symbol TileSymbol
}

func pdZone(t Feature, x, y float64, edges ...EdgeSegment) FeatureZone {
	if edges == nil {
		edges = []EdgeSegment{}
	}
	return FeatureZone{Type: t, Edges: edges, X: x, Y: y}
}

func pdShield(z FeatureZone, x, y float64) FeatureZone {
	z.Bonus = &ZoneBonus{Type: BonusShield, X: x, Y: y}
	return z
}

func pdCentre(z FeatureZone) FeatureZone {
	z.Center = true
	return z
}

// pdCityCapWest is a city on the west side and a field around it.
func pdCityCapWest() []FeatureZone {
	return []FeatureZone{
		pdZone(FeatureCity, 15, 50, WestFull),
		pdZone(FeatureField, 65, 50, NorthFull, EastFull, SouthFull),
	}
}

// pdCityCapNorthRoadEastSouth is a city on the north side and a road
// bending from east to south.
func pdCityCapNorthRoadEastSouth() []FeatureZone {
	return []FeatureZone{
		pdZone(FeatureCity, 50, 88, NorthFull),
		pdZone(FeatureRoad, 70, 30, EastMid, SouthMid),
		pdZone(FeatureField, 90, 10, EastSouth, SouthEast),
		pdZone(FeatureField, 30, 50, WestFull, EastNorth, SouthWest),
	}
}

// pdThreeRoadsEnd is three roads, from north, west and south, that end
// where they meet; the east side is field.
func pdThreeRoadsEnd() []FeatureZone {
	return []FeatureZone{
		pdZone(FeatureRoad, 50, 80, NorthMid),
		pdZone(FeatureRoad, 20, 50, WestMid),
		pdZone(FeatureRoad, 50, 20, SouthMid),
		pdZone(FeatureField, 80, 50, NorthEast, EastFull, SouthEast),
		pdZone(FeatureField, 15, 85, NorthWest, WestNorth),
		pdZone(FeatureField, 15, 15, WestSouth, SouthWest),
	}
}

var pdTileList = []pdTile{
	// Volcano tiles.
	{Tile{ID: "pd-volcano-1", Zones: pdCityCapWest()}, SymbolVolcano},
	{Tile{ID: "pd-volcano-2", Zones: []FeatureZone{ // road bending north to east
		pdZone(FeatureRoad, 70, 70, NorthMid, EastMid),
		pdZone(FeatureField, 35, 35, NorthWest, WestFull, SouthFull, EastSouth),
		pdZone(FeatureField, 88, 88, NorthEast, EastNorth),
	}}, SymbolVolcano},
	{Tile{ID: "pd-volcano-3", Zones: []FeatureZone{ // two separate cities, north and west
		pdZone(FeatureCity, 50, 88, NorthFull),
		pdZone(FeatureCity, 10, 50, WestFull),
		pdZone(FeatureField, 65, 35, EastFull, SouthFull),
	}}, SymbolVolcano},
	{Tile{ID: "pd-volcano-4", Zones: []FeatureZone{ // field only
		pdZone(FeatureField, 50, 50, NorthFull, EastFull, SouthFull, WestFull),
	}}, SymbolVolcano},
	{Tile{ID: "pd-volcano-5", Zones: []FeatureZone{ // a road from the west that ends
		pdZone(FeatureRoad, 25, 50, WestMid),
		pdZone(FeatureField, 60, 75, NorthFull, EastFull, SouthFull, WestNorth, WestSouth),
	}}, SymbolVolcano},
	{Tile{ID: "pd-volcano-6", Zones: []FeatureZone{ // straight road west to east
		pdZone(FeatureRoad, 50, 40, WestMid, EastMid),
		pdZone(FeatureField, 50, 80, NorthFull, WestNorth, EastNorth),
		pdZone(FeatureField, 50, 15, SouthFull, WestSouth, EastSouth),
	}}, SymbolVolcano},

	// Dragon tiles.
	{Tile{ID: "pd-dragon-1", Zones: pdCityCapWest()}, SymbolDragon},
	{Tile{ID: "pd-dragon-2", Zones: []FeatureZone{ // city from north to south, with a shield
		pdShield(pdZone(FeatureCity, 50, 50, NorthFull, SouthFull), 50, 20),
		pdZone(FeatureField, 10, 50, WestFull),
		pdZone(FeatureField, 90, 50, EastFull),
	}}, SymbolDragon},
	{Tile{ID: "pd-dragon-3", Zones: []FeatureZone{ // city on three sides with a monastery inside
		pdZone(FeatureCity, 20, 80, NorthFull, WestFull, SouthFull),
		pdCentre(pdZone(FeatureMonastery, 45, 40)),
		pdZone(FeatureField, 88, 50, EastFull),
	}}, SymbolDragon},
	{Tile{ID: "pd-dragon-4", Zones: []FeatureZone{ // city across the east and south sides
		pdZone(FeatureCity, 75, 25, EastFull, SouthFull),
		pdZone(FeatureField, 30, 70, NorthFull, WestFull),
	}}, SymbolDragon},
	{Tile{ID: "pd-dragon-5", Zones: []FeatureZone{ // road bending west to north
		pdZone(FeatureRoad, 35, 65, WestMid, NorthMid),
		pdZone(FeatureField, 12, 88, NorthWest, WestNorth),
		pdZone(FeatureField, 65, 35, NorthEast, EastFull, SouthFull, WestSouth),
	}}, SymbolDragon},
	{Tile{ID: "pd-dragon-6", Zones: []FeatureZone{ // city on the north side, road bending west to south
		pdZone(FeatureCity, 50, 88, NorthFull),
		pdZone(FeatureRoad, 35, 35, WestMid, SouthMid),
		pdZone(FeatureField, 12, 12, WestSouth, SouthWest),
		pdZone(FeatureField, 65, 55, WestNorth, EastFull, SouthEast),
	}}, SymbolDragon},
	{Tile{ID: "pd-dragon-7", Zones: pdThreeRoadsEnd()}, SymbolDragon},
	{Tile{ID: "pd-dragon-8", Zones: []FeatureZone{ // the tunnel: city north to south, road west to east beneath it
		pdZone(FeatureCity, 50, 80, NorthFull, SouthFull),
		pdZone(FeatureRoad, 15, 50, WestMid, EastMid),
		pdZone(FeatureField, 10, 80, WestNorth),
		pdZone(FeatureField, 10, 20, WestSouth),
		pdZone(FeatureField, 90, 80, EastNorth),
		pdZone(FeatureField, 90, 20, EastSouth),
	}}, SymbolDragon},
	{Tile{ID: "pd-dragon-9", Zones: []FeatureZone{ // straight road north to south
		pdZone(FeatureRoad, 50, 50, NorthMid, SouthMid),
		pdZone(FeatureField, 20, 50, NorthWest, WestFull, SouthWest),
		pdZone(FeatureField, 80, 50, NorthEast, EastFull, SouthEast),
	}}, SymbolDragon},
	{Tile{ID: "pd-dragon-10", Zones: pdCityCapNorthRoadEastSouth()}, SymbolDragon},
	{Tile{ID: "pd-dragon-11", Zones: pdThreeRoadsEnd()}, SymbolDragon},
	{Tile{ID: "pd-dragon-12", Zones: []FeatureZone{ // road bending west to south
		pdZone(FeatureRoad, 35, 35, WestMid, SouthMid),
		pdZone(FeatureField, 12, 12, WestSouth, SouthWest),
		pdZone(FeatureField, 65, 65, NorthFull, EastFull, WestNorth, SouthEast),
	}}, SymbolDragon},

	// Princess tiles. The princess stands in each tile's first zone, a city.
	{Tile{ID: "pd-princess-1", Zones: []FeatureZone{ // city across the west and south sides
		pdZone(FeatureCity, 25, 25, WestFull, SouthFull),
		pdZone(FeatureField, 75, 75, NorthFull, EastFull),
	}}, SymbolPrincess},
	{Tile{ID: "pd-princess-2", Zones: []FeatureZone{ // two cities, split by a field
		pdZone(FeatureCity, 30, 80, NorthFull),
		pdShield(pdZone(FeatureCity, 80, 20, EastFull, SouthFull), 85, 15),
		// one field: from the west side in between the cities, touching both
		pdCentre(pdZone(FeatureField, 35, 45, WestFull)),
	}}, SymbolPrincess},
	{Tile{ID: "pd-princess-3", Zones: []FeatureZone{ // city on three sides
		pdZone(FeatureCity, 65, 50, NorthFull, EastFull, SouthFull),
		pdZone(FeatureField, 10, 50, WestFull),
	}}, SymbolPrincess},
	{Tile{ID: "pd-princess-4", Zones: []FeatureZone{ // city across the north and west sides
		pdZone(FeatureCity, 35, 65, NorthFull, WestFull),
		pdZone(FeatureField, 80, 20, EastFull, SouthFull),
	}}, SymbolPrincess},
	{Tile{ID: "pd-princess-5", Zones: []FeatureZone{ // city across east and south, road bending north to west
		pdZone(FeatureCity, 80, 20, EastFull, SouthFull),
		pdZone(FeatureRoad, 30, 70, NorthMid, WestMid),
		pdZone(FeatureField, 10, 90, NorthWest, WestNorth),
		pdZone(FeatureField, 45, 45, NorthEast, WestSouth),
	}}, SymbolPrincess},
	{Tile{ID: "pd-princess-6", Zones: []FeatureZone{ // city on the south side, three roads ending where they meet
		pdZone(FeatureCity, 50, 10, SouthFull),
		pdZone(FeatureRoad, 50, 80, NorthMid),
		pdZone(FeatureRoad, 20, 50, WestMid),
		pdZone(FeatureRoad, 80, 50, EastMid),
		pdZone(FeatureField, 15, 85, NorthWest, WestNorth),
		pdZone(FeatureField, 85, 85, NorthEast, EastNorth),
		pdZone(FeatureField, 50, 35, WestSouth, EastSouth),
	}}, SymbolPrincess},

	// Magic portal tiles.
	{Tile{ID: "pd-portal-1", Zones: []FeatureZone{ // city on the west side, road bending east to south
		pdZone(FeatureCity, 15, 50, WestFull),
		pdZone(FeatureRoad, 65, 35, EastMid, SouthMid),
		pdZone(FeatureField, 60, 75, NorthFull, EastNorth, SouthWest),
		pdZone(FeatureField, 85, 15, EastSouth, SouthEast),
	}}, SymbolPortal},
	{Tile{ID: "pd-portal-2", Zones: []FeatureZone{ // city across west and south, road bending north to east
		pdZone(FeatureCity, 25, 25, WestFull, SouthFull),
		pdZone(FeatureRoad, 65, 65, NorthMid, EastMid),
		pdZone(FeatureField, 50, 50, NorthWest, EastSouth),
		pdZone(FeatureField, 85, 85, NorthEast, EastNorth),
	}}, SymbolPortal},
	{Tile{ID: "pd-portal-3", Zones: []FeatureZone{ // city on three sides with a shield
		pdShield(pdZone(FeatureCity, 50, 35, WestFull, SouthFull, EastFull), 80, 15),
		pdZone(FeatureField, 50, 88, NorthFull),
	}}, SymbolPortal},
	{Tile{ID: "pd-portal-4", Zones: []FeatureZone{ // two road bends, north to west and east to south
		pdZone(FeatureRoad, 30, 70, NorthMid, WestMid),
		pdZone(FeatureRoad, 70, 30, EastMid, SouthMid),
		pdZone(FeatureField, 10, 90, NorthWest, WestNorth),
		pdZone(FeatureField, 50, 50, NorthEast, EastNorth, WestSouth, SouthWest),
		pdZone(FeatureField, 90, 10, EastSouth, SouthEast),
	}}, SymbolPortal},
	{Tile{ID: "pd-portal-5", Zones: pdCityCapNorthRoadEastSouth()}, SymbolPortal},
	{Tile{ID: "pd-portal-6", Zones: []FeatureZone{ // three roads, from north, west and east, ending where they meet
		pdZone(FeatureRoad, 50, 80, NorthMid),
		pdZone(FeatureRoad, 20, 50, WestMid),
		pdZone(FeatureRoad, 80, 50, EastMid),
		pdZone(FeatureField, 15, 85, NorthWest, WestNorth),
		pdZone(FeatureField, 85, 85, NorthEast, EastNorth),
		pdZone(FeatureField, 50, 20, WestSouth, SouthFull, EastSouth),
	}}, SymbolPortal},
}

// pdTiles and pdSymbols are pdTileList as a catalog and a symbol table.
var pdTiles, pdSymbols = func() (map[string]Tile, map[string]TileSymbol) {
	tiles := make(map[string]Tile, len(pdTileList))
	symbols := make(map[string]TileSymbol, len(pdTileList))
	for _, t := range pdTileList {
		t.tile.Count = 1
		tiles[t.tile.ID] = t.tile
		symbols[t.tile.ID] = t.symbol
	}
	return tiles, symbols
}()

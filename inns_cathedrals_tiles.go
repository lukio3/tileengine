package tileengine

// The inns and cathedrals expansion's 18 tiles, one of each: 2 with a
// cathedral, 6 with an inn and 10 with neither. Their sides and features
// follow a physical set, read tile by tile; the art itself is not part of
// this package.
//
// An inn belongs to the roads beside its lake, so the marker is on those
// roads' zones and not on the tile: ic-inn-6 has three roads, and its inn is
// on two of them, at the same position.
//
// The village on ic-plain-9 has a short road to each city gate. Nothing can
// be claimed there, and all those roads do is keep the fields apart, so they
// are left out and the tile simply has four fields.

func icZone(t Feature, x, y float64, edges ...EdgeSegment) FeatureZone {
	if edges == nil {
		edges = []EdgeSegment{}
	}
	return FeatureZone{Type: t, Edges: edges, X: x, Y: y}
}

func icMark(z FeatureZone, bonus BonusType, x, y float64) FeatureZone {
	z.Bonus = &ZoneBonus{Type: bonus, X: x, Y: y}
	return z
}

// icCathedral is a city on all four sides with a cathedral in it.
func icCathedral() []FeatureZone {
	return []FeatureZone{
		icMark(icZone(FeatureCity, 80, 20, NorthFull, EastFull, SouthFull, WestFull), BonusCathedral, 45, 55),
	}
}

var icTileList = []Tile{
	// Cathedral tiles.
	{ID: "ic-cathedral-1", Zones: icCathedral()},
	{ID: "ic-cathedral-2", Zones: icCathedral()},

	// Inn tiles.
	{ID: "ic-inn-1", Zones: []FeatureZone{ // road bending west to south, the inn outside the bend
		icMark(icZone(FeatureRoad, 45, 48, WestMid, SouthMid), BonusInn, 70, 70),
		icZone(FeatureField, 80, 35, NorthFull, EastFull, WestNorth, SouthEast),
		icZone(FeatureField, 20, 20, WestSouth, SouthWest),
	}},
	{ID: "ic-inn-2", Zones: []FeatureZone{ // straight road west to east
		icMark(icZone(FeatureRoad, 50, 47, WestMid, EastMid), BonusInn, 45, 70),
		icZone(FeatureField, 85, 80, NorthFull, WestNorth, EastNorth),
		icZone(FeatureField, 50, 15, SouthFull, WestSouth, EastSouth),
	}},
	{ID: "ic-inn-3", Zones: []FeatureZone{ // city on the west side, road bending east to south
		icZone(FeatureCity, 12, 50, WestFull),
		icMark(icZone(FeatureRoad, 60, 45, EastMid, SouthMid), BonusInn, 60, 72),
		icZone(FeatureField, 40, 20, NorthFull, EastNorth, SouthWest),
		icZone(FeatureField, 85, 20, EastSouth, SouthEast),
	}},
	{ID: "ic-inn-4", Zones: []FeatureZone{ // city across north and east, road from the west ending at its gate
		icZone(FeatureCity, 70, 75, NorthFull, EastFull),
		icMark(icZone(FeatureRoad, 15, 50, WestMid), BonusInn, 30, 28),
		icZone(FeatureField, 12, 72, WestNorth),
		icZone(FeatureField, 55, 12, WestSouth, SouthFull),
	}},
	{ID: "ic-inn-5", Zones: []FeatureZone{ // city across east and south with a shield, road bending north to west
		icMark(icZone(FeatureCity, 65, 25, EastFull, SouthFull), BonusShield, 86, 15),
		icMark(icZone(FeatureRoad, 48, 60, NorthMid, WestMid), BonusInn, 32, 75),
		icZone(FeatureField, 12, 88, NorthWest, WestNorth),
		icZone(FeatureField, 75, 82, NorthEast, WestSouth),
	}},
	{ID: "ic-inn-6", Zones: []FeatureZone{ // three roads ending where they meet; the inn is on the west and east ones
		icMark(icZone(FeatureRoad, 18, 52, WestMid), BonusInn, 58, 75),
		icMark(icZone(FeatureRoad, 82, 52, EastMid), BonusInn, 58, 75),
		icZone(FeatureRoad, 55, 18, SouthMid),
		icZone(FeatureField, 20, 85, NorthFull, WestNorth, EastNorth),
		icZone(FeatureField, 20, 20, WestSouth, SouthWest),
		icZone(FeatureField, 85, 20, EastSouth, SouthEast),
	}},

	// The other tiles.
	{ID: "ic-plain-1", Zones: []FeatureZone{ // city across south and west with a shield, a separate city on the east side
		icMark(icZone(FeatureCity, 25, 40, SouthFull, WestFull), BonusShield, 15, 15),
		icZone(FeatureCity, 92, 50, EastFull),
		icZone(FeatureField, 62, 80, NorthFull),
	}},
	{ID: "ic-plain-2", Zones: []FeatureZone{ // two road bends, north to west and east to south
		icZone(FeatureRoad, 35, 68, NorthMid, WestMid),
		icZone(FeatureRoad, 68, 35, EastMid, SouthMid),
		icZone(FeatureField, 15, 85, NorthWest, WestNorth),
		icZone(FeatureField, 35, 30, NorthEast, EastNorth, WestSouth, SouthWest),
		icZone(FeatureField, 85, 15, EastSouth, SouthEast),
	}},
	{ID: "ic-plain-3", Zones: []FeatureZone{ // city across east and west with a shield, roads from north and south ending at its gates
		icMark(icZone(FeatureCity, 35, 45, EastFull, WestFull), BonusShield, 85, 53),
		icZone(FeatureRoad, 50, 85, NorthMid),
		icZone(FeatureRoad, 50, 12, SouthMid),
		icZone(FeatureField, 28, 90, NorthWest),
		icZone(FeatureField, 72, 90, NorthEast),
		icZone(FeatureField, 28, 10, SouthWest),
		icZone(FeatureField, 72, 10, SouthEast),
	}},
	{ID: "ic-plain-4", Zones: []FeatureZone{ // three separate cities, north, east and west
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureCity, 90, 50, EastFull),
		icZone(FeatureCity, 10, 50, WestFull),
		icZone(FeatureField, 45, 20, SouthFull),
	}},
	{ID: "ic-plain-5", Zones: []FeatureZone{ // four separate cities round a field that they close in
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureCity, 90, 50, EastFull),
		icZone(FeatureCity, 50, 10, SouthFull),
		icZone(FeatureCity, 10, 50, WestFull),
		{Type: FeatureField, Edges: []EdgeSegment{}, Center: true, X: 50, Y: 50},
	}},
	{ID: "ic-plain-6", Zones: []FeatureZone{ // city across north and west, road from the east ending at its gate
		icZone(FeatureCity, 28, 75, NorthFull, WestFull),
		icZone(FeatureRoad, 78, 50, EastMid),
		icZone(FeatureField, 85, 70, EastNorth),
		icZone(FeatureField, 50, 15, EastSouth, SouthFull),
	}},
	{ID: "ic-plain-7", Zones: []FeatureZone{ // city on the south side, reaching up to the north-west corner
		icZone(FeatureCity, 35, 30, SouthFull),
		icZone(FeatureField, 6, 50, WestFull),
		icZone(FeatureField, 75, 65, NorthFull, EastFull),
	}},
	{ID: "ic-plain-8", Zones: []FeatureZone{ // city on the south side, road from the north ending at its gate
		icZone(FeatureCity, 50, 10, SouthFull),
		icZone(FeatureRoad, 52, 65, NorthMid),
		icZone(FeatureField, 18, 60, WestFull, NorthWest),
		icZone(FeatureField, 82, 60, NorthEast, EastFull),
	}},
	{ID: "ic-plain-9", Zones: []FeatureZone{ // separate cities east and west, roads from north and south ending at a village
		icZone(FeatureCity, 90, 50, EastFull),
		icZone(FeatureCity, 10, 50, WestFull),
		icZone(FeatureRoad, 50, 85, NorthMid),
		icZone(FeatureRoad, 50, 15, SouthMid),
		icZone(FeatureField, 34, 82, NorthWest),
		icZone(FeatureField, 66, 82, NorthEast),
		icZone(FeatureField, 34, 18, SouthWest),
		icZone(FeatureField, 66, 18, SouthEast),
	}},
	{ID: "ic-plain-10", Zones: []FeatureZone{ // monastery, with roads from west and east ending at it
		{Type: FeatureMonastery, Edges: []EdgeSegment{}, Center: true, X: 50, Y: 50},
		icZone(FeatureRoad, 12, 45, WestMid),
		icZone(FeatureRoad, 88, 52, EastMid),
		icZone(FeatureField, 50, 88, NorthFull, WestNorth, EastNorth),
		icZone(FeatureField, 50, 12, SouthFull, WestSouth, EastSouth),
	}},
}

// icTiles is icTileList as a catalog.
var icTiles = func() map[string]Tile {
	tiles := make(map[string]Tile, len(icTileList))
	for _, t := range icTileList {
		t.Count = 1
		tiles[t.ID] = t
	}
	return tiles
}()

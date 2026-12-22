package tileengine

// The siege and defense expansion's 18 land tiles, and the fortress with a
// spring and a lake that stand on the board from the start. The sides and
// features of 12 of the land tiles follow a physical set, read tile by tile;
// the other 6 are this package's own. The art itself is not part of this
// package.
var sdTileList = []Tile{
	{ID: "sd-01", Zones: []FeatureZone{ // city on every side
		icZone(FeatureCity, 28, 72, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "sd-02", Zones: []FeatureZone{ // a big city with a shield
		icMark(icZone(FeatureCity, 30, 80, NorthFull, WestFull), BonusShield, 12, 88),
		icZone(FeatureField, 34, 20, EastFull, SouthFull),
	}},
	{ID: "sd-03", Zones: []FeatureZone{ // two cities, gate to gate
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureCity, 50, 10, SouthFull),
		icZone(FeatureField, 12, 50, WestFull),
		icZone(FeatureField, 88, 50, EastFull),
	}},
	{ID: "sd-04", Zones: []FeatureZone{ // city in the north
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureField, 20, 28, EastFull, SouthFull, WestFull),
	}},
	{ID: "sd-05", Zones: []FeatureZone{ // city in the east
		icZone(FeatureCity, 72, 58, EastFull),
		icZone(FeatureField, 50, 93, NorthFull),
		icZone(FeatureField, 14, 34, SouthFull, WestFull),
	}},
	{ID: "sd-06", Zones: []FeatureZone{ // nothing but field
		icZone(FeatureField, 24, 24, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "sd-07", Zones: []FeatureZone{ // two roads end here
		icZone(FeatureRoad, 12, 50, WestMid),
		icZone(FeatureRoad, 50, 12, SouthMid),
		icZone(FeatureField, 78, 78, WestNorth, NorthFull, EastFull, SouthEast),
		icZone(FeatureField, 16, 16, SouthWest, WestSouth),
	}},
	{ID: "sd-08", Zones: []FeatureZone{ // monastery
		cloister(32, 62),
		icZone(FeatureField, 26, 16, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "sd-09", Zones: []FeatureZone{ // two roads end here
		icZone(FeatureRoad, 48, 88, NorthMid),
		icZone(FeatureRoad, 50, 12, SouthMid),
		icZone(FeatureField, 14, 50, NorthWest, WestFull, SouthWest),
		icZone(FeatureField, 88, 50, NorthEast, EastFull, SouthEast),
	}},
	{ID: "sd-10", Zones: []FeatureZone{ // a road ends here, and another bends in the corner
		icZone(FeatureRoad, 10, 50, WestMid),
		icZone(FeatureRoad, 72, 30, EastMid, SouthMid),
		icZone(FeatureField, 26, 20, WestNorth, NorthFull, EastNorth, SouthWest, WestSouth),
		icZone(FeatureField, 88, 12, EastSouth, SouthEast),
	}},
	{ID: "sd-11", Zones: []FeatureZone{ // one road that goes round and out to every side
		icZone(FeatureRoad, 50, 80, NorthMid, EastMid, SouthMid, WestMid),
		icZone(FeatureField, 14, 86, NorthWest, WestNorth),
		icZone(FeatureField, 86, 86, NorthEast, EastNorth),
		icZone(FeatureField, 86, 14, EastSouth, SouthEast),
		icZone(FeatureField, 14, 14, SouthWest, WestSouth),
	}},
	{ID: "sd-12", Zones: []FeatureZone{ // a road ends here, and another bends in the corner
		icZone(FeatureRoad, 9, 50, WestMid),
		icZone(FeatureRoad, 60, 66, NorthMid, EastMid),
		icZone(FeatureField, 86, 84, NorthEast, EastNorth),
		icZone(FeatureField, 78, 18, NorthWest, WestNorth, EastSouth, SouthFull, WestSouth),
	}},
	{ID: "sd-13", Zones: []FeatureZone{ // a monastery with one road round it, out to every side
		cloister(50, 52),
		icZone(FeatureRoad, 50, 86, NorthMid, EastMid, SouthMid, WestMid),
		icZone(FeatureField, 14, 86, NorthWest, WestNorth),
		icZone(FeatureField, 86, 86, NorthEast, EastNorth),
		icZone(FeatureField, 86, 14, EastSouth, SouthEast),
		icZone(FeatureField, 14, 14, SouthWest, WestSouth),
	}},
	{ID: "sd-14", Zones: []FeatureZone{ // a road crosses a city on a bridge
		icZone(FeatureCity, 82, 50, WestFull, EastFull),
		icZone(FeatureRoad, 50, 52, NorthMid, SouthMid),
		icZone(FeatureField, 26, 93, NorthWest),
		icZone(FeatureField, 74, 93, NorthEast),
		icZone(FeatureField, 26, 7, SouthWest),
		icZone(FeatureField, 74, 7, SouthEast),
	}},
	{ID: "sd-15", Zones: []FeatureZone{ // a monastery, and a road in the corner
		cloister(38, 62),
		icZone(FeatureRoad, 70, 30, EastMid, SouthMid),
		icZone(FeatureField, 14, 20, WestFull, NorthFull, EastNorth, SouthWest),
		icZone(FeatureField, 88, 12, EastSouth, SouthEast),
	}},
	{ID: "sd-16", Zones: []FeatureZone{ // three roads end here, below a city
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureRoad, 12, 50, WestMid),
		icZone(FeatureRoad, 88, 50, EastMid),
		icZone(FeatureRoad, 50, 12, SouthMid),
		icZone(FeatureField, 84, 68, WestNorth, EastNorth),
		icZone(FeatureField, 84, 16, EastSouth, SouthEast),
		icZone(FeatureField, 16, 16, SouthWest, WestSouth),
	}},
	{ID: "sd-17", Zones: []FeatureZone{ // a bend below a city
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureRoad, 60, 38, EastMid, SouthMid),
		icZone(FeatureField, 16, 40, WestFull, SouthWest, EastNorth),
		icZone(FeatureField, 86, 14, EastSouth, SouthEast),
	}},
	{ID: "sd-18", Zones: []FeatureZone{ // city on three sides, a road from its gate
		icZone(FeatureCity, 50, 68, NorthFull, EastFull, WestFull),
		icZone(FeatureRoad, 50, 12, SouthMid),
		icZone(FeatureField, 26, 7, SouthWest),
		icZone(FeatureField, 74, 7, SouthEast),
	}},
}

// sdMarks says who the besiegers on each tile march against.
var sdMarks = map[string][]TileMark{
	"sd-01": siegeMark(68, 30, SymbolSiegeCity),
	"sd-02": siegeMark(66, 34, SymbolSiegeMonastery),
	"sd-03": siegeMark(50, 50, SymbolSiegeRoad),
	"sd-04": siegeMark(66, 44, SymbolSiegeCity),
	"sd-05": siegeMark(44, 42, SymbolSiegeAny),
	"sd-06": siegeMark(56, 58, SymbolSiegeCity, SymbolSiegeRoad),
	"sd-07": siegeMark(52, 48, SymbolSiegeRoad),
	"sd-08": siegeMark(76, 40, SymbolSiegeMonastery),
	"sd-09": siegeMark(50, 52, SymbolSiegeCity),
	"sd-10": siegeMark(42, 60, SymbolSiegeMonastery),
	"sd-11": siegeMark(50, 50, SymbolSiegeAny),
	"sd-12": siegeMark(44, 36, SymbolSiegeRoad, SymbolSiegeMonastery),
	"sd-13": siegeMark(78, 78, SymbolSiegeRoad),
	"sd-14": siegeMark(20, 50, SymbolSiegeAny),
	"sd-15": siegeMark(16, 88, SymbolSiegeMonastery, SymbolSiegeCity),
	"sd-16": siegeMark(50, 48, SymbolSiegeCity),
	"sd-17": siegeMark(26, 16, SymbolSiegeRoad),
	"sd-18": siegeMark(26, 74, SymbolSiegeMonastery),
}

// siegeMark is a tile's siege symbols, from left to right.
func siegeMark(x, y float64, symbols ...TileSymbol) []TileMark {
	var marks []TileMark
	for i, s := range symbols {
		marks = append(marks, TileMark{Symbol: s, X: x + 16*float64(i), Y: y})
	}
	return marks
}

// The fortress: twelve tiles, drawn four wide and three high, that stand on
// the board from the start, turned so that the river runs past from west to
// east. Inside its wall every tile has one FeatureGreatCity zone. A river
// flows up to the wall of the one, and out from under the wall of another.
var sdFortList = []Tile{
	{ID: "sd-fort-1", Zones: []FeatureZone{ // top left: a city, and a road to the gate
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureRoad, 14, 50, WestMid),
		icZone(FeatureField, 8, 74, WestNorth),
		icZone(FeatureField, 91, 80, EastNorth),
		icZone(FeatureField, 14, 14, WestSouth, SouthWest),
		icZone(FeatureGreatCity, 72, 32, EastMid, EastSouth, SouthMid, SouthEast),
	}},
	{ID: "sd-fort-2", Zones: []FeatureZone{
		icZone(FeatureRoad, 50, 86, NorthMid),
		icZone(FeatureField, 14, 86, NorthWest, WestNorth),
		icZone(FeatureField, 86, 86, NorthEast, EastNorth),
		icZone(FeatureGreatCity, 50, 34, WestMid, WestSouth, SouthFull, EastMid, EastSouth),
	}},
	{ID: "sd-fort-3", Zones: []FeatureZone{ // the knights' row
		icZone(FeatureField, 16, 88, WestNorth, NorthFull, EastNorth),
		icZone(FeatureGreatCity, 50, 34, WestMid, WestSouth, SouthFull, EastMid, EastSouth),
	}},
	{ID: "sd-fort-4", Zones: []FeatureZone{ // the river flows in, and the knights' other space
		icZone(FeatureRiver, 50, 84, NorthMid),
		icZone(FeatureField, 88, 60, WestNorth, NorthWest, NorthEast, EastFull, SouthEast),
		icZone(FeatureGreatCity, 34, 30, WestMid, WestSouth, SouthWest, SouthMid),
	}},
	{ID: "sd-fort-5", Zones: []FeatureZone{ // the monks' row
		icZone(FeatureField, 12, 50, NorthWest, WestFull, SouthWest),
		icZone(FeatureGreatCity, 66, 50, NorthMid, NorthEast, EastFull, SouthMid, SouthEast),
	}},
	{ID: "sd-fort-6", Zones: []FeatureZone{
		icZone(FeatureGreatCity, 50, 50, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "sd-fort-7", Zones: []FeatureZone{
		icZone(FeatureGreatCity, 50, 50, NorthFull, EastFull, SouthFull, WestFull),
	}},
	{ID: "sd-fort-8", Zones: []FeatureZone{
		icZone(FeatureRoad, 88, 50, EastMid),
		icZone(FeatureField, 88, 84, EastNorth, NorthEast),
		icZone(FeatureField, 88, 16, EastSouth, SouthEast),
		icZone(FeatureGreatCity, 36, 50, NorthWest, NorthMid, WestFull, SouthWest, SouthMid),
	}},
	{ID: "sd-fort-9", Zones: []FeatureZone{ // bottom left: a city
		icZone(FeatureCity, 50, 9, SouthFull),
		icZone(FeatureField, 12, 50, NorthWest, WestFull, EastSouth),
		icZone(FeatureGreatCity, 76, 72, NorthMid, NorthEast, EastNorth, EastMid),
	}},
	{ID: "sd-fort-10", Zones: []FeatureZone{ // the travelers' other space
		icZone(FeatureField, 50, 12, WestSouth, SouthFull, EastSouth),
		icZone(FeatureGreatCity, 50, 64, WestNorth, WestMid, NorthFull, EastNorth, EastMid),
	}},
	{ID: "sd-fort-11", Zones: []FeatureZone{ // the travelers' row
		icZone(FeatureRoad, 50, 14, SouthMid),
		icZone(FeatureField, 14, 12, WestSouth, SouthWest),
		icZone(FeatureField, 86, 12, SouthEast, EastSouth),
		icZone(FeatureGreatCity, 50, 64, WestNorth, WestMid, NorthFull, EastNorth, EastMid),
	}},
	{ID: "sd-fort-12", Zones: []FeatureZone{ // the river flows out, beside a city
		icZone(FeatureCity, 91, 46, EastFull),
		icZone(FeatureRiver, 50, 26, SouthMid),
		icZone(FeatureField, 14, 12, WestSouth, SouthWest),
		icZone(FeatureField, 80, 10, NorthEast, SouthEast),
		icZone(FeatureGreatCity, 24, 76, WestNorth, WestMid, NorthWest, NorthMid),
	}},
	{ID: "sd-spring", Zones: []FeatureZone{
		icZone(FeatureRiver, 70, 50, EastMid),
		icZone(FeatureField, 26, 50, NorthFull, EastNorth, EastSouth, SouthFull, WestFull),
	}},
	{ID: "sd-lake", Zones: []FeatureZone{
		icZone(FeatureRiver, 36, 50, WestMid),
		icZone(FeatureField, 84, 50, NorthFull, EastFull, SouthFull, WestNorth, WestSouth),
	}},
}

var sdTiles = tileSet(append(sdTileList, sdFortList...))

const (
	fortRiverIn  = "sd-fort-4"
	fortRiverOut = "sd-fort-12"
	// fortTurn is how the fortress's tiles are turned.
	fortTurn = 270
)

// sdFortAt is where the i-th of the fortress's tiles lies, once turned: three
// wide and four high, with the river in its top row and (0,0) on its left.
func sdFortAt(i int) Coord {
	return Coord{X: 1 + i/4, Y: i%4 - 3}
}

// fortExit is the space east of the fortress, where its river flows on.
var fortExit = Coord{X: 4, Y: 0}

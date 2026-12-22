package tileengine

// The second river: 12 more river tiles, laid by the same rules as the river
// expansion, but this one forks. In short:
//
//   - The spring lies at (0,0), flowing east, and the fork is the first tile
//     drawn. The other tiles go on at either arm, with one lake among them
//     and the other last.
//   - Each arm keeps to the rule on bends by itself, and an arm can't be led
//     into the other one.
//   - It can be played by itself or together with the river expansion. Then
//     the two are laid as one long river, with one spring, the fork and two
//     lakes.
//
// Like the river it needs a TileLookahead of 1. Switch it on with
//
//	cfg.Expansions = append(cfg.Expansions, tileengine.RiverTwoExpansion().Ref())
const (
	// RiverTwoExpansionID names the expansion in GameConfig.Expansions.
	RiverTwoExpansionID = "river-two"
	// RiverTwoVersion is the expansion's current version.
	RiverTwoVersion = 1

	riverTwoSpringID = "river-two-spring"
	riverForkID      = "river-two-fork"
	riverTwoLakeID   = "river-two-lake"
)

// RiverTwoExpansion returns the second river, as registered under
// RiverTwoExpansionID.
func RiverTwoExpansion() *Expansion {
	return riverTwoExpansion
}

var riverTwoExpansion = &Expansion{
	ID:               RiverTwoExpansionID,
	Version:          RiverTwoVersion,
	Tiles:            riverTwoTiles,
	MaxTileLookahead: 1,
	Rules: ExpansionRules{
		Deal:     riverDeal,
		CanPlace: riverCanPlace,
	},
}

func init() {
	RegisterExpansion(riverTwoExpansion)
}

// Its tiles, one of each. Their sides and features follow a physical set,
// read tile by tile; the art itself is not part of this package.
var riverTwoTiles = tileSet([]Tile{
	{ID: riverTwoSpringID, Zones: []FeatureZone{
		icZone(FeatureRiver, 50, 36, SouthMid),
		icZone(FeatureField, 16, 60, NorthFull, EastFull, SouthEast, SouthWest, WestFull),
	}},
	{ID: riverForkID, Zones: []FeatureZone{ // from the south to the north and east
		icZone(FeatureRiver, 48, 50, NorthMid, EastMid, SouthMid),
		icZone(FeatureField, 14, 50, NorthWest, WestFull, SouthWest),
		icZone(FeatureField, 80, 84, NorthEast, EastNorth),
		icZone(FeatureField, 80, 18, EastSouth, SouthEast),
	}},
	{ID: "river-two-01", Zones: []FeatureZone{ // a bend
		icZone(FeatureRiver, 32, 32, WestMid, SouthMid),
		icZone(FeatureField, 66, 66, WestNorth, NorthFull, EastFull, SouthEast),
		icZone(FeatureField, 12, 12, SouthWest, WestSouth),
	}},
	{ID: "river-two-02", Zones: []FeatureZone{ // a bend round a city with a shield
		icMark(icZone(FeatureCity, 40, 78, NorthFull, WestFull), BonusShield, 12, 86),
		icZone(FeatureRiver, 68, 32, EastMid, SouthMid),
		icZone(FeatureField, 40, 26, EastNorth, SouthWest),
		icZone(FeatureField, 88, 12, EastSouth, SouthEast),
	}},
	{ID: "river-two-03", Zones: []FeatureZone{ // a road crosses on a bridge
		icZone(FeatureRiver, 46, 86, NorthMid, SouthMid),
		icZone(FeatureRoad, 46, 54, WestMid, EastMid),
		icZone(FeatureField, 14, 84, NorthWest, WestNorth),
		icZone(FeatureField, 82, 84, NorthEast, EastNorth),
		icZone(FeatureField, 82, 16, EastSouth, SouthEast),
		icZone(FeatureField, 14, 16, SouthWest, WestSouth),
	}},
	{ID: "river-two-04", Zones: []FeatureZone{ // a city crosses on a bridge
		icZone(FeatureRiver, 50, 14, NorthMid, SouthMid),
		icZone(FeatureCity, 50, 54, WestFull, EastFull),
		icZone(FeatureField, 28, 88, NorthWest, SouthWest),
		icZone(FeatureField, 72, 88, NorthEast, SouthEast),
	}},
	{ID: "river-two-05", Zones: []FeatureZone{ // another bend
		icZone(FeatureRiver, 42, 62, NorthMid, WestMid),
		icZone(FeatureField, 14, 86, NorthWest, WestNorth),
		icZone(FeatureField, 66, 28, NorthEast, EastFull, SouthFull, WestSouth),
	}},
	{ID: "river-two-06", Zones: []FeatureZone{ // a bend, with a road in the far corner
		icZone(FeatureRiver, 28, 28, WestMid, SouthMid),
		icZone(FeatureRoad, 66, 68, NorthMid, EastMid),
		icZone(FeatureField, 88, 88, NorthEast, EastNorth),
		icZone(FeatureField, 40, 56, NorthWest, WestNorth, EastSouth, SouthEast),
		icZone(FeatureField, 10, 10, SouthWest, WestSouth),
	}},
	{ID: "river-two-07", Zones: []FeatureZone{ // a road from a city's gate crosses on a bridge
		icZone(FeatureCity, 50, 90, NorthFull),
		icZone(FeatureRiver, 84, 40, WestMid, EastMid),
		icZone(FeatureRoad, 48, 34, SouthMid),
		icZone(FeatureField, 14, 64, WestNorth),
		icZone(FeatureField, 88, 66, EastNorth),
		icZone(FeatureField, 14, 14, SouthWest, WestSouth),
		icZone(FeatureField, 84, 12, EastSouth, SouthEast),
	}},
	{ID: "river-two-08", Zones: []FeatureZone{ // a monastery on the bank
		cloister(52, 62),
		icZone(FeatureRiver, 48, 20, WestMid, EastMid),
		icZone(FeatureField, 18, 84, WestNorth, NorthFull, EastNorth),
		icZone(FeatureField, 84, 8, EastSouth, SouthFull, WestSouth),
	}},
	{ID: "river-two-09", Zones: []FeatureZone{ // a lake below a city
		icZone(FeatureCity, 50, 92, NorthFull),
		icZone(FeatureRiver, 50, 48, SouthMid),
		icZone(FeatureField, 10, 30, WestFull, SouthWest),
		icZone(FeatureField, 90, 30, EastFull, SouthEast),
	}},
	{ID: riverTwoLakeID, Zones: []FeatureZone{ // a lake by itself
		icZone(FeatureRiver, 50, 56, NorthMid),
		icZone(FeatureField, 20, 12, NorthEast, EastFull, SouthFull, WestFull, NorthWest),
	}},
})

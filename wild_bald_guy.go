package tileengine

// The Wild Bald Guy is a small expansion: two fog tiles that fit anywhere
// and close off whatever they touch, scoring nothing themselves.
//
// Switch it on with GameConfig.Expansions:
//
//	cfg.Expansions = []ExpansionRef{WildBaldGuyExpansion().Ref()}
const (
	// WildBaldGuyExpansionID names the expansion in GameConfig.Expansions.
	WildBaldGuyExpansionID = "wild-bald-guy"
	// WildBaldGuyVersion is the expansion's current version.
	WildBaldGuyVersion = 1
	// WildBaldGuyFogTileID is the tile ID of both fog tiles.
	WildBaldGuyFogTileID = "wbg-fog"
)

// wbgTiles are the expansion's tiles: two fog tiles.
var wbgTiles = map[string]Tile{
	WildBaldGuyFogTileID: {
		ID:    WildBaldGuyFogTileID,
		Count: 2,
		Zones: []FeatureZone{
			{Type: FeatureFog, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}, X: 50, Y: 50},
		},
	},
}

// WildBaldGuyExpansion returns the registered Wild Bald Guy expansion.
func WildBaldGuyExpansion() *Expansion {
	return wildBaldGuyExpansion
}

var wildBaldGuyExpansion = &Expansion{
	ID:      WildBaldGuyExpansionID,
	Version: WildBaldGuyVersion,
	Tiles:   wbgTiles,
	Rules: ExpansionRules{
		FeaturePoints: wbgFeaturePoints,
	},
}

func init() {
	RegisterExpansion(wildBaldGuyExpansion)
}

// wbgFeaturePoints applies the expansion's scoring rules.
func wbgFeaturePoints(gb *GameBoard, group *FeatureGroup, final bool, points int) int {
	if group.Type == FeatureMonastery {
		return FogMonasteryPoints(gb, group, points)
	}
	return points
}

// FogMonasteryPoints takes the fog tiles' share off a monastery's points:
// a fog tile fills a gap in the monastery's 3x3 square, so it can finish
// it, but scores nothing itself. Each fog tile in the square takes off
// what one tile of an unfinished monastery is worth. It is exported so a
// front end or another expansion with fog tiles can score them the same.
func FogMonasteryPoints(gb *GameBoard, group *FeatureGroup, points int) int {
	if group.Type != FeatureMonastery || len(group.Zones) == 0 {
		return points
	}
	center := group.Zones[0].Coord
	fog := 0
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			placed, ok := gb.TileAt(Coord{X: center.X + dx, Y: center.Y + dy})
			if ok && placed.Tile.isFogTile() {
				fog++
			}
		}
	}
	points -= fog * gb.scoring().OpenMonasteryTile
	if points < 0 {
		return 0
	}
	return points
}

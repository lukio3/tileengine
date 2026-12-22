package tileengine

// The inns and cathedrals expansion: 18 tiles, some with an inn by a road or
// a cathedral in a city, and one big meeple for each player. In short:
//
//   - A finished road with an inn on it scores 1 more for each tile, and a
//     finished city with a cathedral 1 more for each tile and each shield:
//     2 and 3 with the default points.
//   - At the end of the game, an unfinished road with an inn, or an
//     unfinished city with a cathedral, scores nothing.
//   - A second inn on the same road, or a second cathedral in the same city,
//     changes nothing more.
//   - Fields and monasteries score as always; a finished city with a
//     cathedral is worth no more than any other to a field.
//   - The big meeple (BigMeeple) goes down instead of an ordinary meeple, by
//     the same rules, with PlacePiece. It counts as two when players share a
//     feature, and earns the same points as one.
//
// Inns and cathedrals are markers on a tile's roads and cities (BonusInn,
// BonusCathedral). An inn counts only for the roads that carry it.
//
// The extra points come on top of the game's ScoringRules. A road or city
// that another expansion has already made worthless, such as one with the
// Swamp Man in it, stays at 0, whichever expansion the game lists first.
//
// Switch it on with GameConfig.Expansions:
//
//	cfg.Expansions = []ExpansionRef{InnsCathedralsExpansion().Ref()}
const (
	// InnsCathedralsExpansionID names the expansion in GameConfig.Expansions.
	InnsCathedralsExpansionID = "inns-cathedrals"
	// InnsCathedralsVersion is the expansion's current version.
	InnsCathedralsVersion = 1
	// BigMeeple is the kind of the big meeple, for PlacePiece,
	// Player.Supply and Meeple.Type.
	BigMeeple = "big"
)

// InnsCathedralsExpansion returns the inns and cathedrals expansion, as
// registered under InnsCathedralsExpansionID.
func InnsCathedralsExpansion() *Expansion {
	return innsCathedralsExpansion
}

var innsCathedralsExpansion = &Expansion{
	ID:      InnsCathedralsExpansionID,
	Version: InnsCathedralsVersion,
	Tiles:   icTiles,
	Pieces:  []PieceKind{{ID: BigMeeple, PerPlayer: 1, Weight: 2}},
	Rules:   ExpansionRules{FeaturePoints: icFeaturePoints},
}

func init() {
	RegisterExpansion(innsCathedralsExpansion)
}

// icFeaturePoints scores roads with an inn and cities with a cathedral.
func icFeaturePoints(gb *GameBoard, group *FeatureGroup, final bool, points int) int {
	if points == 0 || !gb.FeatureHasInn(group) && !gb.FeatureHasCathedral(group) {
		return points
	}
	if final {
		return 0 // it was never finished
	}
	tiles := make(map[Coord]bool, len(group.Zones))
	for _, z := range group.Zones {
		tiles[z.Coord] = true
	}
	points += len(tiles)
	if group.Type == FeatureCity {
		points += gb.countShields(group)
	}
	return points
}

// FeatureHasInn reports whether group is a road with an inn on it, so a
// front end can say why it scored more, or nothing.
func (gb *GameBoard) FeatureHasInn(group *FeatureGroup) bool {
	return group.Type == FeatureRoad && gb.hasBonus(group, BonusInn)
}

// FeatureHasCathedral reports whether group is a city with a cathedral in
// it, so a front end can say why it scored more, or nothing.
func (gb *GameBoard) FeatureHasCathedral(group *FeatureGroup) bool {
	return group.Type == FeatureCity && gb.hasBonus(group, BonusCathedral)
}

func (gb *GameBoard) hasBonus(group *FeatureGroup, bonus BonusType) bool {
	for _, z := range group.Zones {
		placed, ok := gb.TileAt(z.Coord)
		if !ok || z.ZoneIndex >= len(placed.Tile.Zones) {
			continue
		}
		if b := placed.Tile.Zones[z.ZoneIndex].Bonus; b != nil && b.Type == bonus {
			return true
		}
	}
	return false
}

package tileengine

import "slices"

// The traders and builders expansion: 24 tiles, 20 of them with goods in a
// city. In short:
//
//   - Each goods tile has wine, grain or cloth in one of its cities
//     (BonusWine, BonusGrain, BonusCloth).
//   - A player who finishes a city takes a token for each of the goods in
//     it, whoever has meeples there, or no one. It doesn't matter whether
//     the city scores.
//   - At the end of the game, the player with the most tokens of a kind
//     scores 10 points for it. Players who tie for the most score 10 each.
//
// A city finished by a fog tile gives its goods to whoever placed the fog,
// and one with the Swamp Man in it gives them too, though it scores 0.
//
// Switch it on with GameConfig.Expansions:
//
//	cfg.Expansions = []ExpansionRef{TradersBuildersExpansion().Ref()}
const (
	// TradersBuildersExpansionID names the expansion in GameConfig.Expansions.
	TradersBuildersExpansionID = "traders-builders"
	// TradersBuildersVersion is the expansion's current version.
	TradersBuildersVersion = 1

	// goodsPoints is what the most of one kind of goods is worth.
	goodsPoints = 10
)

// GoodsKinds lists the kinds of goods, in the order they are scored.
var GoodsKinds = []BonusType{BonusWine, BonusGrain, BonusCloth}

func (z *ZoneBonus) isGoods() bool {
	return z != nil && slices.Contains(GoodsKinds, z.Type)
}

// TradersBuildersExpansion returns the traders and builders expansion, as
// registered under TradersBuildersExpansionID.
func TradersBuildersExpansion() *Expansion {
	return tradersBuildersExpansion
}

var tradersBuildersExpansion = &Expansion{
	ID:      TradersBuildersExpansionID,
	Version: TradersBuildersVersion,
	Tiles:   tbTiles,
	Rules: ExpansionRules{
		AfterPlace: tbAfterPlace,
		GameEnd:    tbGameEnd,
	},
}

func init() {
	RegisterExpansion(tradersBuildersExpansion)
}

// TradersBuildersState is what the expansion saves with a game, under its
// ID in GameBoard.ExpansionState.
type TradersBuildersState struct {
	// Goods is how many tokens of each kind each player has taken, by
	// player ID.
	Goods map[string]map[BonusType]int `json:"goods,omitempty"`
}

// TradersBuilders returns the expansion's saved state: the zero state if
// the game doesn't use the expansion or nothing has happened yet.
func (gb *GameBoard) TradersBuilders() (TradersBuildersState, error) {
	var s TradersBuildersState
	_, err := gb.LoadExpansionState(TradersBuildersExpansionID, &s)
	return s, err
}

func (gb *GameBoard) saveTradersBuilders(s TradersBuildersState) error {
	if len(s.Goods) == 0 {
		return gb.SaveExpansionState(TradersBuildersExpansionID, nil)
	}
	return gb.SaveExpansionState(TradersBuildersExpansionID, s)
}

// tbAfterPlace gives the goods of every city the tile finished to the
// player who placed it. A city can only be finished by placing a tile, and
// each is finished once, so no goods are given twice.
func tbAfterPlace(gb *GameBoard, coord Coord, _ Tile) error {
	var goods []BonusType
	for _, g := range gb.finishedBy(coord) {
		if g.Type != FeatureCity {
			continue
		}
		for _, z := range g.Zones {
			if b := gb.tileMap[z.Coord].Tile.Zones[z.ZoneIndex].Bonus; b.isGoods() {
				goods = append(goods, b.Type)
			}
		}
	}
	if len(goods) == 0 {
		return nil
	}
	s, err := gb.TradersBuilders()
	if err != nil {
		return err
	}
	pid := gb.Turn.PlayerID
	if s.Goods == nil {
		s.Goods = map[string]map[BonusType]int{}
	}
	if s.Goods[pid] == nil {
		s.Goods[pid] = map[BonusType]int{}
	}
	for _, kind := range goods {
		s.Goods[pid][kind]++
	}
	return gb.saveTradersBuilders(s)
}

// tbGameEnd scores the goods: for each kind, whoever has the most.
func tbGameEnd(gb *GameBoard) []ScoringEvent {
	s, err := gb.TradersBuilders()
	if err != nil {
		return nil
	}
	var events []ScoringEvent
	for _, kind := range GoodsKinds {
		held := map[string]int{}
		for pid, goods := range s.Goods {
			held[pid] = goods[kind]
		}
		for _, pid := range gb.majorityOwners(held) {
			if e := gb.award(pid, "goods_"+string(kind), goodsPoints, true); e != nil {
				events = append(events, e)
			}
		}
	}
	return events
}

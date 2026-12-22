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
//   - Each player has a builder. When they put a meeple on a road or in a
//     city, she may go down beside it (MoveBuilder). When a later tile of
//     theirs carries that road or city on, she comes off, and they take a
//     second turn as soon as this one is done. The second turn never leads
//     to a third.
//   - Each player has a pig, which may go down beside a farmer as they place
//     it (MovePig). When anyone finishes a city with a shield, every pig
//     scores 3 points for each finished city its field touches, whoever has
//     the most farmers there. The pigs then go home, and each owner may take
//     the farmer back too (MoveTakeFarmer) or leave them (MoveKeepFarmer).
//     An unscored pig is worth nothing at the end.
//   - The builder and the pig count for nothing when players share a feature,
//     and go home whenever the meeple they stand beside does.
//
// Placing the builder or the pig is a move of its own right after the
// meeple's, before EndTurn.
//
// With the river, a player whose next tile is the lake gets no second turn
// while others still hold river tiles, or the river would end too soon: the
// builder stays where she is instead.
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

	// The kinds of Move the expansion offers. Meeple is the meeple the
	// builder or pig goes beside, or the farmer to keep or take back.
	MoveBuilder    = "builder"
	MovePig        = "pig"
	MoveKeepFarmer = "keep-farmer"
	MoveTakeFarmer = "take-farmer"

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
		AfterPlace:  tbAfterPlace,
		PiecePlaced: tbPiecePlaced,
		PieceHome:   tbPieceHome,
		Step:        tbStep,
		Moves:       tbMoves,
		Do:          tbDo,
		ExtraTurn:   tbExtraTurn,
		GameEnd:     tbGameEnd,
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
	// Builders and Pigs say which meeple each player's builder or pig stands
	// beside, as an index in GameBoard.Meeples, by player ID. A player who
	// isn't in one has theirs in hand.
	Builders map[string]int `json:"builders,omitempty"`
	Pigs     map[string]int `json:"pigs,omitempty"`
	// Again is the player whose builder has just earned them a second turn.
	// She is out of play until it begins.
	Again string `json:"again,omitempty"`
	// Placed is the meeple put down this turn, which a builder or pig may
	// still join, as an index in GameBoard.Meeples.
	Placed *int `json:"placed,omitempty"`
	// PigsScore is set once a city with a shield is finished, until the pigs
	// have scored, and Farmers are then the farmers whose owners may take
	// them back, in the order they choose.
	PigsScore bool  `json:"pigsScore,omitempty"`
	Farmers   []int `json:"farmers,omitempty"`
}

// TradersBuilders returns the expansion's saved state: the zero state if
// the game doesn't use the expansion or nothing has happened yet.
func (gb *GameBoard) TradersBuilders() (TradersBuildersState, error) {
	var s TradersBuildersState
	_, err := gb.LoadExpansionState(TradersBuildersExpansionID, &s)
	return s, err
}

func (gb *GameBoard) saveTradersBuilders(s TradersBuildersState) error {
	if len(s.Goods) == 0 && len(s.Builders) == 0 && len(s.Pigs) == 0 && s.Again == "" && s.Placed == nil && !s.PigsScore && len(s.Farmers) == 0 {
		return gb.SaveExpansionState(TradersBuildersExpansionID, nil)
	}
	return gb.SaveExpansionState(TradersBuildersExpansionID, s)
}

// tbAfterPlace sees to what the tile did at once: it gives the goods of
// every city it finished to the player who placed it, and takes off their
// builder if it carried her road or city on. A city can only be finished by
// placing a tile, and each is finished once, so no goods are given twice.
func tbAfterPlace(gb *GameBoard, coord Coord, _ Tile) error {
	s, err := gb.TradersBuilders()
	if err != nil {
		return err
	}
	pid := gb.Turn.PlayerID
	for _, g := range gb.finishedBy(coord) {
		if g.Type != FeatureCity {
			continue
		}
		if gb.countShields(g) > 0 && len(s.Pigs) > 0 {
			s.PigsScore = true
		}
		for _, z := range g.Zones {
			b := gb.tileMap[z.Coord].Tile.Zones[z.ZoneIndex].Bonus
			if !b.isGoods() {
				continue
			}
			if s.Goods == nil {
				s.Goods = map[string]map[BonusType]int{}
			}
			if s.Goods[pid] == nil {
				s.Goods[pid] = map[BonusType]int{}
			}
			s.Goods[pid][b.Type]++
		}
	}
	if i, ok := s.Builders[pid]; ok && !gb.lakeTooSoon(pid) && gb.isOn(gb.featureOf(gb.Meeples[i]), coord) {
		delete(s.Builders, pid)
		s.Again = pid
	}
	return gb.saveTradersBuilders(s)
}

// lakeTooSoon reports whether playerID's next tile is the river's lake while
// other river tiles are still to come.
func (gb *GameBoard) lakeTooSoon(playerID string) bool {
	rack := gb.Players[playerID].TileRack
	if len(rack) == 0 || rack[0].ID != riverLakeID {
		return false
	}
	for id, p := range gb.Players {
		if id != playerID && slices.ContainsFunc(p.TileRack, func(t Tile) bool { return riverZone(t) >= 0 }) {
			return true
		}
	}
	return slices.ContainsFunc(gb.DrawPile, riverTileKey)
}

// tbPiecePlaced remembers the meeple a builder or pig may join this turn.
func tbPiecePlaced(gb *GameBoard, m *Meeple) {
	s, err := gb.TradersBuilders()
	if err != nil || m.PlayerID != gb.Turn.PlayerID {
		return
	}
	i := slices.Index(gb.Meeples, m)
	s.Placed = &i
	_ = gb.saveTradersBuilders(s)
}

// tbPieceHome sends the builder or pig beside m home with it.
func tbPieceHome(gb *GameBoard, m *Meeple) {
	s, err := gb.TradersBuilders()
	if err != nil {
		return
	}
	at := slices.Index(gb.Meeples, m)
	if i, ok := s.Builders[m.PlayerID]; ok && i == at {
		delete(s.Builders, m.PlayerID)
	}
	if i, ok := s.Pigs[m.PlayerID]; ok && i == at {
		delete(s.Pigs, m.PlayerID)
	}
	_ = gb.saveTradersBuilders(s)
}

// tbStep scores the pigs once a city with a shield has been finished and
// scored, and waits while their owners choose about the farmers.
func tbStep(gb *GameBoard, stage Stage) (wait bool, events []ScoringEvent) {
	if stage != StageScoring && stage != StageScored {
		return false, nil
	}
	s, err := gb.TradersBuilders()
	if err != nil {
		return false, nil
	}
	s.Placed = nil
	if stage == StageScored && s.PigsScore {
		s.PigsScore = false
		for _, pid := range gb.orderFrom(gb.Turn.PlayerID) {
			i, ok := s.Pigs[pid]
			if !ok {
				continue
			}
			farmer := gb.Meeples[i]
			field := gb.featureOf(farmer)
			if n := len(gb.finishedCitiesBeside(field)); n > 0 {
				e := gb.award(pid, "pig", n*gb.scoring().FieldCity, false)
				e.FeatureZones, e.MeepleCoord, e.MeepleZoneIndex = field.Zones, farmer.Coord, farmer.ZoneIndex
				events = append(events, e)
			}
			s.Farmers = append(s.Farmers, i)
		}
		s.Pigs = nil
	}
	if gb.saveTradersBuilders(s) != nil {
		return false, events
	}
	return stage == StageScored && len(s.Farmers) > 0, events
}

// tbMoves offers the builder or pig beside the meeple just placed, and,
// after the pigs have scored, the choice about each farmer.
func tbMoves(gb *GameBoard) []Move {
	s, err := gb.TradersBuilders()
	if err != nil {
		return nil
	}
	if gb.Turn.Phase == PhaseStep {
		if len(s.Farmers) == 0 {
			return nil
		}
		i := s.Farmers[0]
		m := gb.Meeples[i]
		return []Move{
			{PlayerID: m.PlayerID, Kind: MoveKeepFarmer, Meeple: i, Coord: m.Coord, ZoneIndex: m.ZoneIndex},
			{PlayerID: m.PlayerID, Kind: MoveTakeFarmer, Meeple: i, Coord: m.Coord, ZoneIndex: m.ZoneIndex},
		}
	}
	if gb.Turn.Phase != PhaseScore || s.Placed == nil {
		return nil
	}
	m := gb.Meeples[*s.Placed]
	if !m.Active {
		return nil
	}
	pid := m.PlayerID
	move := Move{PlayerID: pid, Meeple: *s.Placed, Coord: m.Coord, ZoneIndex: m.ZoneIndex}
	switch gb.tileMap[m.Coord].Tile.Zones[m.ZoneIndex].Type {
	case FeatureCity, FeatureRoad:
		if _, down := s.Builders[pid]; down || s.Again == pid {
			return nil
		}
		move.Kind = MoveBuilder
	case FeatureField:
		if _, down := s.Pigs[pid]; down || gb.strengthOf(m) == 0 {
			return nil
		}
		move.Kind = MovePig
	default:
		return nil
	}
	return []Move{move}
}

func tbDo(gb *GameBoard, m Move) ([]ScoringEvent, error) {
	s, err := gb.TradersBuilders()
	if err != nil {
		return nil, err
	}
	switch m.Kind {
	case MoveBuilder:
		if s.Builders == nil {
			s.Builders = map[string]int{}
		}
		s.Builders[m.PlayerID] = m.Meeple
		s.Placed = nil
	case MovePig:
		if s.Pigs == nil {
			s.Pigs = map[string]int{}
		}
		s.Pigs[m.PlayerID] = m.Meeple
		s.Placed = nil
	case MoveKeepFarmer, MoveTakeFarmer:
		s.Farmers = s.Farmers[1:]
	}
	if err := gb.saveTradersBuilders(s); err != nil {
		return nil, err
	}
	if m.Kind == MoveTakeFarmer {
		gb.sendHome(gb.Meeples[m.Meeple])
	}
	return nil, nil
}

// tbExtraTurn gives the second turn a builder earned, and the builder back.
func tbExtraTurn(gb *GameBoard) bool {
	s, err := gb.TradersBuilders()
	if err != nil || s.Again == "" {
		return false
	}
	s.Again = ""
	return gb.saveTradersBuilders(s) == nil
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
			if goods[kind] > 0 {
				held[pid] = goods[kind]
			}
		}
		for _, pid := range gb.majorityOwners(held) {
			if e := gb.award(pid, "goods_"+string(kind), goodsPoints, true); e != nil {
				events = append(events, e)
			}
		}
	}
	return events
}

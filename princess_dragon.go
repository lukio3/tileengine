package tileengine

import (
	"fmt"
	"hash/fnv"
	"math/rand"
	"slices"
)

// The princess and dragon expansion: 30 tiles, a dragon that roams the
// board eating meeples, a fairy that guards them, princesses that send
// knights home from cities, and magic portals that let a meeple go almost
// anywhere. It follows the current rules, in short:
//
//   - Tiles: every expansion tile carries one symbol: volcano, dragon,
//     princess or magic portal (TileSymbol, PrincessDragonSymbol).
//   - The dragon is off the board until the first volcano is placed. A
//     dragon tile drawn before then is set aside and the player draws
//     again; when the first volcano goes down, the set-aside tiles go back
//     into the pile and the pile is shuffled. The shuffle's order is worked
//     out from the pile itself, so it is the same every time the same game
//     is played, and after a save and reload.
//   - Volcano: the dragon flies to each new volcano at once. No meeple may
//     be placed on a volcano tile, then or later through a magic portal.
//     A meeple may go on any other tile, the dragon's included.
//   - Dragon tile: once the dragon is on the board, placing a dragon tile
//     sends it on a journey of up to six steps, before the meeple step.
//     The player who placed the tile moves it one step, to a tile beside
//     it, then the next player in turn order, and so on round the table,
//     lapping it if there are fewer than six players (MoveDragon,
//     ValidDragonMoves). The dragon may not enter a tile it has already
//     visited on this journey, the tile it started from included, and only
//     goes where there is a tile. It stops early if it has nowhere to go.
//     Every meeple on a tile it enters is eaten: it goes back to its owner,
//     unscored. Then the turn goes on to the meeple step as usual.
//   - The fairy: instead of placing a meeple, a player may move the fairy
//     to one of their own meeples on the board (MoveFairy,
//     ValidFairyMoves); it takes the turn's meeple step. The dragon may
//     not enter the fairy's tile. When a player's turn begins with the
//     fairy beside one of their meeples, they score 1 point. When the
//     feature that meeple stands on is scored, during play or at the end
//     of the game, its owner scores 3 more points, even if the feature
//     itself scores nothing; the meeple goes home and the fairy stays
//     where it is, beside no one, until it is moved again.
//   - Princess: a player who places a princess tile whose princess's city
//     joins a city with knights in it may, instead of placing a meeple or
//     moving the fairy, send one of those knights home, anyone's
//     (PrincessRemoveKnight, ValidPrincessRemovals). The princess stands
//     in the tile's first zone; on the tile with two cities, she is in
//     that one only.
//   - Magic portal: a player who places a portal tile may put their meeple
//     on that tile or on any tile already in play, as long as the feature
//     has no meeple and isn't finished (GetValidMeepleSpotsForPlayer,
//     ValidMeepleSpots).
//
// While the dragon moves, the turn is in PhaseDragon. The dragon, the
// journey so far and the fairy are saved with the game (PrincessDragon).
const (
	PrincessDragonExpansionID = "princess-dragon"
	PrincessDragonVersion     = 1

	// PhaseDragon is the step of a turn in which the dragon moves, after
	// a dragon tile is placed and before the meeple step.
	PhaseDragon TurnPhase = "dragon"

	// dragonJourneySteps is how far the dragon moves on a journey.
	dragonJourneySteps = 6
	// fairyTurnPoints and fairyFeaturePoints are what the fairy's meeple
	// earns its owner as their turn begins, and when its feature scores.
	fairyTurnPoints    = 1
	fairyFeaturePoints = 3
)

// TileSymbol is the symbol on a princess and dragon tile.
type TileSymbol string

const (
	SymbolNone     TileSymbol = ""
	SymbolVolcano  TileSymbol = "volcano"
	SymbolDragon   TileSymbol = "dragon"
	SymbolPrincess TileSymbol = "princess"
	SymbolPortal   TileSymbol = "portal"
)

// PrincessDragonSymbol returns the symbol on the expansion tile with this
// ID, or SymbolNone for any other tile.
func PrincessDragonSymbol(tileID string) TileSymbol {
	return pdSymbols[tileID]
}

// PrincessDragonExpansion returns the princess and dragon expansion, as
// registered under PrincessDragonExpansionID. Switch it on with
//
//	cfg.Expansions = append(cfg.Expansions, tileengine.PrincessDragonExpansion().Ref())
func PrincessDragonExpansion() *Expansion {
	return princessDragonExpansion
}

var princessDragonExpansion = &Expansion{
	ID:      PrincessDragonExpansionID,
	Version: PrincessDragonVersion,
	Tiles:   pdTiles,
	Rules: ExpansionRules{
		CanPlaceMeeple: pdCanPlaceMeeple,
		MeepleTiles:    pdMeepleTiles,
		Draw:           pdDraw,
		AfterPlace:     pdAfterPlace,
		TurnStart:      pdTurnStart,
		FeatureScored:  pdFeatureScored,
	},
}

func init() {
	RegisterExpansion(princessDragonExpansion)
}

// PrincessDragonState is what the expansion saves with a game, under its
// ID in GameBoard.ExpansionState.
type PrincessDragonState struct {
	// Dragon is the dragon's tile, or nil while no volcano is placed.
	Dragon *Coord `json:"dragon,omitempty"`
	// SetAside lists the dragon tiles drawn before the first volcano, in
	// the order they were drawn. They are out of the draw pile.
	SetAside []string `json:"setAside,omitempty"`
	// Journey is the dragon's journey under way, or nil.
	Journey *DragonJourney `json:"journey,omitempty"`
	// Fairy is the fairy's tile, or nil while it hasn't been moved yet.
	Fairy *Coord `json:"fairy,omitempty"`
	// FairyMeeple is the index in GameBoard.Meeples of the meeple the
	// fairy stands beside, or nil if it stands beside none.
	FairyMeeple *int `json:"fairyMeeple,omitempty"`
}

// DragonJourney is a dragon journey under way.
type DragonJourney struct {
	// Mover is the player who moves the dragon next.
	Mover string `json:"mover"`
	// Steps is how many steps the dragon has taken.
	Steps int `json:"steps"`
	// Visited lists the tiles the dragon has been on during this journey,
	// in order, starting with the tile it set out from.
	Visited []Coord `json:"visited"`
}

func (s PrincessDragonState) empty() bool {
	return s.Dragon == nil && len(s.SetAside) == 0 && s.Journey == nil && s.Fairy == nil && s.FairyMeeple == nil
}

// PrincessDragon returns the expansion's saved state: the zero state if
// the game doesn't use the expansion or nothing has happened yet.
func (gb *GameBoard) PrincessDragon() (PrincessDragonState, error) {
	var s PrincessDragonState
	_, err := gb.LoadExpansionState(PrincessDragonExpansionID, &s)
	return s, err
}

func (gb *GameBoard) savePrincessDragon(s PrincessDragonState) error {
	if s.empty() {
		return gb.SaveExpansionState(PrincessDragonExpansionID, nil)
	}
	return gb.SaveExpansionState(PrincessDragonExpansionID, s)
}

// pdTileSymbol is the symbol on the placed tile at c.
func (gb *GameBoard) pdTileSymbol(c Coord) TileSymbol {
	placed, ok := gb.tileMap[c]
	if !ok {
		return SymbolNone
	}
	return PrincessDragonSymbol(placed.Tile.ID)
}

// pdDraw sets dragon tiles aside until the dragon is on the board.
func pdDraw(gb *GameBoard, tileKey string) bool {
	if PrincessDragonSymbol(gb.TileCatalog[tileKey].ID) != SymbolDragon {
		return true
	}
	s, err := gb.PrincessDragon()
	if err != nil || s.Dragon != nil {
		return true
	}
	s.SetAside = append(s.SetAside, tileKey)
	if err := gb.savePrincessDragon(s); err != nil {
		return true
	}
	return false
}

// pdAfterPlace moves the dragon to a new volcano, or starts its journey
// after a dragon tile.
func pdAfterPlace(gb *GameBoard, coord Coord, tile Tile) error {
	symbol := PrincessDragonSymbol(tile.ID)
	if symbol != SymbolVolcano && symbol != SymbolDragon {
		return nil
	}
	s, err := gb.PrincessDragon()
	if err != nil {
		return err
	}
	switch symbol {
	case SymbolVolcano:
		at := coord
		s.Dragon = &at
		if len(s.SetAside) > 0 {
			gb.DrawPile = reshuffledPile(gb.DrawPile, s.SetAside, len(gb.Tiles))
			s.SetAside = nil
		}
	case SymbolDragon:
		if s.Dragon == nil {
			return nil
		}
		s.Journey = &DragonJourney{
			Mover:   gb.Turn.PlayerID,
			Visited: []Coord{*s.Dragon},
		}
		if len(gb.dragonMoves(s)) == 0 {
			return nil // nowhere to go: no journey
		}
		gb.Turn.Phase = PhaseDragon
	}
	return gb.savePrincessDragon(s)
}

// reshuffledPile returns a new pile of pile and aside together, shuffled
// in an order worked out from their contents and the number of tiles on
// the board, so that the same game always shuffles the same way.
func reshuffledPile(pile, aside []string, tilesPlaced int) []string {
	out := make([]string, 0, len(pile)+len(aside))
	out = append(out, pile...)
	out = append(out, aside...)
	h := fnv.New64a()
	fmt.Fprintf(h, "%d|", tilesPlaced)
	for _, key := range out {
		h.Write([]byte(key))
		h.Write([]byte{0})
	}
	rng := rand.New(rand.NewSource(int64(h.Sum64())))
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// pdCanPlaceMeeple refuses meeples on volcano tiles.
func pdCanPlaceMeeple(gb *GameBoard, playerID string, coord Coord, zoneIndex int) error {
	if gb.pdTileSymbol(coord) == SymbolVolcano {
		return fmt.Errorf("meeples can't be placed on a volcano")
	}
	return nil
}

// dragonDirections is the order ValidDragonMoves lists directions in.
var dragonDirections = []Direction{North, East, South, West}

// dragonMoves lists the directions the dragon may move in on the journey
// in s.
func (gb *GameBoard) dragonMoves(s PrincessDragonState) []Direction {
	if s.Dragon == nil || s.Journey == nil || s.Journey.Steps >= dragonJourneySteps {
		return nil
	}
	var out []Direction
	for _, d := range dragonDirections {
		if gb.dragonCanEnter(s, s.Dragon.neighbor(d)) {
			out = append(out, d)
		}
	}
	return out
}

// dragonCanEnter reports whether the dragon may step onto c.
func (gb *GameBoard) dragonCanEnter(s PrincessDragonState, c Coord) bool {
	if placed, ok := gb.tileMap[c]; !ok || placed.Tile.greatCity() >= 0 {
		return false
	}
	if s.Fairy != nil && *s.Fairy == c {
		return false
	}
	return !slices.Contains(s.Journey.Visited, c)
}

// ValidDragonMoves lists the directions the dragon may move in now, in the
// order north, east, south, west, or nil if no journey is under way.
// MoveDragon accepts exactly these.
func (gb *GameBoard) ValidDragonMoves() []Direction {
	if gb.Turn.Phase != PhaseDragon || gb.State != GameStatePlaying {
		return nil
	}
	s, err := gb.PrincessDragon()
	if err != nil {
		return nil
	}
	return gb.dragonMoves(s)
}

// MoveDragon moves the dragon one step in direction dir, for playerID,
// who must be the player whose go it is to move it (PrincessDragon's
// Journey.Mover). Every meeple on the tile it enters is eaten: the meeple
// is taken off the board and its owner gets it back. eaten lists the
// indexes in gb.Meeples of the meeples eaten, in order.
//
// The journey ends after six steps, or sooner if the dragon has nowhere
// left to go, and the turn goes on to the meeple step. Until then, the
// next player in turn order moves it next.
func (gb *GameBoard) MoveDragon(playerID string, dir Direction) (eaten []int, err error) {
	if gb.State != GameStatePlaying {
		return nil, fmt.Errorf("game is not in progress")
	}
	if gb.Turn.Phase != PhaseDragon {
		return nil, fmt.Errorf("the dragon isn't moving now")
	}
	s, err := gb.PrincessDragon()
	if err != nil {
		return nil, err
	}
	if s.Dragon == nil || s.Journey == nil {
		return nil, fmt.Errorf("the dragon isn't moving now")
	}
	if s.Journey.Mover != playerID {
		return nil, fmt.Errorf("it's not your go to move the dragon")
	}
	if !slices.Contains(dragonDirections, dir) {
		return nil, fmt.Errorf("the dragon moves north, east, south or west, not %q", dir)
	}
	to := s.Dragon.neighbor(dir)
	if _, ok := gb.tileMap[to]; !ok {
		return nil, fmt.Errorf("the dragon can only move onto a tile")
	}
	if s.Fairy != nil && *s.Fairy == to {
		return nil, fmt.Errorf("the dragon can't enter the fairy's tile")
	}
	if !gb.dragonCanEnter(s, to) {
		return nil, fmt.Errorf("the dragon has already been on that tile this journey")
	}

	for i, m := range gb.Meeples {
		if m.Active && m.Coord == to {
			gb.sendHome(m)
			eaten = append(eaten, i)
		}
	}
	s.Dragon = &to
	s.Journey.Steps++
	s.Journey.Visited = append(s.Journey.Visited, to)
	s.Journey.Mover = gb.nextInOrder(playerID)

	if len(gb.dragonMoves(s)) == 0 {
		s.Journey = nil
		gb.Turn.Phase = PhaseMeeple
	}
	if err := gb.savePrincessDragon(s); err != nil {
		return eaten, err
	}
	gb.ReachMeepleStep()
	return eaten, nil
}

// nextInOrder is the player after playerID in turn order.
func (gb *GameBoard) nextInOrder(playerID string) string {
	i := slices.Index(gb.Order, playerID)
	if i == -1 || len(gb.Order) == 0 {
		return playerID
	}
	return gb.Order[(i+1)%len(gb.Order)]
}

// fairyMeeple is the meeple the fairy stands beside, or nil.
func (gb *GameBoard) fairyMeeple(s PrincessDragonState) *Meeple {
	if s.FairyMeeple == nil {
		return nil
	}
	i := *s.FairyMeeple
	if i < 0 || i >= len(gb.Meeples) || !gb.Meeples[i].Active {
		return nil
	}
	return gb.Meeples[i]
}

// ValidFairyMoves lists the meeples the current player may move the fairy
// to now, as indexes in gb.Meeples: their own meeples on the board, in the
// meeple step of their turn. MoveFairy accepts exactly these.
func (gb *GameBoard) ValidFairyMoves() []int {
	if gb.State != GameStatePlaying || gb.Turn.Phase != PhaseMeeple || !gb.usesPrincessDragon() {
		return nil
	}
	var out []int
	for i, m := range gb.Meeples {
		if m.Active && m.PlayerID == gb.Turn.PlayerID && !gb.inGreatCity(m) {
			out = append(out, i)
		}
	}
	return out
}

// MoveFairy moves the fairy beside playerID's meeple at index meepleIndex
// in gb.Meeples, onto that meeple's tile. It is done instead of placing a
// meeple, in the meeple step of playerID's turn, and ends that step as
// PlaceMeeple does.
func (gb *GameBoard) MoveFairy(playerID string, meepleIndex int) error {
	if gb.State != GameStatePlaying {
		return fmt.Errorf("game is not in progress")
	}
	if !gb.usesPrincessDragon() {
		return fmt.Errorf("this game has no fairy")
	}
	if !gb.IsPlayersTurn(playerID) {
		return fmt.Errorf("not your turn")
	}
	if gb.Turn.Phase != PhaseMeeple {
		return fmt.Errorf("the fairy moves instead of placing a meeple, in the meeple step")
	}
	if meepleIndex < 0 || meepleIndex >= len(gb.Meeples) || !gb.Meeples[meepleIndex].Active {
		return fmt.Errorf("no meeple %d on the board", meepleIndex)
	}
	m := gb.Meeples[meepleIndex]
	if m.PlayerID != playerID {
		return fmt.Errorf("the fairy can only move beside one of your own meeples")
	}
	if gb.inGreatCity(m) {
		return fmt.Errorf("the fairy can't go into the great city")
	}
	s, err := gb.PrincessDragon()
	if err != nil {
		return err
	}
	at, i := m.Coord, meepleIndex
	s.Fairy, s.FairyMeeple = &at, &i
	if err := gb.savePrincessDragon(s); err != nil {
		return err
	}
	gb.LastPlacedTile = nil
	gb.Turn.Phase = PhaseScore
	gb.ValidMeeplePlacements = nil
	gb.ValidMeepleSpots = nil
	return nil
}

// pdTurnStart gives a player whose turn begins with the fairy beside one
// of their meeples a point.
func pdTurnStart(gb *GameBoard, playerID string) []ScoringEvent {
	s, err := gb.PrincessDragon()
	if err != nil {
		return nil
	}
	m := gb.fairyMeeple(s)
	if m == nil || m.PlayerID != playerID {
		return nil
	}
	player, ok := gb.Players[playerID]
	if !ok {
		return nil
	}
	player.InGameScore += fairyTurnPoints
	return []ScoringEvent{&FairyTurnScoringEvent{
		PlayerID:        playerID,
		PlayerName:      player.Name,
		Points:          fairyTurnPoints,
		MeepleCoord:     m.Coord,
		MeepleZoneIndex: m.ZoneIndex,
	}}
}

// pdFeatureScored gives the fairy's meeple's owner 3 points when that
// meeple's feature is scored, and leaves the fairy beside no one.
func pdFeatureScored(gb *GameBoard, group *FeatureGroup, final bool) []ScoringEvent {
	s, err := gb.PrincessDragon()
	if err != nil {
		return nil
	}
	m := gb.fairyMeeple(s)
	if m == nil || !slices.Contains(group.Meeples, m) {
		return nil
	}
	player, ok := gb.Players[m.PlayerID]
	if !ok {
		return nil
	}
	if final {
		player.TotalScore += fairyFeaturePoints
	} else {
		player.InGameScore += fairyFeaturePoints
	}
	s.FairyMeeple = nil
	if err := gb.savePrincessDragon(s); err != nil {
		return nil
	}
	return []ScoringEvent{&FairyFeatureScoringEvent{
		PlayerID:        m.PlayerID,
		PlayerName:      player.Name,
		Points:          fairyFeaturePoints,
		FeatureZones:    group.Zones,
		MeepleCoord:     m.Coord,
		MeepleZoneIndex: m.ZoneIndex,
	}}
}

// pdSetAside is how many dragon tiles are set aside, waiting for the first
// volcano: still to come, though out of the draw pile.
func (gb *GameBoard) pdSetAside() int {
	if !gb.usesPrincessDragon() {
		return 0
	}
	s, err := gb.PrincessDragon()
	if err != nil {
		return 0
	}
	return len(s.SetAside)
}

// usesPrincessDragon reports whether the game has the expansion on.
func (gb *GameBoard) usesPrincessDragon() bool {
	for _, ref := range gb.Config.Expansions {
		if ref.ID == PrincessDragonExpansionID {
			return true
		}
	}
	return false
}

// FairyTurnScoringEvent is the point a player scores as their turn begins
// with the fairy beside one of their meeples. Its feature type is
// "fairy_turn".
type FairyTurnScoringEvent struct {
	PlayerID        string
	PlayerName      string
	Points          int
	MeepleCoord     Coord
	MeepleZoneIndex int
}

func (f *FairyTurnScoringEvent) GetPlayerID() string                 { return f.PlayerID }
func (f *FairyTurnScoringEvent) GetPlayerName() string               { return f.PlayerName }
func (f *FairyTurnScoringEvent) GetPoints() int                      { return f.Points }
func (f *FairyTurnScoringEvent) GetFeatureType() string              { return "fairy_turn" }
func (f *FairyTurnScoringEvent) GetFeatureZones() []FeatureZoneCoord { return nil }
func (f *FairyTurnScoringEvent) GetMeepleCoord() Coord               { return f.MeepleCoord }
func (f *FairyTurnScoringEvent) GetMeepleZoneIndex() int             { return f.MeepleZoneIndex }
func (f *FairyTurnScoringEvent) isScoringEvent()                     {}

// FairyFeatureScoringEvent is the 3 points the fairy's meeple earns its
// owner when its feature is scored. It follows the feature's own scoring.
// Its feature type is "fairy_feature".
type FairyFeatureScoringEvent struct {
	PlayerID        string
	PlayerName      string
	Points          int
	FeatureZones    []FeatureZoneCoord
	MeepleCoord     Coord
	MeepleZoneIndex int
}

func (f *FairyFeatureScoringEvent) GetPlayerID() string                 { return f.PlayerID }
func (f *FairyFeatureScoringEvent) GetPlayerName() string               { return f.PlayerName }
func (f *FairyFeatureScoringEvent) GetPoints() int                      { return f.Points }
func (f *FairyFeatureScoringEvent) GetFeatureType() string              { return "fairy_feature" }
func (f *FairyFeatureScoringEvent) GetFeatureZones() []FeatureZoneCoord { return f.FeatureZones }
func (f *FairyFeatureScoringEvent) GetMeepleCoord() Coord               { return f.MeepleCoord }
func (f *FairyFeatureScoringEvent) GetMeepleZoneIndex() int             { return f.MeepleZoneIndex }
func (f *FairyFeatureScoringEvent) isScoringEvent()                     {}

// pdMeepleTiles opens every tile in play to a meeple after a portal tile.
func pdMeepleTiles(gb *GameBoard) []Coord {
	if gb.LastPlacedTile == nil || gb.pdTileSymbol(*gb.LastPlacedTile) != SymbolPortal {
		return nil
	}
	out := make([]Coord, 0, len(gb.Tiles))
	for _, placed := range gb.Tiles {
		out = append(out, placed.Coord)
	}
	return out
}

// ValidPrincessRemovals lists the knights the current player may send home
// now with the princess, as indexes in gb.Meeples, in board order: in the
// meeple step after placing a princess tile, the meeples in the city the
// princess stands in. PrincessRemoveKnight accepts exactly these.
func (gb *GameBoard) ValidPrincessRemovals() []int {
	if gb.State != GameStatePlaying || gb.Turn.Phase != PhaseMeeple || gb.LastPlacedTile == nil {
		return nil
	}
	at := *gb.LastPlacedTile
	if gb.pdTileSymbol(at) != SymbolPrincess || !gb.usesPrincessDragon() {
		return nil
	}
	for _, g := range gb.featuresInBoardOrder() {
		princess := slices.ContainsFunc(g.Zones, func(z FeatureZoneCoord) bool {
			return z.Coord == at && z.ZoneIndex == 0
		})
		if g.Type != FeatureCity || !princess {
			continue
		}
		var out []int
		for _, m := range g.Meeples {
			out = append(out, slices.Index(gb.Meeples, m))
		}
		return out
	}
	return nil
}

// PrincessRemoveKnight sends the knight at index meepleIndex in gb.Meeples
// home, for playerID, who has just placed a princess tile whose city holds
// it; the knight can be anyone's. It is done instead of placing a meeple or
// moving the fairy, and ends the meeple step as PlaceMeeple does.
func (gb *GameBoard) PrincessRemoveKnight(playerID string, meepleIndex int) error {
	if gb.State != GameStatePlaying {
		return fmt.Errorf("game is not in progress")
	}
	if !gb.IsPlayersTurn(playerID) {
		return fmt.Errorf("not your turn")
	}
	if gb.Turn.Phase != PhaseMeeple {
		return fmt.Errorf("the princess acts in the meeple step")
	}
	if gb.LastPlacedTile == nil || gb.pdTileSymbol(*gb.LastPlacedTile) != SymbolPrincess {
		return fmt.Errorf("the princess acts only on the turn her tile is placed")
	}
	if !slices.Contains(gb.ValidPrincessRemovals(), meepleIndex) {
		return fmt.Errorf("meeple %d isn't a knight in the princess's city", meepleIndex)
	}
	m := gb.Meeples[meepleIndex]
	s, err := gb.PrincessDragon()
	if err != nil {
		return err
	}
	if s.FairyMeeple != nil && *s.FairyMeeple == meepleIndex {
		s.FairyMeeple = nil
		if err := gb.savePrincessDragon(s); err != nil {
			return err
		}
	}
	gb.sendHome(m)
	gb.LastPlacedTile = nil
	gb.Turn.Phase = PhaseScore
	gb.ValidMeeplePlacements = nil
	gb.ValidMeepleSpots = nil
	return nil
}

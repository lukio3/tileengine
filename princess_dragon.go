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
//     be placed on a volcano tile.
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
//
// While the dragon moves, the turn is in PhaseDragon. Its position and
// the journey so far are saved with the game (PrincessDragon).
const (
	PrincessDragonExpansionID = "princess-dragon"
	PrincessDragonVersion     = 1

	// PhaseDragon is the step of a turn in which the dragon moves, after
	// a dragon tile is placed and before the meeple step.
	PhaseDragon TurnPhase = "dragon"

	// dragonJourneySteps is how far the dragon moves on a journey.
	dragonJourneySteps = 6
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
		Draw:           pdDraw,
		AfterPlace:     pdAfterPlace,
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
	return s.Dragon == nil && len(s.SetAside) == 0 && s.Journey == nil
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
	if _, ok := gb.tileMap[c]; !ok {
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
	if !gb.dragonCanEnter(s, to) {
		return nil, fmt.Errorf("the dragon has already been on that tile this journey")
	}

	for i, m := range gb.Meeples {
		if m.Active && m.Coord == to {
			m.Active = false
			if owner, ok := gb.Players[m.PlayerID]; ok {
				owner.Meeples++
			}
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
	gb.refreshMeepleMoves()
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

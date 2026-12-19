package tileengine

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
)

// Expansion is a set of extra tiles that a game can switch on by naming it
// in GameConfig.Expansions. A game that names no expansions never sees its
// tiles.
//
// Register an expansion once, at init time, with RegisterExpansion. Its
// tiles are checked like a catalog's, and must not share a key or tile ID
// with the base catalog or with another expansion in the same game.
type Expansion struct {
	// ID names the expansion in GameConfig.Expansions, for example "river".
	ID string
	// Version is the expansion's version, from 1. A saved game records the
	// version it was played with, and NewGame refuses a game that asks for a
	// version other than the registered one, so a game is never loaded
	// against rules or tiles it wasn't played with.
	Version int
	// Tiles are added to the base catalog when the expansion is on, keyed
	// and counted like a catalog's.
	Tiles map[string]Tile
	// MaxTileLookahead, if above 0, is the largest GameConfig.TileLookahead
	// the expansion works with; NewGame refuses a game that asks for more.
	MaxTileLookahead int
	// Rules are the expansion's own rules, if any.
	Rules ExpansionRules
}

// ExpansionRules are the points where an expansion's rules join the game.
// Each is optional. When a game has several expansions they run in the
// order GameConfig.Expansions lists them, and the first error wins.
//
// Deal, CanPlace and CanPlaceMeeple only check or set up; Draw, AfterPlace,
// TurnStart and FeatureScored act during play and may change the board, as
// each one's comment says. A game with no expansions runs none of them.
type ExpansionRules struct {
	// Deal runs once, in StartGame, after the turn order is drawn and
	// before any tile is dealt to a rack. It may rearrange gb.DrawPile and
	// put tiles on the board with PlaceStartTile. It must use no randomness
	// beyond the order of the pile it is given, so that the same seed always
	// gives the same game. If it returns an error, StartGame returns it and
	// the game doesn't start, so check everything before changing anything.
	Deal func(gb *GameBoard) error
	// CanPlace says whether tile, already turned to its rotation, may go at
	// coord once its edges match its neighbours. Return an error to refuse.
	// The engine asks it for every legal-move list as well as for the
	// placement itself, so the two always agree. It must not change the board.
	CanPlace func(gb *GameBoard, coord Coord, tile Tile) error
	// CanPlaceMeeple says whether playerID may put a meeple on zone
	// zoneIndex of the tile at coord, once the core rules allow it. Return
	// an error to refuse. It must not change the board.
	CanPlaceMeeple func(gb *GameBoard, playerID string, coord Coord, zoneIndex int) error

	// Draw runs each time a tile is taken off the draw pile for a rack,
	// with the tile's key. Return true to deal it as usual. Return false to
	// set it aside: it is already off the pile, it goes in no rack, and the
	// engine draws the next tile instead; keeping track of it (in
	// ExpansionState, say) is then up to the expansion. It may change the
	// board.
	Draw func(gb *GameBoard, tileKey string) (keep bool)
	// AfterPlace runs once a tile placed in a turn is on the board and the
	// turn has moved on to the meeple phase, with ValidMeeplePlacements
	// worked out. It may change the board, including the turn's phase, for
	// example to give the turn a step of its own before the meeple step. If
	// it returns an error, PlaceTile returns it and puts back the tile, the
	// rack, the draw pile, the turn and the expansion state as they were
	// before the placement, so check everything that can fail before
	// changing meeples or scores.
	AfterPlace func(gb *GameBoard, coord Coord, tile Tile) error
	// TurnStart runs each time play passes to the next player, as their
	// turn begins (not for the game's first turn, and not once the game has
	// ended). It may change the board. Scoring events it returns are listed
	// after that turn's own scoring in the scored result of EndTurn, the
	// call that passed play; DiscardUnplayableTile, which has no such
	// result, still scores them but can't list them.
	TurnStart func(gb *GameBoard, playerID string) []ScoringEvent
	// FeatureScored runs for each feature that is scored, during play
	// (final false) or at the end of the game (final true), after the
	// feature's own points are given and before its meeples go home, so
	// group.Meeples still lists them. It runs for every scored feature that
	// has a meeple on it, including one at game end that scores no points.
	// It may change scores; events it returns follow the feature's own.
	FeatureScored func(gb *GameBoard, group *FeatureGroup, final bool) []ScoringEvent
}

// ExpansionRef switches one expansion on in a GameConfig.
type ExpansionRef struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
}

// Ref is the ExpansionRef that switches e on at its current version.
func (e *Expansion) Ref() ExpansionRef {
	return ExpansionRef{ID: e.ID, Version: e.Version}
}

var expansionRegistry = make(map[string]*Expansion)

// ValidateExpansion checks an expansion the way RegisterExpansion does and
// returns the error instead of panicking.
func ValidateExpansion(e *Expansion) error {
	if e == nil {
		return fmt.Errorf("expansion is nil")
	}
	if e.ID == "" {
		return fmt.Errorf("expansion ID cannot be empty")
	}
	if e.Version < 1 {
		return fmt.Errorf("expansion '%s': version must be 1 or more, not %d", e.ID, e.Version)
	}
	if len(e.Tiles) == 0 {
		return fmt.Errorf("expansion '%s' has no tiles", e.ID)
	}
	if err := ValidateTileCatalog(e.Tiles, "expansion "+e.ID); err != nil {
		return err
	}
	return nil
}

// RegisterExpansion adds an expansion to the registry, replacing any
// registered under the same ID. Like RegisterTileCatalog, it panics if the
// expansion isn't valid, so call it from init; use ValidateExpansion first
// to get an error instead.
func RegisterExpansion(e *Expansion) {
	if err := ValidateExpansion(e); err != nil {
		panic(fmt.Sprintf("cannot register invalid expansion: %v", err))
	}
	expansionRegistry[e.ID] = e
}

// GetExpansion returns the registered expansion with this ID.
func GetExpansion(id string) (*Expansion, error) {
	e, ok := expansionRegistry[id]
	if !ok {
		return nil, fmt.Errorf("expansion '%s' not found", id)
	}
	return e, nil
}

// GetAllExpansionIDs returns the IDs of every registered expansion, sorted,
// for example to build a menu.
func GetAllExpansionIDs() []string {
	ids := make([]string, 0, len(expansionRegistry))
	for id := range expansionRegistry {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// gameExpansions returns the registered expansions cfg switches on, in the
// order it lists them, after checking that each is registered at the
// version asked for and listed once.
func gameExpansions(cfg GameConfig) ([]*Expansion, error) {
	if len(cfg.Expansions) == 0 {
		return nil, nil
	}
	out := make([]*Expansion, 0, len(cfg.Expansions))
	seen := make(map[string]bool, len(cfg.Expansions))
	for _, ref := range cfg.Expansions {
		if seen[ref.ID] {
			return nil, fmt.Errorf("expansion '%s' is listed more than once", ref.ID)
		}
		seen[ref.ID] = true
		e, err := GetExpansion(ref.ID)
		if err != nil {
			return nil, err
		}
		if ref.Version != e.Version {
			return nil, fmt.Errorf("expansion '%s': game asks for version %d, but version %d is registered", ref.ID, ref.Version, e.Version)
		}
		if e.MaxTileLookahead > 0 && cfg.TileLookahead > e.MaxTileLookahead {
			return nil, fmt.Errorf("expansion '%s' works with a TileLookahead of %d at most, not %d", ref.ID, e.MaxTileLookahead, cfg.TileLookahead)
		}
		out = append(out, e)
	}
	return out, nil
}

// CatalogFor returns the tiles a game with this config is played with: its
// base catalog plus the tiles of every expansion it switches on. With no
// expansions it is the registered base catalog itself, as
// MustGetTileCatalog(cfg.TileCatalogID).Tiles gives it.
//
// It returns an error if the catalog or an expansion isn't registered, an
// expansion's version differs from the registered one, an expansion is
// listed twice, or two tile sets share a tile key or tile ID. Use it to set
// GameBoard.TileCatalog after loading a saved game.
func CatalogFor(cfg GameConfig) (map[string]Tile, error) {
	base, err := GetTileCatalog(cfg.TileCatalogID)
	if err != nil {
		return nil, err
	}
	expansions, err := gameExpansions(cfg)
	if err != nil {
		return nil, err
	}
	if len(expansions) == 0 {
		return base.Tiles, nil
	}

	merged := make(map[string]Tile, len(base.Tiles))
	owner := make(map[string]string) // tile key or ID -> the tile set it came from
	claim := func(name, from string) error {
		if other, taken := owner[name]; taken && other != from {
			return fmt.Errorf("tile '%s' is in both %s and %s", name, other, from)
		}
		owner[name] = from
		return nil
	}
	baseName := "catalog " + base.ID
	for key, tile := range base.Tiles {
		merged[key] = tile
		owner[key] = baseName
		owner[tile.ID] = baseName
	}
	for _, e := range expansions {
		from := "expansion " + e.ID
		keys := make([]string, 0, len(e.Tiles))
		for key := range e.Tiles {
			keys = append(keys, key)
		}
		sort.Strings(keys) // so the same clash is always reported
		for _, key := range keys {
			if err := claim(key, from); err != nil {
				return nil, err
			}
			if err := claim(e.Tiles[key].ID, from); err != nil {
				return nil, err
			}
			merged[key] = e.Tiles[key]
		}
	}
	return merged, nil
}

// expansionRules returns the rules of the expansions this game uses, or an
// error if they can't be found (a saved game whose expansion is no longer
// registered at the version it was played with).
func (gb *GameBoard) expansionRules() ([]ExpansionRules, error) {
	if len(gb.Config.Expansions) == 0 {
		return nil, nil
	}
	expansions, err := gameExpansions(gb.Config)
	if err != nil {
		return nil, err
	}
	rules := make([]ExpansionRules, len(expansions))
	for i, e := range expansions {
		rules[i] = e.Rules
	}
	return rules, nil
}

// canPlace is fitsAt plus every expansion's CanPlace rule. Every placement
// check and legal-move list goes through it.
func (gb *GameBoard) canPlace(coord Coord, tile Tile) error {
	if err := gb.fitsAt(coord, tile); err != nil {
		return err
	}
	if len(gb.Config.Expansions) == 0 {
		return nil
	}
	rules, err := gb.expansionRules()
	if err != nil {
		return err
	}
	for _, r := range rules {
		if r.CanPlace == nil {
			continue
		}
		if err := r.CanPlace(gb, coord, tile); err != nil {
			return err
		}
	}
	return nil
}

// expansionsAllowMeeple asks every expansion's CanPlaceMeeple rule.
func (gb *GameBoard) expansionsAllowMeeple(playerID string, coord Coord, zoneIndex int) error {
	if len(gb.Config.Expansions) == 0 {
		return nil
	}
	rules, err := gb.expansionRules()
	if err != nil {
		return err
	}
	for _, r := range rules {
		if r.CanPlaceMeeple == nil {
			continue
		}
		if err := r.CanPlaceMeeple(gb, playerID, coord, zoneIndex); err != nil {
			return err
		}
	}
	return nil
}

// actingRules is expansionRules for hooks that can't report an error: a
// game whose expansions can't be found runs none of them.
func (gb *GameBoard) actingRules() []ExpansionRules {
	if len(gb.Config.Expansions) == 0 {
		return nil
	}
	rules, err := gb.expansionRules()
	if err != nil {
		return nil
	}
	return rules
}

// nextTile takes the next tile off the draw pile for a rack, asking every
// expansion's Draw rule and drawing again while one sets the tile aside. It
// reports false when the pile runs out, or when the next tile isn't in the
// catalog, which is left on the pile.
func (gb *GameBoard) nextTile() (Tile, bool) {
	rules := gb.actingRules()
	for len(gb.DrawPile) > 0 {
		key := gb.DrawPile[0]
		tile, ok := gb.TileCatalog[key]
		if !ok {
			return Tile{}, false
		}
		gb.DrawPile = gb.DrawPile[1:]
		keep := true
		for _, r := range rules {
			if r.Draw != nil && !r.Draw(gb, key) {
				keep = false
				break
			}
		}
		if keep {
			return tile, true
		}
	}
	return Tile{}, false
}

// placeSnapshot is what PlaceTile puts back if an AfterPlace rule fails.
type placeSnapshot struct {
	rack                  []Tile
	drawPile              []string
	tiles                 int
	turn                  Turn
	lastPlacedTile        *Coord
	validPlacements       map[string][]ValidPlacement
	validMeeplePlacements []int
	expansionState        map[string]json.RawMessage
}

func (gb *GameBoard) snapshotPlace(player *Player) *placeSnapshot {
	if len(gb.actingRules()) == 0 {
		return nil
	}
	s := &placeSnapshot{
		drawPile:              gb.DrawPile,
		tiles:                 len(gb.Tiles),
		turn:                  gb.Turn,
		lastPlacedTile:        gb.LastPlacedTile,
		validPlacements:       gb.ValidPlacements,
		validMeeplePlacements: gb.ValidMeeplePlacements,
	}
	if player != nil {
		s.rack = slices.Clone(player.TileRack)
	}
	if gb.ExpansionState != nil {
		s.expansionState = make(map[string]json.RawMessage, len(gb.ExpansionState))
		for k, v := range gb.ExpansionState {
			s.expansionState[k] = v
		}
	}
	return s
}

// afterPlace runs every expansion's AfterPlace rule for the tile just
// placed at coord, undoing the placement if one fails.
func (gb *GameBoard) afterPlace(coord Coord, tile Tile, player *Player, snap *placeSnapshot) error {
	for _, r := range gb.actingRules() {
		if r.AfterPlace == nil {
			continue
		}
		if err := r.AfterPlace(gb, coord, tile); err != nil {
			if snap != nil {
				if player != nil {
					player.TileRack = snap.rack
				}
				gb.DrawPile = snap.drawPile
				gb.Tiles = gb.Tiles[:snap.tiles]
				delete(gb.tileMap, coord)
				gb.Turn = snap.turn
				gb.LastPlacedTile = snap.lastPlacedTile
				gb.ValidPlacements = snap.validPlacements
				gb.ValidMeeplePlacements = snap.validMeeplePlacements
				gb.ExpansionState = snap.expansionState
			}
			return err
		}
	}
	return nil
}

// turnStart runs every expansion's TurnStart rule for the player whose
// turn is beginning, and keeps the events for EndTurn to report.
func (gb *GameBoard) turnStart(playerID string) {
	for _, r := range gb.actingRules() {
		if r.TurnStart != nil {
			gb.turnStartEvents = append(gb.turnStartEvents, r.TurnStart(gb, playerID)...)
		}
	}
}

// featureScored runs every expansion's FeatureScored rule for group.
func (gb *GameBoard) featureScored(group *FeatureGroup, final bool) []ScoringEvent {
	var events []ScoringEvent
	for _, r := range gb.actingRules() {
		if r.FeatureScored != nil {
			events = append(events, r.FeatureScored(gb, group, final)...)
		}
	}
	return events
}

// PlaceStartTile puts a tile from the draw pile on the board before the
// game starts, owned by no one: a start tile. It is for an expansion's Deal
// rule, or for a game that begins from a set position. tileID is the tile's
// key in the draw pile, and one copy of it is taken out of the pile.
// rotation is 0, 90, 180 or 270. The tile must fit where it goes, as any
// tile must; on an empty board it can go anywhere.
func (gb *GameBoard) PlaceStartTile(coord Coord, tileID string, rotation int) error {
	if gb.State != GameStateWaiting {
		return fmt.Errorf("start tiles go down before the game begins")
	}
	if rotation%90 != 0 || rotation < 0 || rotation >= 360 {
		return fmt.Errorf("rotation must be 0, 90, 180 or 270, not %d", rotation)
	}
	at := slices.Index(gb.DrawPile, tileID)
	if at == -1 {
		return fmt.Errorf("tile %s is not in the draw pile", tileID)
	}
	tile, ok := gb.TileCatalog[tileID]
	if !ok {
		return fmt.Errorf("tile ID not found: %s", tileID)
	}
	if gb.tileMap == nil {
		gb.RebuildTileMap()
	}
	tile = tile.Rotated(rotation)
	if err := gb.fitsAt(coord, tile); err != nil {
		return err
	}
	gb.DrawPile = slices.Delete(gb.DrawPile, at, at+1)
	placed := PlacedTile{Coord: coord, Tile: tile}
	gb.tileMap[coord] = placed
	gb.Tiles = append(gb.Tiles, placed)
	return nil
}

// LoadExpansionState decodes the state saved under the expansion ID id into
// v, which must be a pointer. It reports false, leaving v as it is, if
// nothing is saved under id.
func (gb *GameBoard) LoadExpansionState(id string, v any) (bool, error) {
	raw, ok := gb.ExpansionState[id]
	if !ok {
		return false, nil
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return true, fmt.Errorf("expansion '%s': can't read its saved state: %v", id, err)
	}
	return true, nil
}

// SaveExpansionState saves v as the state of the expansion ID id, replacing
// what was saved before. It is saved as JSON, so v must marshal and load
// back the same. A nil v removes the expansion's state, and the map itself
// when it is left empty, so the board saves as it did before.
func (gb *GameBoard) SaveExpansionState(id string, v any) error {
	if v == nil {
		delete(gb.ExpansionState, id)
		if len(gb.ExpansionState) == 0 {
			gb.ExpansionState = nil
		}
		return nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("expansion '%s': can't save its state: %v", id, err)
	}
	if gb.ExpansionState == nil {
		gb.ExpansionState = make(map[string]json.RawMessage)
	}
	gb.ExpansionState[id] = raw
	return nil
}

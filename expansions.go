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
	// Marks are the symbols drawn on its tiles that stand for its rules, such
	// as a vineyard, by tile ID, with where to draw each. TileMarks looks
	// them up.
	Marks map[string][]TileMark
	// Pieces are the kinds of piece each player gets when the expansion is
	// on, beside their ordinary meeples, if any. Two expansions in the same
	// game can't add the same kind.
	Pieces []PieceKind
	// ExtraMeeples is how many more ordinary meeples each player starts with
	// when the expansion is on.
	ExtraMeeples int
	// Rules are the expansion's own rules, if any.
	Rules ExpansionRules
}

// ExpansionRules are the points where an expansion's rules join the game.
// Each is optional. When a game has several expansions they run in the
// order GameConfig.Expansions lists them, and the first error wins.
//
// Some only check or list something and must not change the board; the
// others act during play and may, as each one's comment says. A game with no
// expansions runs none of them.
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
	// Adapt may give a tile that doesn't fit at coord, already turned to its
	// rotation, something that makes it fit, such as a bridge. It returns the
	// tile as it would then be, with true. The engine checks that it fits,
	// asks CanPlace about it, and puts it on the board that way, so its zones
	// can differ from the catalog's tile with the same ID. Keep the zones the
	// tile has in their order, and add any new one at the end. It is asked for
	// every legal-move list too, and must not change the board, nor the zones
	// of the tile it is given.
	Adapt func(gb *GameBoard, coord Coord, tile Tile) (Tile, bool)
	// CanPlaceMeeple says whether playerID may put a meeple on zone
	// zoneIndex of the tile at coord, once the core rules allow it. It is
	// asked about every kind of piece (see PieceKind). Return an error to
	// refuse. It must not change the board.
	CanPlaceMeeple func(gb *GameBoard, playerID string, coord Coord, zoneIndex int) error
	// MeepleTiles lists tiles on the board, besides the one just placed,
	// where the current player may put a meeple this turn. It is asked in
	// the meeple phase. On those tiles the usual rules still apply, and a
	// meeple may not go on a finished feature either. It must not change
	// the board.
	MeepleTiles func(gb *GameBoard) []Coord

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
	// turn begins (not for the game's first turn, not for an extra turn, not
	// for a player skipped because they have no tile left, and not once the
	// game has ended). It
	// may change the board. Scoring events it returns are listed
	// after that turn's own scoring in the scored result of EndTurn, the
	// call that passed play, or in the scored result of
	// DiscardUnplayableTile when that call passes it.
	TurnStart func(gb *GameBoard, playerID string) []ScoringEvent
	// FeatureScored runs for each feature that is scored, during play
	// (final false) or at the end of the game (final true), after the
	// feature's own points are given and before its meeples go home, so
	// group.Meeples still lists them. It runs for every scored feature that
	// has a meeple on it, including one at game end that scores no points.
	// It may change scores; events it returns follow the feature's own.
	FeatureScored func(gb *GameBoard, group *FeatureGroup, final bool) []ScoringEvent
	// FeaturePoints may change what a city, road or monastery scores. It
	// runs just before the points are given to the players with the most
	// meeples there, during play (final false) or at the end of the game
	// (final true), with the points the core rules give; it returns the
	// points to give instead. Several expansions' rules run in turn, each
	// given the last one's answer. A rule that adds points should leave a 0
	// at 0, so that a feature another rule made worthless stays so, whichever
	// order the game lists them in. A feature whose points it cuts to 0 still
	// gets its scoring event, with 0 points, during play and at the end. It
	// must not change the board, and may be asked about the same feature
	// more than once.
	FeaturePoints func(gb *GameBoard, group *FeatureGroup, final bool, points int) int
	// Spares says a finished or unfinished feature isn't to be scored, either
	// during play or at the end, and that the meeples on it stay where they
	// are. No piece may join them there. It must not change the board.
	Spares func(gb *GameBoard, group *FeatureGroup) bool
	// TieBreak may settle a tie for the most meeples in a feature that is
	// being scored, during play or at the end. It is given the players who
	// tie, in turn order, and returns those who still score, in the same
	// order; with none, all of them do. It must not change the board.
	TieBreak func(gb *GameBoard, group *FeatureGroup, tied []string) []string
	// MeepleStep runs each time a turn reaches its meeple step: after a
	// tile is placed and every AfterPlace rule has run, if the turn is then
	// in the meeple phase, and again whenever an expansion hands a turn
	// back to the meeple phase after a step of its own (such as the
	// dragon's journey), by calling ReachMeepleStep. It may change the
	// board, including the turn's phase, to give the turn another step
	// first. The meeple legal-move lists are worked out after it runs.
	MeepleStep func(gb *GameBoard)
	// Step is asked at each Stage of a turn, so an expansion can act there
	// or put a choice to a player first. To do that it returns wait true:
	// the turn then stays in PhaseStep until someone makes one of the moves
	// this expansion's Moves rule lists, after which Step is asked again at
	// the same stage, until it returns false. It is asked once for each time
	// the turn reaches the stage if it never waits. It may change the board,
	// and events it returns are listed with that turn's scoring; at
	// StagePlaced leave points to a later stage or to Do, since PlaceTile
	// has no events to return.
	Step func(gb *GameBoard, stage Stage) (wait bool, events []ScoringEvent)
	// Moves lists the expansion's own moves open now, in any phase (see
	// Move); the engine fills in each one's Expansion. Turn.Phase says where
	// the turn is, and in PhaseStep, where only the expansion that is waiting
	// is asked, Turn.Stage too: put the most harmless move first there. It is
	// asked often, and must not change the board.
	Moves func(gb *GameBoard) []Move
	// Do makes a move that Moves has just listed. It may change the board.
	// In the meeple step, a move made instead of placing a meeple should end
	// that step, as PlaceMeeple does. Check everything that can fail before
	// changing anything.
	Do func(gb *GameBoard, m Move) ([]ScoringEvent, error)
	// Holds says whether playerID still has a tile of this expansion's own to
	// place, one that never goes in a rack. Such a player keeps getting turns
	// once the draw pile and their rack are empty, and the game goes on until
	// no one holds one. With an empty rack the turn waits in PhasePlace for
	// one of the expansion's Moves, so say true only while there is one to
	// make. It must not change the board.
	Holds func(gb *GameBoard, playerID string) bool
	// ExtraTurn is asked once a turn's scoring is done, before play passes.
	// If any expansion says true, the same player takes a second turn at
	// once, as long as they have a tile to place: tile, meeple step and scoring, with
	// Turn.Extra set. It isn't asked again after that one, so there is never
	// a third, and TurnStart rules don't run for it. It may change the
	// expansion's own state, and every expansion is asked each time.
	ExtraTurn func(gb *GameBoard) bool
	// PiecePlaced runs once a player has put m, a meeple of any kind, on the
	// board, and PieceHome once m has been taken off it and given back,
	// for whatever reason. They may change the expansion's own state.
	PiecePlaced func(gb *GameBoard, m *Meeple)
	PieceHome   func(gb *GameBoard, m *Meeple)
	// BeforeFinal runs once, when the game ends, before unfinished features
	// and fields are scored. It may change the board, and add to players'
	// TotalScore, which holds what they scored during play by then. Scoring
	// events it returns go first in the final scoring.
	BeforeFinal func(gb *GameBoard) []ScoringEvent
	// GameEnd runs once, when the game ends, after every unfinished feature
	// and field is scored and before the winners are worked out. It may add
	// to players' TotalScore, for points that belong to no feature on the
	// board. Scoring events it returns go last in the final scoring.
	GameEnd func(gb *GameBoard) []ScoringEvent
}

// TileMark is a symbol on a tile that an expansion's rules go by. X and Y
// are in 0-100 on the unturned tile, from the bottom left, like a zone's.
type TileMark struct {
	Symbol TileSymbol `json:"symbol"`
	X      float64    `json:"x"`
	Y      float64    `json:"y"`
	// Value is the number written on it, if it has one.
	Value int `json:"value,omitempty"`
}

// TileMarks lists the symbols on the tile with this ID, whichever registered
// expansion it belongs to, so a front end can draw them. Tiles are the same
// in every game, so it needs asking once for each.
func TileMarks(tileID string) []TileMark {
	for _, id := range GetAllExpansionIDs() {
		if marks := expansionRegistry[id].Marks[tileID]; len(marks) > 0 {
			return slices.Clone(marks)
		}
	}
	return nil
}

// hasMark reports whether the tile with this ID carries symbol.
func (e *Expansion) hasMark(tileID string, symbol TileSymbol) bool {
	return slices.ContainsFunc(e.Marks[tileID], func(m TileMark) bool { return m.Symbol == symbol })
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
	for id := range e.Marks {
		if !hasTile(e.Tiles, id) {
			return fmt.Errorf("expansion '%s' has a mark on tile '%s', which isn't one of its tiles", e.ID, id)
		}
	}
	if err := validatePieceKinds(e.Pieces); err != nil {
		return fmt.Errorf("expansion '%s': %w", e.ID, err)
	}
	return nil
}

func hasTile(tiles map[string]Tile, id string) bool {
	for _, t := range tiles {
		if t.ID == id {
			return true
		}
	}
	return false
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
		for _, k := range e.Pieces {
			for _, other := range out {
				if slices.ContainsFunc(other.Pieces, func(o PieceKind) bool { return o.ID == k.ID }) {
					return nil, fmt.Errorf("piece kind '%s' is in both expansion '%s' and expansion '%s'", k.ID, other.ID, e.ID)
				}
			}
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

// asPlaced is tile as it would lie at coord: as it is if it fits, or as an
// expansion's Adapt rule makes it fit. It returns an error if it can't.
func (gb *GameBoard) asPlaced(coord Coord, tile Tile) (Tile, error) {
	err := gb.fitsAt(coord, tile)
	if err == nil {
		return tile, nil
	}
	if _, taken := gb.tileMap[coord]; taken {
		return tile, err
	}
	for _, r := range gb.actingRules() {
		if r.Adapt == nil {
			continue
		}
		if adapted, ok := r.Adapt(gb, coord, tile); ok && gb.fitsAt(coord, adapted) == nil {
			return adapted, nil
		}
	}
	return tile, err
}

// spared reports whether an expansion's Spares rule keeps group from being
// scored.
func (gb *GameBoard) spared(group *FeatureGroup) bool {
	for _, r := range gb.actingRules() {
		if r.Spares != nil && r.Spares(gb, group) {
			return true
		}
	}
	return false
}

// canPlace is asPlaced plus every expansion's CanPlace rule. Every placement
// check and legal-move list goes through it.
func (gb *GameBoard) canPlace(coord Coord, tile Tile) error {
	tile, err := gb.asPlaced(coord, tile)
	if err != nil {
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

// hasTile reports whether playerID has a tile to place: in their rack, or
// one an expansion says they hold.
func (gb *GameBoard) hasTile(playerID string) bool {
	if p := gb.Players[playerID]; p == nil {
		return false
	} else if len(p.TileRack) > 0 {
		return true
	}
	for _, r := range gb.actingRules() {
		if r.Holds != nil && r.Holds(gb, playerID) {
			return true
		}
	}
	return false
}

// noTilesLeft reports whether no player has a tile left to place.
func (gb *GameBoard) noTilesLeft() bool {
	for id := range gb.Players {
		if gb.hasTile(id) {
			return false
		}
	}
	return true
}

// placeOwnTile is for a move of an expansion's that places a tile of its own
// as the turn's tile, in the place phase, instead of one from the rack. The
// tile must fit. The turn then goes on as after any other tile.
func (gb *GameBoard) placeOwnTile(coord Coord, tile Tile) error {
	if err := gb.CanPlaceTileAt(coord, tile); err != nil {
		return err
	}
	return gb.layTile(coord, tile, nil, gb.snapshotPlace(nil))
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
	validMeepleSpots      []MeepleSpot
	expansionState        map[string]json.RawMessage
}

func (gb *GameBoard) snapshotPlace(player *Player) *placeSnapshot {
	if len(gb.actingRules()) == 0 {
		return nil
	}
	s := &placeSnapshot{
		drawPile:              slices.Clone(gb.DrawPile),
		tiles:                 len(gb.Tiles),
		turn:                  gb.Turn,
		lastPlacedTile:        gb.LastPlacedTile,
		validPlacements:       gb.ValidPlacements,
		validMeeplePlacements: gb.ValidMeeplePlacements,
		validMeepleSpots:      gb.ValidMeepleSpots,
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
	ran := false
	for _, r := range gb.actingRules() {
		if r.AfterPlace == nil {
			continue
		}
		ran = true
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
				gb.ValidMeepleSpots = snap.validMeepleSpots
				gb.ExpansionState = snap.expansionState
			}
			return err
		}
	}
	if gb.Turn.Phase == PhaseMeeple && (gb.hasMeepleStep() || gb.hasStep()) {
		gb.meepleStep()
		ran = true
	}
	if ran {
		gb.refreshMeepleMoves()
	}
	return nil
}

func (gb *GameBoard) hasMeepleStep() bool {
	for _, r := range gb.actingRules() {
		if r.MeepleStep != nil {
			return true
		}
	}
	return false
}

func (gb *GameBoard) meepleStep() {
	for _, r := range gb.actingRules() {
		if r.MeepleStep == nil {
			continue
		}
		r.MeepleStep(gb)
		if gb.Turn.Phase != PhaseMeeple {
			return // a rule gave the turn a step of its own first
		}
	}
	gb.step(StagePlaced, 0)
}

// ReachMeepleStep is for an expansion that gives a turn a step of its own
// before the meeple step (such as the dragon's journey): call it after
// setting the turn back to PhaseMeeple. It runs every expansion's
// MeepleStep rule, then their Step rules at StagePlaced, and works out the
// meeple legal-move lists again. A step taken through Step and Moves needs no
// such call.
func (gb *GameBoard) ReachMeepleStep() {
	if gb.Turn.Phase == PhaseMeeple {
		gb.meepleStep()
	}
	gb.refreshMeepleMoves()
}

// featurePoints runs every expansion's FeaturePoints rule for group.
func (gb *GameBoard) featurePoints(group *FeatureGroup, final bool, points int) int {
	for _, r := range gb.actingRules() {
		if r.FeaturePoints != nil {
			points = r.FeaturePoints(gb, group, final, points)
		}
	}
	return points
}

// refreshMeepleMoves works out the meeple legal-move lists again, for the
// meeple phase, after an expansion has changed the board or the turn.
func (gb *GameBoard) refreshMeepleMoves() {
	if gb.Turn.Phase != PhaseMeeple {
		gb.ValidMeeplePlacements = nil
		gb.ValidMeepleSpots = nil
		return
	}
	gb.ValidMeeplePlacements = gb.GetValidMeeplePlacementsForPlayer()
	gb.ValidMeepleSpots = gb.extraValidMeepleSpots()
}

// turnStart runs every expansion's TurnStart rule for the player whose
// turn is beginning, and keeps the events for EndTurn to report.
func (gb *GameBoard) turnStart(playerID string) {
	// Only this turn's: a caller passing play with AdvanceTurn alone never
	// collects them, and they mustn't pile up.
	gb.turnStartEvents = nil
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

// beforeFinal runs every expansion's BeforeFinal rule.
func (gb *GameBoard) beforeFinal() []ScoringEvent {
	var events []ScoringEvent
	for _, r := range gb.actingRules() {
		if r.BeforeFinal != nil {
			events = append(events, r.BeforeFinal(gb)...)
		}
	}
	return events
}

// gameEnd runs every expansion's GameEnd rule.
func (gb *GameBoard) gameEnd() []ScoringEvent {
	var events []ScoringEvent
	for _, r := range gb.actingRules() {
		if r.GameEnd != nil {
			events = append(events, r.GameEnd(gb)...)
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

// MeepleSpot is a zone of a tile on the board where a meeple may go.
type MeepleSpot struct {
	Coord     Coord `json:"coord"`
	ZoneIndex int   `json:"zoneIndex"`
}

// extraMeepleTiles lists the tiles, other than the one just placed, that
// the expansions' MeepleTiles rules open up this turn: each once, in the
// order the tiles were placed.
func (gb *GameBoard) extraMeepleTiles() []Coord {
	if gb.Turn.Phase != PhaseMeeple || gb.LastPlacedTile == nil {
		return nil
	}
	var asked map[Coord]bool
	for _, r := range gb.actingRules() {
		if r.MeepleTiles == nil {
			continue
		}
		for _, c := range r.MeepleTiles(gb) {
			if asked == nil {
				asked = make(map[Coord]bool)
			}
			asked[c] = true
		}
	}
	if len(asked) == 0 {
		return nil
	}
	var out []Coord
	for _, placed := range gb.Tiles {
		if asked[placed.Coord] && placed.Coord != *gb.LastPlacedTile {
			out = append(out, placed.Coord)
		}
	}
	return out
}

// isFeatureFinished reports whether a city, road or monastery is finished.
// Fields never are.
func (gb *GameBoard) isFeatureFinished(group *FeatureGroup) bool {
	switch group.Type {
	case FeatureCity:
		return gb.IsCityComplete(group)
	case FeatureRoad:
		return gb.IsRoadComplete(group)
	case FeatureMonastery:
		return gb.IsMonasteryComplete(group)
	}
	return false
}

// GetValidMeepleSpotsForPlayer lists every spot where the current player
// may put an ordinary meeple now: the zones
// GetValidMeeplePlacementsForPlayer gives on the tile just placed, then those
// on any other tile an expansion opens up this turn, in the order the tiles
// were placed. PlaceMeeple accepts exactly these.
func (gb *GameBoard) GetValidMeepleSpotsForPlayer() []MeepleSpot {
	if gb.State != GameStatePlaying || gb.Turn.Phase != PhaseMeeple {
		return nil
	}
	player, ok := gb.Players[gb.Turn.PlayerID]
	if !ok || player.Meeples <= 0 {
		return nil
	}
	return gb.openMeepleSpots()
}

// openMeepleSpots is GetValidMeepleSpotsForPlayer whatever pieces the
// player has in hand. Call it in the meeple phase.
func (gb *GameBoard) openMeepleSpots() []MeepleSpot {
	if gb.LastPlacedTile == nil {
		return nil
	}
	zones := gb.openMeepleZones()
	spots := make([]MeepleSpot, 0, len(zones))
	for _, z := range zones {
		spots = append(spots, MeepleSpot{Coord: *gb.LastPlacedTile, ZoneIndex: z})
	}
	spots = append(spots, gb.otherMeepleSpots()...)
	if len(spots) == 0 {
		return nil
	}
	return spots
}

// extraValidMeepleSpots is GetValidMeepleSpotsForPlayer when an expansion
// opens up other tiles, and nil otherwise, for the ValidMeepleSpots field.
func (gb *GameBoard) extraValidMeepleSpots() []MeepleSpot {
	if len(gb.extraMeepleTiles()) == 0 {
		return nil
	}
	return gb.GetValidMeepleSpotsForPlayer()
}

// otherMeepleSpots lists the legal spots on the tiles an expansion opens
// up, other than the one just placed, with one feature map for them all.
func (gb *GameBoard) otherMeepleSpots() []MeepleSpot {
	tiles := gb.extraMeepleTiles()
	if len(tiles) == 0 {
		return nil
	}
	groupOf := make(map[zoneRef]*FeatureGroup)
	finished := make(map[*FeatureGroup]bool)
	for _, g := range gb.featuresInBoardOrder() {
		for _, z := range g.Zones {
			groupOf[zoneRef{z.Coord, z.ZoneIndex}] = g
		}
	}
	var spots []MeepleSpot
	for _, c := range tiles {
		placed := gb.tileMap[c]
		for zi, zone := range placed.Tile.Zones {
			if zone.Type.closedToMeeples() {
				continue
			}
			g := groupOf[zoneRef{c, zi}]
			if g == nil || len(g.Meeples) > 0 {
				continue
			}
			done, seen := finished[g]
			if !seen {
				done = gb.isFeatureFinished(g)
				finished[g] = done
			}
			if done || gb.expansionsAllowMeeple(gb.Turn.PlayerID, c, zi) != nil {
				continue
			}
			spots = append(spots, MeepleSpot{Coord: c, ZoneIndex: zi})
		}
	}
	return spots
}

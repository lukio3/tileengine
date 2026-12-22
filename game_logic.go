package tileengine

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"slices"
	"sort"
	"strconv"
	"time"
)

const (
	FeatureCity      = "city"
	FeatureRoad      = "road"
	FeatureMonastery = "monastery"
	FeatureField     = "field"
	FeatureBlank     = "blank"
	// FeatureRiver is water running across tiles, as in the river expansion.
	// Its edges match only other river edges, so the river splits fields the
	// way a road does. A river never scores and no meeple may stand on one.
	FeatureRiver = "river"
	// FeatureFog is a tile whose every side matches whatever it touches,
	// like the fog tiles of the Smelly Swamp Man expansion. A fog zone covers
	// the whole tile. It never joins a feature, takes no meeple and scores
	// nothing; a city or road side that touches it counts as closed.
	FeatureFog = "fog"
	// FeatureTownHall is a tile a player puts down from their own supply in
	// the abbey and mayor expansion. It closes every side it touches the same
	// way fog does.
	FeatureTownHall = "townhall"
	// FeatureAcrobats and FeatureCircus are the sites of the big top
	// expansion, in the middle of a tile. Roads end at them. Only the
	// expansion's own moves put a meeple on one (see BigTopExpansion).
	FeatureAcrobats = "acrobats"
	FeatureCircus   = "circus"
	// FeatureTower is the foundation of a tower in the tower expansion, in the
	// middle of a tile. Roads end at it, and only the expansion's own moves
	// put a meeple on it.
	FeatureTower = "tower"
	// FeatureGreatCity is the inside of the great city of the count, king and
	// robber expansion, which stands on the board from the start. It is no
	// city to any rule, and only the expansion's own moves put a meeple there.
	FeatureGreatCity = "greatcity"
	MaxPlayers       = 5
)

type GameConfig struct {
	MaxPlayers          int    `json:"maxPlayers"`
	MeeplesPerPlayer    int    `json:"meeplesPerPlayer"`
	TileLookahead       int    `json:"tileLookahead"`
	ShowValidPlacements bool   `json:"showValidPlacements"`
	TileCatalogID       string `json:"tileCatalogId,omitempty"`
	// Scoring sets the points; nil means DefaultScoringRules.
	Scoring *ScoringRules `json:"scoring,omitempty"`
	// Expansions switches registered expansions on, in this order. Leave it
	// empty for a game with the base catalog only; it is then left out of
	// the saved JSON, as in saves made before expansions existed.
	Expansions []ExpansionRef `json:"expansions,omitempty"`
}

// ScoringRules is how many points each feature is worth. "Open" values apply
// at the end of the game to features that were never finished.
type ScoringRules struct {
	CityTile          int `json:"cityTile"`          // finished city, per tile
	CityShield        int `json:"cityShield"`        // finished city, per shield
	OpenCityTile      int `json:"openCityTile"`      // unfinished city, per tile
	OpenCityShield    int `json:"openCityShield"`    // unfinished city, per shield
	RoadTile          int `json:"roadTile"`          // finished road, per tile
	OpenRoadTile      int `json:"openRoadTile"`      // unfinished road, per tile
	Monastery         int `json:"monastery"`         // finished monastery (all 8 neighbours filled)
	OpenMonasteryTile int `json:"openMonasteryTile"` // unfinished monastery, per tile in its 3x3 square
	FieldCity         int `json:"fieldCity"`         // field, per finished city it touches
}

// DefaultScoringRules are the usual values for this family of games.
func DefaultScoringRules() ScoringRules {
	return ScoringRules{
		CityTile: 2, CityShield: 2,
		OpenCityTile: 1, OpenCityShield: 1,
		RoadTile: 1, OpenRoadTile: 1,
		Monastery: 9, OpenMonasteryTile: 1,
		FieldCity: 3,
	}
}

// scoring is the rules this game uses.
func (gb *GameBoard) scoring() ScoringRules {
	if gb.Config.Scoring != nil {
		return *gb.Config.Scoring
	}
	return DefaultScoringRules()
}

func DefaultGameConfig() GameConfig {
	return GameConfig{
		MaxPlayers:          5,
		MeeplesPerPlayer:    7,
		TileLookahead:       1,
		ShowValidPlacements: false,
		TileCatalogID:       StarterCatalogID,
	}
}

type Feature string

type BonusType string

const (
	BonusNone   BonusType = ""
	BonusShield BonusType = "shield" // on a city: scores extra, by the core rules
	// BonusTwoShields is two shields on one city.
	BonusTwoShields BonusType = "two_shields"
	// BonusInn marks a road with an inn beside it, and BonusCathedral a
	// city with a cathedral. The core rules only carry them: what they
	// score is up to the expansion whose tiles have them. An inn beside
	// more than one of a tile's roads is on each of those roads' zones, at
	// the same position.
	BonusInn       BonusType = "inn"
	BonusCathedral BonusType = "cathedral"
	// BonusWine, BonusGrain and BonusCloth mark a city with goods in it, for
	// whoever finishes it. The core rules only carry them too.
	BonusWine  BonusType = "wine"
	BonusGrain BonusType = "grain"
	BonusCloth BonusType = "cloth"
	// BonusShrine marks a monastery zone as a shrine, which plays the same but
	// contends with the monasteries near it (see CountKingExpansion).
	BonusShrine BonusType = "shrine"
	// BonusBridge marks a road that runs over a bridge, put on the tile as it
	// was placed (see BridgesCastlesExpansion). No tile in a catalog has one.
	BonusBridge BonusType = "bridge"
)

// ZoneBonus is something drawn on a zone that can change what its feature
// scores (a shield, an inn or a cathedral) or what it gives (goods), with its
// own position.
// When present, X and Y are in 0-100 (same convention as FeatureZone).
type ZoneBonus struct {
	Type BonusType `json:"type"`
	X    float64   `json:"x"`
	Y    float64   `json:"y"`
}

const (
	North  = "N"
	East   = "E"
	South  = "S"
	West   = "W"
	Center = "C"
)

type TileID string

type Direction string

var Opposite = map[Direction]Direction{
	North: South,
	East:  West,
	South: North,
	West:  East,
}

type EdgeSegment string

const (
	// Full edges
	NorthFull EdgeSegment = "NorthFull"
	EastFull  EdgeSegment = "EastFull"
	SouthFull EdgeSegment = "SouthFull"
	WestFull  EdgeSegment = "WestFull"

	// North edge segments
	NorthWest EdgeSegment = "NorthWest"
	NorthMid  EdgeSegment = "NorthMid"
	NorthEast EdgeSegment = "NorthEast"

	// East edge segments
	EastNorth EdgeSegment = "EastNorth"
	EastMid   EdgeSegment = "EastMid"
	EastSouth EdgeSegment = "EastSouth"

	// South edge segments
	SouthEast EdgeSegment = "SouthEast"
	SouthMid  EdgeSegment = "SouthMid"
	SouthWest EdgeSegment = "SouthWest"

	// West edge segments
	WestNorth EdgeSegment = "WestNorth"
	WestMid   EdgeSegment = "WestMid"
	WestSouth EdgeSegment = "WestSouth"

	// Halves of a full edge, for a side that shows one feature all along but
	// where two separate zones of the tile meet. To its neighbour such a side
	// is no different from a full one: a tile with a full side of the same
	// feature fits beside it, and joins the two zones. Two such sides facing
	// each other join half to half, and stay apart. A side has both halves or
	// neither, of the same feature.
	NorthHalfWest EdgeSegment = "NorthHalfWest"
	NorthHalfEast EdgeSegment = "NorthHalfEast"
	EastHalfNorth EdgeSegment = "EastHalfNorth"
	EastHalfSouth EdgeSegment = "EastHalfSouth"
	SouthHalfWest EdgeSegment = "SouthHalfWest"
	SouthHalfEast EdgeSegment = "SouthHalfEast"
	WestHalfNorth EdgeSegment = "WestHalfNorth"
	WestHalfSouth EdgeSegment = "WestHalfSouth"
)

var OppositeSegments = map[EdgeSegment]EdgeSegment{
	NorthFull: SouthFull,
	EastFull:  WestFull,
	SouthFull: NorthFull,
	WestFull:  EastFull,
	NorthWest: SouthWest,
	NorthMid:  SouthMid,
	NorthEast: SouthEast,
	EastNorth: WestNorth,
	EastMid:   WestMid,
	EastSouth: WestSouth,
	SouthEast: NorthEast,
	SouthMid:  NorthMid,
	SouthWest: NorthWest,
	WestNorth: EastNorth,
	WestMid:   EastMid,
	WestSouth: EastSouth,

	NorthHalfWest: SouthHalfWest,
	NorthHalfEast: SouthHalfEast,
	EastHalfNorth: WestHalfNorth,
	EastHalfSouth: WestHalfSouth,
	SouthHalfWest: NorthHalfWest,
	SouthHalfEast: NorthHalfEast,
	WestHalfNorth: EastHalfNorth,
	WestHalfSouth: EastHalfSouth,
}

var edgeSegmentToDirection = map[EdgeSegment]Direction{
	// North edges
	NorthFull:     North,
	NorthWest:     North,
	NorthMid:      North,
	NorthEast:     North,
	NorthHalfWest: North,
	NorthHalfEast: North,
	// East edges
	EastFull:      East,
	EastNorth:     East,
	EastMid:       East,
	EastSouth:     East,
	EastHalfNorth: East,
	EastHalfSouth: East,
	// South edges
	SouthFull:     South,
	SouthWest:     South,
	SouthMid:      South,
	SouthEast:     South,
	SouthHalfWest: South,
	SouthHalfEast: South,
	// West edges
	WestFull:      West,
	WestNorth:     West,
	WestMid:       West,
	WestSouth:     West,
	WestHalfNorth: West,
	WestHalfSouth: West,
}

func (es EdgeSegment) BaseDirection() Direction {
	switch es {
	case NorthFull, NorthWest, NorthMid, NorthEast, NorthHalfWest, NorthHalfEast:
		return North
	case EastFull, EastNorth, EastMid, EastSouth, EastHalfNorth, EastHalfSouth:
		return East
	case SouthFull, SouthWest, SouthMid, SouthEast, SouthHalfEast, SouthHalfWest:
		return South
	case WestFull, WestNorth, WestMid, WestSouth, WestHalfNorth, WestHalfSouth:
		return West
	}
	return edgeSegmentToDirection[es]
}

// alsoJoins lists the segments across the side that seg joins besides its
// opposite: a full edge joins both halves of a split one, and a half joins a
// full edge.
func alsoJoins(seg EdgeSegment) (a, b EdgeSegment) {
	switch seg {
	case NorthFull:
		return SouthHalfWest, SouthHalfEast
	case EastFull:
		return WestHalfNorth, WestHalfSouth
	case SouthFull:
		return NorthHalfWest, NorthHalfEast
	case WestFull:
		return EastHalfNorth, EastHalfSouth
	case NorthHalfWest, NorthHalfEast:
		return SouthFull, SouthFull
	case EastHalfNorth, EastHalfSouth:
		return WestFull, WestFull
	case SouthHalfWest, SouthHalfEast:
		return NorthFull, NorthFull
	case WestHalfNorth, WestHalfSouth:
		return EastFull, EastFull
	}
	return "", ""
}

// joinedTo reports whether any of edges, on the tile across the side, joins
// seg.
func joinedTo(seg EdgeSegment, edges []EdgeSegment) bool {
	across := opposite(seg)
	a, b := alsoJoins(seg)
	for _, e := range edges {
		if e == across || a != "" && (e == a || e == b) {
			return true
		}
	}
	return false
}

// opposite is OppositeSegments[seg] without a map lookup.
func opposite(seg EdgeSegment) EdgeSegment {
	switch seg {
	case NorthFull:
		return SouthFull
	case EastFull:
		return WestFull
	case SouthFull:
		return NorthFull
	case WestFull:
		return EastFull
	case NorthWest:
		return SouthWest
	case NorthMid:
		return SouthMid
	case NorthEast:
		return SouthEast
	case EastNorth:
		return WestNorth
	case EastMid:
		return WestMid
	case EastSouth:
		return WestSouth
	case SouthEast:
		return NorthEast
	case SouthMid:
		return NorthMid
	case SouthWest:
		return NorthWest
	case WestNorth:
		return EastNorth
	case WestMid:
		return EastMid
	case WestSouth:
		return EastSouth
	}
	return OppositeSegments[seg]
}

// oppositeSide is Opposite[d] without a map lookup.
func oppositeSide(d Direction) Direction {
	switch d {
	case North:
		return South
	case East:
		return West
	case South:
		return North
	case West:
		return East
	}
	return Opposite[d]
}

// quarterTurn is where each half of a split side goes when the tile turns 90
// degrees clockwise.
var quarterTurn = map[EdgeSegment]EdgeSegment{
	NorthHalfWest: EastHalfNorth,
	NorthHalfEast: EastHalfSouth,
	EastHalfNorth: SouthHalfEast,
	EastHalfSouth: SouthHalfWest,
	SouthHalfEast: WestHalfSouth,
	SouthHalfWest: WestHalfNorth,
	WestHalfNorth: NorthHalfEast,
	WestHalfSouth: NorthHalfWest,
}

func RotateSegment(seg EdgeSegment, degrees int) EdgeSegment {
	rotation := (degrees%360 + 360) % 360
	if rotation == 0 {
		return seg
	}

	switch seg {
	case NorthHalfWest, NorthHalfEast, EastHalfNorth, EastHalfSouth, SouthHalfWest, SouthHalfEast, WestHalfNorth, WestHalfSouth:
		for ; rotation > 0; rotation -= 90 {
			seg = quarterTurn[seg]
		}
		return seg
	}
	switch rotation {
	case 90:
		switch seg {
		case NorthFull:
			return EastFull
		case EastFull:
			return SouthFull
		case SouthFull:
			return WestFull
		case WestFull:
			return NorthFull
		case NorthWest:
			return EastNorth
		case NorthMid:
			return EastMid
		case NorthEast:
			return EastSouth
		case EastNorth:
			return SouthEast
		case EastMid:
			return SouthMid
		case EastSouth:
			return SouthWest
		case SouthEast:
			return WestSouth
		case SouthMid:
			return WestMid
		case SouthWest:
			return WestNorth
		case WestNorth:
			return NorthEast
		case WestMid:
			return NorthMid
		case WestSouth:
			return NorthWest
		}
	case 180:
		switch seg {
		case NorthFull:
			return SouthFull
		case EastFull:
			return WestFull
		case SouthFull:
			return NorthFull
		case WestFull:
			return EastFull
		case NorthWest:
			return SouthEast
		case NorthMid:
			return SouthMid
		case NorthEast:
			return SouthWest
		case EastNorth:
			return WestSouth
		case EastMid:
			return WestMid
		case EastSouth:
			return WestNorth
		case SouthEast:
			return NorthWest
		case SouthMid:
			return NorthMid
		case SouthWest:
			return NorthEast
		case WestNorth:
			return EastSouth
		case WestMid:
			return EastMid
		case WestSouth:
			return EastNorth
		}
	case 270:
		switch seg {
		case NorthFull:
			return WestFull
		case EastFull:
			return NorthFull
		case SouthFull:
			return EastFull
		case WestFull:
			return SouthFull
		case NorthWest:
			return WestSouth
		case NorthMid:
			return WestMid
		case NorthEast:
			return WestNorth
		case EastNorth:
			return NorthWest
		case EastMid:
			return NorthMid
		case EastSouth:
			return NorthEast
		case SouthEast:
			return EastNorth
		case SouthMid:
			return EastMid
		case SouthWest:
			return EastSouth
		case WestNorth:
			return SouthWest
		case WestMid:
			return SouthMid
		case WestSouth:
			return SouthEast
		}
	}
	return seg
}

type Coord struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func (c Coord) Neighbors() map[Direction]Coord {
	return map[Direction]Coord{
		North: {c.X, c.Y + 1},
		East:  {c.X + 1, c.Y},
		South: {c.X, c.Y - 1},
		West:  {c.X - 1, c.Y},
	}
}

// neighbor is the coordinate next to c in direction d, without the map
// that Neighbors builds.
func (c Coord) neighbor(d Direction) Coord {
	switch d {
	case North:
		return Coord{c.X, c.Y + 1}
	case East:
		return Coord{c.X + 1, c.Y}
	case South:
		return Coord{c.X, c.Y - 1}
	case West:
		return Coord{c.X - 1, c.Y}
	}
	return c
}

// sides lists the four directions in a fixed order.
var sides = [4]Direction{North, East, South, West}

func CoordKey(c Coord) string {
	return strconv.Itoa(c.X) + "," + strconv.Itoa(c.Y)
}

// zoneRef identifies one zone of one placed tile; it is the map key the
// engine uses internally in place of the zoneKey string.
type zoneRef struct {
	c    Coord
	zone int
}

// ValidPlacement represents a valid placement position for a tile with its valid rotations
type ValidPlacement struct {
	Coord     Coord `json:"coord"`
	Rotations []int `json:"rotations"` // Valid rotation angles [0, 90, 180, 270]
}

type FeatureZone struct {
	Type   Feature       `json:"type"`
	Edges  []EdgeSegment `json:"edges"`
	Center bool          `json:"center"`
	Bonus  *ZoneBonus    `json:"bonus,omitempty"` // nil = no bonus; when set, has type and position
	X      float64       `json:"x"`               // X coordinate as percentage (0-100), 0 is left edge (meeple)
	Y      float64       `json:"y"`               // Y coordinate as percentage (0-100), 0 is bottom edge (meeple)
}

type Meeple struct {
	PlayerID  string `json:"playerId"`
	ZoneIndex int    `json:"zoneIndex"`
	Coord     Coord  `json:"coord"`
	Type      string `json:"type"` // OrdinaryMeeple, or the ID of an expansion's PieceKind
	Active    bool   `json:"active"`
}

type Tile struct {
	ID       string        `json:"id"`
	Zones    []FeatureZone `json:"zones"`
	Rotation int           `json:"rotation"`
	Bonus    BonusType     `json:"bonus"`
	// Count is how many of it are in the draw pile. 0 means 1, and a negative
	// count means none: an expansion's rules put it into play themselves.
	Count int `json:"-"`
}

type PlacedTile struct {
	Coord    Coord  `json:"coord"`
	Tile     Tile   `json:"tile"`
	PlacedBy string `json:"placedBy,omitempty"`
}

type PlayerType string

const (
	PlayerTypeHuman PlayerType = "human"
)

type Player struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Type        PlayerType `json:"type"`
	Color       string     `json:"color"`
	InGameScore int        `json:"inGameScore"` // Accumulates during gameplay
	TotalScore  int        `json:"totalScore"`  // InGameScore + end-game points
	Meeples     int        `json:"meeples"`     // ordinary meeples in hand
	TileRack    []Tile     `json:"tileRack"`
	// Supply is the pieces in hand of each PieceKind the game's expansions
	// add, by the kind's ID. StartGame fills it; it is left out of the JSON
	// in a game without any, so those save exactly as before.
	Supply map[string]int `json:"supply,omitempty"`
}

type TurnPhase string

const (
	PhaseDraw   TurnPhase = "draw"
	PhasePlace  TurnPhase = "place"
	PhaseMeeple TurnPhase = "meeple"
	PhaseScore  TurnPhase = "score"
	PhaseEnd    TurnPhase = "end"
)

type Turn struct {
	PlayerID string    `json:"playerId"`
	Phase    TurnPhase `json:"phase"`
	// Stage and StageAt are set in PhaseStep only: the point the turn has
	// reached, and which of the game's expansions, by its place in
	// GameConfig.Expansions, is waiting for a choice.
	Stage   Stage `json:"stage,omitempty"`
	StageAt int   `json:"stageAt,omitempty"`
	// Extra is set during a second turn in a row for the same player, which
	// an expansion gave them.
	Extra bool `json:"extra,omitempty"`
}

type GameState string

const (
	GameStateWaiting  GameState = "waiting"
	GameStatePlaying  GameState = "playing"
	GameStateFinished GameState = "finished"
)

type GameBoard struct {
	State          GameState            `json:"state"`
	Tiles          []PlacedTile         `json:"tiles"`
	Meeples        []*Meeple            `json:"meeples"`
	Players        map[string]*Player   `json:"players"`
	Turn           Turn                 `json:"turn"`
	Order          []string             `json:"order"`
	Index          int                  `json:"index"`
	tileMap        map[Coord]PlacedTile `json:"-"`
	DrawPile       []string             `json:"drawPile"`
	ScoredFeatures map[string]bool      `json:"-"`
	CreatorID      string               `json:"creatorId"`
	CreatorName    string               `json:"creatorName,omitempty"` // set when creator leaves player slot so they can rejoin with same name
	Config         GameConfig           `json:"config"`
	LastPlacedTile *Coord               `json:"lastPlacedTile"`
	TurnStartTime  *time.Time           `json:"turnStartTime,omitempty"`
	Winners        []string             `json:"winners,omitempty"`
	// TilesLeft is how many tiles are still to come: the draw pile, and any
	// an expansion has set aside to come back later. GameStateResponse
	// fills it in, and leaves DrawPile out, so players can't read the order
	// the tiles will come in.
	TilesLeft             int                         `json:"tilesLeft,omitempty"`
	TileCatalog           map[string]Tile             `json:"-"` // Not saved: set it from CatalogFor(Config) after loading
	ValidPlacements       map[string][]ValidPlacement `json:"validPlacements,omitempty"`
	ValidMeeplePlacements []int                       `json:"validMeeplePlacements,omitempty"`
	// ValidMeepleSpots lists every spot where the current player may put a
	// meeple, on any tile, when an expansion lets them use tiles other than
	// the one just placed this turn. It is empty otherwise, and then
	// ValidMeeplePlacements says it all.
	ValidMeepleSpots []MeepleSpot `json:"validMeepleSpots,omitempty"`
	// The princess and dragon expansion's moves open to players now, so a
	// client needn't work them out: the directions the dragon may step in
	// (its journey's mover, in ExpansionState, moves it), the current
	// player's meeples the fairy may move beside, and the knights the
	// princess just placed may send home (both as indexes in Meeples). Like
	// Winners, GameStateResponse fills them in; they aren't kept on the
	// board itself. The methods ValidDragonMoves, ValidFairyMoves and
	// ValidPrincessRemovals give the same lists on the live board.
	DragonMoves      []Direction `json:"validDragonMoves,omitempty"`
	FairyMoves       []int       `json:"validFairyMoves,omitempty"`
	PrincessRemovals []int       `json:"validPrincessRemovals,omitempty"`
	// The Smelly Swamp Man's choices, filled in the same way: where the
	// current player may put him in his own step (ValidSwampManSpots), and
	// where they may move him instead of a meeple (ValidSwampManMoves).
	SwampManSpots []MeepleSpot `json:"validSwampManSpots,omitempty"`
	SwampManMoves []MeepleSpot `json:"validSwampManMoves,omitempty"`
	// PiecePlacements is where the current player may put each kind of
	// piece an expansion adds (ValidPiecePlacements), filled in the same
	// way. ValidMeeplePlacements and ValidMeepleSpots are for ordinary
	// meeples only, so a player may have moves here when those are empty.
	PiecePlacements map[string][]MeepleSpot `json:"validPiecePlacements,omitempty"`
	// Moves is the other moves the game's expansions offer now (ValidMoves),
	// filled in the same way.
	Moves []Move `json:"validMoves,omitempty"`
	// ExpansionState is each expansion's own saved state, keyed by
	// expansion ID, for expansions whose rules keep track of something
	// beyond tiles and meeples. Expansions read and write it with
	// LoadExpansionState and SaveExpansionState. It is left out of the JSON
	// when empty, so games that don't use it save exactly as before.
	ExpansionState  map[string]json.RawMessage `json:"expansionState,omitempty"`
	rng             *rand.Rand                 `json:"-"` // Optional RNG for deterministic testing
	dealtPile       []string                   `json:"-"` // the pile as NewGameBoardWithConfig dealt it, so SetRNG can tell it was not changed
	turnStartEvents []ScoringEvent             // TurnStart scoring waiting for EndTurn to report it
}

// FeatureGroup represents a single connected feature (e.g., a city or road)
type FeatureGroup struct {
	ID       string  // unique identifier for the feature
	Type     Feature // city, road, etc.
	Zones    []FeatureZoneCoord
	Meeples  []*Meeple
	Complete bool
}

// FeatureZoneCoord identifies a specific zone on a specific tile
// (e.g., zone index 0 at coordinate (0,0))
type FeatureZoneCoord struct {
	Coord     Coord
	ZoneIndex int
	TileID    TileID
}

// FeatureMap holds all identified feature groups on the board
type FeatureMap map[string]*FeatureGroup

// ScoringEvent interface - all scoring events implement this
type ScoringEvent interface {
	GetPlayerID() string
	GetPlayerName() string
	GetPoints() int
	GetFeatureType() string // Returns 'completed_city', 'incomplete_road', 'field', etc.
	GetFeatureZones() []FeatureZoneCoord
	GetMeepleCoord() Coord
	GetMeepleZoneIndex() int
	isScoringEvent() // private method to seal interface
}

// Completed feature events
type CompletedCityScoringEvent struct {
	PlayerID        string
	PlayerName      string
	Points          int
	FeatureZones    []FeatureZoneCoord
	MeepleCoord     Coord
	MeepleZoneIndex int
}

func (c *CompletedCityScoringEvent) GetPlayerID() string                 { return c.PlayerID }
func (c *CompletedCityScoringEvent) GetPlayerName() string               { return c.PlayerName }
func (c *CompletedCityScoringEvent) GetPoints() int                      { return c.Points }
func (c *CompletedCityScoringEvent) GetFeatureType() string              { return "completed_city" }
func (c *CompletedCityScoringEvent) GetFeatureZones() []FeatureZoneCoord { return c.FeatureZones }
func (c *CompletedCityScoringEvent) GetMeepleCoord() Coord               { return c.MeepleCoord }
func (c *CompletedCityScoringEvent) GetMeepleZoneIndex() int             { return c.MeepleZoneIndex }
func (c *CompletedCityScoringEvent) isScoringEvent()                     {}

type CompletedRoadScoringEvent struct {
	PlayerID        string
	PlayerName      string
	Points          int
	FeatureZones    []FeatureZoneCoord
	MeepleCoord     Coord
	MeepleZoneIndex int
}

func (r *CompletedRoadScoringEvent) GetPlayerID() string                 { return r.PlayerID }
func (r *CompletedRoadScoringEvent) GetPlayerName() string               { return r.PlayerName }
func (r *CompletedRoadScoringEvent) GetPoints() int                      { return r.Points }
func (r *CompletedRoadScoringEvent) GetFeatureType() string              { return "completed_road" }
func (r *CompletedRoadScoringEvent) GetFeatureZones() []FeatureZoneCoord { return r.FeatureZones }
func (r *CompletedRoadScoringEvent) GetMeepleCoord() Coord               { return r.MeepleCoord }
func (r *CompletedRoadScoringEvent) GetMeepleZoneIndex() int             { return r.MeepleZoneIndex }
func (r *CompletedRoadScoringEvent) isScoringEvent()                     {}

type CompletedMonasteryScoringEvent struct {
	PlayerID        string
	PlayerName      string
	Points          int
	FeatureZones    []FeatureZoneCoord
	MeepleCoord     Coord
	MeepleZoneIndex int
}

func (m *CompletedMonasteryScoringEvent) GetPlayerID() string                 { return m.PlayerID }
func (m *CompletedMonasteryScoringEvent) GetPlayerName() string               { return m.PlayerName }
func (m *CompletedMonasteryScoringEvent) GetPoints() int                      { return m.Points }
func (m *CompletedMonasteryScoringEvent) GetFeatureType() string              { return "completed_monastery" }
func (m *CompletedMonasteryScoringEvent) GetFeatureZones() []FeatureZoneCoord { return m.FeatureZones }
func (m *CompletedMonasteryScoringEvent) GetMeepleCoord() Coord               { return m.MeepleCoord }
func (m *CompletedMonasteryScoringEvent) GetMeepleZoneIndex() int             { return m.MeepleZoneIndex }
func (m *CompletedMonasteryScoringEvent) isScoringEvent()                     {}

// Incomplete feature events (end-game)
type IncompleteCityScoringEvent struct {
	PlayerID        string
	PlayerName      string
	Points          int
	FeatureZones    []FeatureZoneCoord
	MeepleCoord     Coord
	MeepleZoneIndex int
}

func (c *IncompleteCityScoringEvent) GetPlayerID() string                 { return c.PlayerID }
func (c *IncompleteCityScoringEvent) GetPlayerName() string               { return c.PlayerName }
func (c *IncompleteCityScoringEvent) GetPoints() int                      { return c.Points }
func (c *IncompleteCityScoringEvent) GetFeatureType() string              { return "incomplete_city" }
func (c *IncompleteCityScoringEvent) GetFeatureZones() []FeatureZoneCoord { return c.FeatureZones }
func (c *IncompleteCityScoringEvent) GetMeepleCoord() Coord               { return c.MeepleCoord }
func (c *IncompleteCityScoringEvent) GetMeepleZoneIndex() int             { return c.MeepleZoneIndex }
func (c *IncompleteCityScoringEvent) isScoringEvent()                     {}

type IncompleteRoadScoringEvent struct {
	PlayerID        string
	PlayerName      string
	Points          int
	FeatureZones    []FeatureZoneCoord
	MeepleCoord     Coord
	MeepleZoneIndex int
}

func (r *IncompleteRoadScoringEvent) GetPlayerID() string                 { return r.PlayerID }
func (r *IncompleteRoadScoringEvent) GetPlayerName() string               { return r.PlayerName }
func (r *IncompleteRoadScoringEvent) GetPoints() int                      { return r.Points }
func (r *IncompleteRoadScoringEvent) GetFeatureType() string              { return "incomplete_road" }
func (r *IncompleteRoadScoringEvent) GetFeatureZones() []FeatureZoneCoord { return r.FeatureZones }
func (r *IncompleteRoadScoringEvent) GetMeepleCoord() Coord               { return r.MeepleCoord }
func (r *IncompleteRoadScoringEvent) GetMeepleZoneIndex() int             { return r.MeepleZoneIndex }
func (r *IncompleteRoadScoringEvent) isScoringEvent()                     {}

type IncompleteMonasteryScoringEvent struct {
	PlayerID        string
	PlayerName      string
	Points          int
	FeatureZones    []FeatureZoneCoord
	MeepleCoord     Coord
	MeepleZoneIndex int
}

func (m *IncompleteMonasteryScoringEvent) GetPlayerID() string                 { return m.PlayerID }
func (m *IncompleteMonasteryScoringEvent) GetPlayerName() string               { return m.PlayerName }
func (m *IncompleteMonasteryScoringEvent) GetPoints() int                      { return m.Points }
func (m *IncompleteMonasteryScoringEvent) GetFeatureType() string              { return "incomplete_monastery" }
func (m *IncompleteMonasteryScoringEvent) GetFeatureZones() []FeatureZoneCoord { return m.FeatureZones }
func (m *IncompleteMonasteryScoringEvent) GetMeepleCoord() Coord               { return m.MeepleCoord }
func (m *IncompleteMonasteryScoringEvent) GetMeepleZoneIndex() int             { return m.MeepleZoneIndex }
func (m *IncompleteMonasteryScoringEvent) isScoringEvent()                     {}

// Field event (only at end-game)
type FieldScoringEvent struct {
	PlayerID        string
	PlayerName      string
	Points          int
	FeatureZones    []FeatureZoneCoord
	TouchedCities   []*FeatureGroup
	MeepleCoord     Coord
	MeepleZoneIndex int
}

func (f *FieldScoringEvent) GetPlayerID() string                 { return f.PlayerID }
func (f *FieldScoringEvent) GetPlayerName() string               { return f.PlayerName }
func (f *FieldScoringEvent) GetPoints() int                      { return f.Points }
func (f *FieldScoringEvent) GetFeatureType() string              { return "field" }
func (f *FieldScoringEvent) GetFeatureZones() []FeatureZoneCoord { return f.FeatureZones }
func (f *FieldScoringEvent) GetMeepleCoord() Coord               { return f.MeepleCoord }
func (f *FieldScoringEvent) GetMeepleZoneIndex() int             { return f.MeepleZoneIndex }
func (f *FieldScoringEvent) isScoringEvent()                     {}

// RebuildFeatureMap scans the board and builds up connected features
func (gb *GameBoard) RebuildFeatureMap() FeatureMap {
	groups := gb.featuresInBoardOrder()
	featureMap := make(FeatureMap, len(groups))
	for _, group := range groups {
		featureMap[group.ID] = group
	}
	return featureMap
}

// featuresInBoardOrder is RebuildFeatureMap as a list, in a fixed order:
// by the first zone of each feature in tile placement order, then zone
// order. Scoring walks this list, so a turn that scores several features
// always reports them in the same order.
func (gb *GameBoard) featuresInBoardOrder() []*FeatureGroup {
	var groups []*FeatureGroup
	groupOf := make(map[zoneRef]*FeatureGroup, len(gb.Tiles)*4)

	for _, placed := range gb.Tiles {
		for zoneIndex, zone := range placed.Tile.Zones {
			if groupOf[zoneRef{placed.Coord, zoneIndex}] != nil {
				continue
			}
			group := gb.traceFeature(placed.Coord, zone, zoneIndex)
			for _, z := range group.Zones {
				groupOf[zoneRef{z.Coord, z.ZoneIndex}] = group
			}
			groups = append(groups, group)
		}
	}

	// Hand each active meeple to the feature it stands on, in board order.
	for _, m := range gb.Meeples {
		if !m.Active {
			continue
		}
		if g := groupOf[zoneRef{m.Coord, m.ZoneIndex}]; g != nil {
			g.Meeples = append(g.Meeples, m)
		}
	}
	return groups
}

// majorityOwners lists the players with the most meeples in meepleCounts
// (see meepleStrength), in turn order, so tied owners are always scored in
// the same order.
func (gb *GameBoard) majorityOwners(meepleCounts map[string]int) []string {
	max := 0
	for _, count := range meepleCounts {
		if count > max {
			max = count
		}
	}
	var owners []string
	listed := make(map[string]bool, len(meepleCounts))
	for _, playerID := range gb.Order {
		if count, there := meepleCounts[playerID]; there && count == max {
			owners = append(owners, playerID)
			listed[playerID] = true
		}
	}
	// Anyone not in the turn order (not reachable in normal play) follows, by ID.
	var rest []string
	for playerID, count := range meepleCounts {
		if count == max && !listed[playerID] {
			rest = append(rest, playerID)
		}
	}
	sort.Strings(rest)
	return append(owners, rest...)
}

// breakTie asks every expansion's TieBreak rule when players tie for the
// most in group, each given those the last one left.
func (gb *GameBoard) breakTie(group *FeatureGroup, owners []string) []string {
	for _, r := range gb.actingRules() {
		if len(owners) < 2 {
			break
		}
		if r.TieBreak == nil {
			continue
		}
		if left := r.TieBreak(gb, group, slices.Clone(owners)); len(left) > 0 {
			owners = left
		}
	}
	return owners
}

// exploreFeature performs a flood fill from the starting zone to collect
// connected zones, and the active meeples on them. The second result lists
// the zones visited, as their zoneKey strings.
func (gb *GameBoard) exploreFeature(start Coord, startZone FeatureZone, startZoneIndex int) (*FeatureGroup, []string) {
	group := gb.traceFeature(start, startZone, startZoneIndex)
	in := make(map[zoneRef]bool, len(group.Zones))
	visited := make([]string, len(group.Zones))
	for i, z := range group.Zones {
		in[zoneRef{z.Coord, z.ZoneIndex}] = true
		visited[i] = zoneKey(z.Coord, z.ZoneIndex)
	}
	for _, m := range gb.Meeples {
		if m.Active && in[zoneRef{m.Coord, m.ZoneIndex}] {
			group.Meeples = append(group.Meeples, m)
		}
	}
	return group, visited
}

// traceFeature flood-fills from the starting zone across matching edges and
// returns the group without its meeples.
func (gb *GameBoard) traceFeature(start Coord, startZone FeatureZone, startZoneIndex int) *FeatureGroup {
	group := &FeatureGroup{
		ID:      "feature-" + CoordKey(start) + "-" + strconv.Itoa(startZoneIndex),
		Type:    startZone.Type,
		Zones:   []FeatureZoneCoord{},
		Meeples: []*Meeple{},
	}

	// Get the start tile to get its TileID
	startTileID := TileID("")
	if startPlacedTile, ok := gb.TileAt(start); ok {
		startTileID = TileID(startPlacedTile.Tile.ID)
	}

	visited := make(map[zoneRef]bool)
	stack := []FeatureZoneCoord{{Coord: start, ZoneIndex: startZoneIndex, TileID: startTileID}}

	for len(stack) > 0 {
		n := len(stack) - 1
		current := stack[n]
		stack = stack[:n]

		key := zoneRef{current.Coord, current.ZoneIndex}
		if visited[key] {
			continue
		}
		visited[key] = true
		group.Zones = append(group.Zones, current)

		// Get current zone details from the tile
		placedTile, ok := gb.TileAt(current.Coord)
		if !ok {
			continue
		}
		if current.ZoneIndex >= len(placedTile.Tile.Zones) {
			continue
		}
		currentZone := placedTile.Tile.Zones[current.ZoneIndex]

		// Explore all neighboring tiles across matching edges
		for _, segment := range currentZone.Edges {
			neighborCoord := current.Coord.neighbor(segment.BaseDirection())
			neighborPlacedTile, exists := gb.TileAt(neighborCoord)
			if !exists {
				continue
			}

			for neighborZoneIndex, neighborZone := range neighborPlacedTile.Tile.Zones {
				if neighborZone.Type == currentZone.Type && joinedTo(segment, neighborZone.Edges) {
					stack = append(stack, FeatureZoneCoord{
						Coord:     neighborCoord,
						ZoneIndex: neighborZoneIndex,
						TileID:    TileID(neighborPlacedTile.Tile.ID),
					})
				}
			}
		}
	}
	return group
}

func NewGameBoard(creatorID string) *GameBoard {
	return NewGameBoardWithConfig(creatorID, DefaultGameConfig())
}

// PlayerColors is the palette AddPlayer hands out, in order. Replace it, or
// set Player.Color yourself after adding a player.
var PlayerColors = []string{
	"#B13A2E", // red
	"#6E8A5C", // green
	"#4C648C", // blue
	"#8B6FAF", // purple
	"#7C7166", // grey
}

// nextUnusedColor returns the first color from PlayerColors not already used by any player.
// Used so a player who leaves and rejoins never duplicates a color.
func (gb *GameBoard) nextUnusedColor() string {
	used := make(map[string]bool)
	for _, p := range gb.Players {
		if p != nil && p.Color != "" {
			used[p.Color] = true
		}
	}
	for _, c := range PlayerColors {
		if !used[c] {
			return c
		}
	}
	// fallback if more players than colors
	return PlayerColors[len(gb.Players)%len(PlayerColors)]
}

// NewGame is NewGameBoardWithConfig that returns an error, instead of
// panicking, when the config names no catalog or one that isn't registered,
// or its expansions don't check out (see CatalogFor).
func NewGame(creatorID string, config GameConfig) (*GameBoard, error) {
	if config.TileCatalogID == "" {
		return nil, fmt.Errorf("TileCatalogID is required in GameConfig")
	}
	if _, err := CatalogFor(config); err != nil {
		return nil, err
	}
	return NewGameBoardWithConfig(creatorID, config), nil
}

// NewGameBoardWithConfig creates a board. It panics if config names no
// catalog or an unregistered one, or its expansions don't check out; use
// NewGame to get an error instead. The draw pile holds the catalog's tiles
// and those of every expansion switched on.
func NewGameBoardWithConfig(creatorID string, config GameConfig) *GameBoard {
	// Look up catalog from registry
	catalogID := config.TileCatalogID
	if catalogID == "" {
		panic("TileCatalogID is required in GameConfig")
	}

	catalog, err := CatalogFor(config)
	if err != nil {
		panic(err)
	}
	config.Expansions = slices.Clone(config.Expansions) // the board's own copy

	tileIDs := newDrawPile(catalog)
	rand.Shuffle(len(tileIDs), func(i, j int) {
		tileIDs[i], tileIDs[j] = tileIDs[j], tileIDs[i]
	})

	return &GameBoard{
		dealtPile:      slices.Clone(tileIDs),
		State:          GameStateWaiting,
		tileMap:        make(map[Coord]PlacedTile),
		Tiles:          []PlacedTile{},
		Meeples:        []*Meeple{},
		Players:        make(map[string]*Player),
		Turn:           Turn{Phase: PhaseDraw},
		Order:          []string{},
		Index:          0,
		DrawPile:       tileIDs,
		ScoredFeatures: make(map[string]bool),
		CreatorID:      creatorID,
		Config:         config,
		TileCatalog:    catalog,
	}
}

// newDrawPile lists every tile in the catalog Count times, in a fixed order
// (sorted by ID), so that a seeded shuffle always gives the same pile.
func newDrawPile(catalog map[string]Tile) []string {
	ids := make([]string, 0, len(catalog))
	for id := range catalog {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	pile := make([]string, 0, len(ids))
	for _, id := range ids {
		count := catalog[id].Count
		if count == 0 {
			count = 1
		}
		for i := 0; i < count; i++ {
			pile = append(pile, id)
		}
	}
	return pile
}

// DrawTile removes the top tile from the draw pile without giving it to anyone.
//
// Deprecated: the tile is lost. Racks are filled for you by StartGame,
// PlaceTile and DiscardTile; nothing in a normal game needs to call this.
func (gb *GameBoard) DrawTile() error {
	if len(gb.DrawPile) == 0 {
		return fmt.Errorf("no more tiles to draw")
	}
	tileID := gb.DrawPile[0]
	if _, ok := gb.TileCatalog[tileID]; !ok {
		gb.DrawPile = gb.DrawPile[1:]
		return fmt.Errorf("tile ID not found: %s", tileID)
	}
	gb.nextTile()
	return nil
}

// PopulateTileRacks fills all players' tile racks up to the configured lookahead amount
// using a round-robin distribution (like dealing cards) to ensure fair allocation
func (gb *GameBoard) PopulateTileRacks() {
	if len(gb.Players) == 0 || len(gb.DrawPile) == 0 {
		return
	}

	targetSize := gb.Config.TileLookahead
	playerIDs := gb.Order // Use Order to ensure consistent player ordering

	// Round-robin distribution: give each player one tile at a time
	// until all players have targetSize tiles
	for currentRound := 0; currentRound < targetSize && len(gb.DrawPile) > 0; currentRound++ {
		for _, playerID := range playerIDs {
			player, exists := gb.Players[playerID]
			if !exists {
				continue
			}

			// Only add a tile if this player doesn't have enough yet
			if len(player.TileRack) < targetSize && len(gb.DrawPile) > 0 {
				tile, ok := gb.nextTile()
				if !ok {
					break
				}
				player.TileRack = append(player.TileRack, tile)
			}
		}
	}
}

// FillPlayerTileRack ensures a player's tile rack has the configured number of tiles
func (gb *GameBoard) FillPlayerTileRack(playerID string) {
	player, exists := gb.Players[playerID]
	if !exists {
		return
	}

	targetSize := gb.Config.TileLookahead
	currentSize := len(player.TileRack)

	// Fill up to target size
	for currentSize < targetSize && len(gb.DrawPile) > 0 {
		tile, ok := gb.nextTile()
		if !ok {
			break
		}
		player.TileRack = append(player.TileRack, tile)
		currentSize++
	}
}

// RemoveTileFromRack removes a specific tile from a player's rack and refills it
func (gb *GameBoard) RemoveTileFromRack(playerID string, tileID string) error {
	player, exists := gb.Players[playerID]
	if !exists {
		return fmt.Errorf("player not found: %s", playerID)
	}

	// Find and remove the tile
	found := false
	for i, tile := range player.TileRack {
		if tile.ID == tileID {
			// Remove tile from rack
			player.TileRack = append(player.TileRack[:i], player.TileRack[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("tile not found in player's rack: %s", tileID)
	}

	// Refill the rack
	gb.FillPlayerTileRack(playerID)
	return nil
}

func (gb *GameBoard) AddPlayer(id, name string) error {
	if gb.State != GameStateWaiting {
		return fmt.Errorf("cannot join a game that has already begun")
	}
	if len(gb.Players) >= gb.Config.MaxPlayers {
		return fmt.Errorf("game is full (maximum %d players)", gb.Config.MaxPlayers)
	}
	if _, exists := gb.Players[id]; exists {
		return fmt.Errorf("player already exists")
	}

	// Assign first unused color so a rejoining player never duplicates
	color := gb.nextUnusedColor()

	// Create the player with assigned color
	player := &Player{
		ID:          id,
		Name:        name,
		Type:        PlayerTypeHuman,
		Color:       color,
		InGameScore: 0,
		TotalScore:  0,
		Meeples:     gb.Config.MeeplesPerPlayer,
		TileRack:    []Tile{},
	}

	gb.Players[id] = player
	gb.Order = append(gb.Order, id)
	// Don't sort - players should go in join order, with creator first
	if gb.Turn.PlayerID == "" {
		gb.Turn.PlayerID = gb.Order[0]
	}
	return nil
}

func (gb *GameBoard) RemovePlayer(playerID string) error {
	if gb.State != GameStateWaiting {
		return fmt.Errorf("cannot remove players from a game that has already begun")
	}
	if playerID == gb.CreatorID {
		return fmt.Errorf("cannot remove the game creator")
	}
	if _, exists := gb.Players[playerID]; !exists {
		return fmt.Errorf("player not found")
	}

	// Remove from Players map
	delete(gb.Players, playerID)

	// Remove from Order slice
	newOrder := make([]string, 0, len(gb.Order))
	for _, id := range gb.Order {
		if id != playerID {
			newOrder = append(newOrder, id)
		}
	}
	gb.Order = newOrder

	// Update Index if necessary (if removed player was before current index)
	// Note: this shouldn't happen in waiting state, but handle it anyway
	if gb.Index >= len(gb.Order) {
		gb.Index = 0
	}

	// Update Turn.PlayerID if it was the removed player
	if gb.Turn.PlayerID == playerID {
		if len(gb.Order) > 0 {
			gb.Turn.PlayerID = gb.Order[0]
		} else {
			gb.Turn.PlayerID = ""
		}
	}

	return nil
}

// CreatorLeavePlayerSlot removes the creator from the player list (they become an observer)
// but keeps CreatorID so they retain ownership. Stores CreatorName for rejoin.
func (gb *GameBoard) CreatorLeavePlayerSlot() error {
	if gb.State != GameStateWaiting {
		return fmt.Errorf("cannot remove players from a game that has already begun")
	}
	if _, exists := gb.Players[gb.CreatorID]; !exists {
		return fmt.Errorf("creator is not in the player list")
	}
	gb.CreatorName = gb.Players[gb.CreatorID].Name
	playerID := gb.CreatorID

	// Remove from Players map
	delete(gb.Players, playerID)

	// Remove from Order slice
	newOrder := make([]string, 0, len(gb.Order))
	for _, id := range gb.Order {
		if id != playerID {
			newOrder = append(newOrder, id)
		}
	}
	gb.Order = newOrder

	if gb.Index >= len(gb.Order) {
		gb.Index = 0
	}

	if gb.Turn.PlayerID == playerID {
		if len(gb.Order) > 0 {
			gb.Turn.PlayerID = gb.Order[0]
		} else {
			gb.Turn.PlayerID = ""
		}
	}

	return nil
}

// CreatorRejoinAsPlayer adds the creator back to the player list using stored CreatorName.
func (gb *GameBoard) CreatorRejoinAsPlayer() error {
	if gb.State != GameStateWaiting {
		return fmt.Errorf("cannot rejoin a game that has already begun")
	}
	if _, exists := gb.Players[gb.CreatorID]; exists {
		return fmt.Errorf("creator is already a player")
	}
	if gb.CreatorName == "" {
		return fmt.Errorf("no stored creator name; cannot rejoin")
	}
	if len(gb.Players) >= gb.Config.MaxPlayers {
		return fmt.Errorf("game is full (maximum %d players)", gb.Config.MaxPlayers)
	}

	// Assign first unused color so we never duplicate when creator rejoins
	color := gb.nextUnusedColor()

	player := &Player{
		ID:          gb.CreatorID,
		Name:        gb.CreatorName,
		Type:        PlayerTypeHuman,
		Color:       color,
		InGameScore: 0,
		TotalScore:  0,
		Meeples:     gb.Config.MeeplesPerPlayer,
		TileRack:    []Tile{},
	}

	gb.Players[gb.CreatorID] = player
	gb.Order = append(gb.Order, gb.CreatorID)
	if gb.Turn.PlayerID == "" {
		gb.Turn.PlayerID = gb.Order[0]
	}
	gb.CreatorName = ""
	return nil
}

func (gb *GameBoard) TileAt(c Coord) (PlacedTile, bool) {
	placed, ok := gb.tileMap[c]
	return placed, ok
}

func zoneKey(coord Coord, zoneIndex int) string {
	return strconv.Itoa(zoneIndex) + "@" + CoordKey(coord)
}

// CanPlaceTileAt reports whether tile, already turned to its rotation, may
// be placed at coord now: its edges must match its neighbours, it must
// touch the board (unless the board is empty), every expansion's CanPlace
// rule must allow it, and it must be a place phase.
func (gb *GameBoard) CanPlaceTileAt(coord Coord, tile Tile) error {
	if err := gb.canPlace(coord, tile); err != nil {
		return err
	}
	if gb.Turn.Phase != PhasePlace {
		return fmt.Errorf("cannot place tile during phase: %s", gb.Turn.Phase)
	}
	return nil
}

// fitsAt checks that coord is free, touches the board (unless the board is
// empty) and that every side of tile matches the tile next to it.
func (gb *GameBoard) fitsAt(coord Coord, tile Tile) error {
	if _, exists := gb.tileMap[coord]; exists {
		return fmt.Errorf("tile already placed at %v", coord)
	}
	if len(gb.tileMap) == 0 {
		return nil
	}
	hasNeighbor := false
	var ours *[4]sideProfile
	for _, dir := range sides {
		neighborTile, ok := gb.tileMap[coord.neighbor(dir)]
		if !ok {
			continue
		}
		hasNeighbor = true
		if ours == nil {
			p := tile.sideProfiles()
			ours = &p
		}
		theirs := neighborTile.Tile.sideProfile(oppositeSide(dir))
		if ours[sideIndex(dir)] != theirs && !ours[sideIndex(dir)].fitsAll() && !theirs.fitsAll() {
			return fmt.Errorf("edge segment mismatch at %v", dir)
		}
	}
	if !hasNeighbor {
		return fmt.Errorf("tile must be adjacent to existing tiles")
	}
	return nil
}

// sideProfile is what one side of a tile shows its neighbour: either one
// feature along the whole side (full) or one feature on each of its three
// segments, listed west to east or north to south, so that two touching
// sides match when their profiles are equal. It gives the same answer as
// comparing SegmentsOnDirection maps with segmentMapsMatch.
type sideProfile struct {
	full     bool
	fullType Feature
	has      [3]bool
	types    [3]Feature
}

// closesSides reports whether a zone of this type matches any side it
// touches and closes the city or road there, as fog and town halls do.
func (f Feature) closesSides() bool {
	return f == FeatureFog || f == FeatureTownHall
}

// fitsAll reports whether a side matches any side.
func (p sideProfile) fitsAll() bool {
	return p.full && p.fullType.closesSides()
}

// fitsAll reports whether every side of t matches any side.
func (t Tile) fitsAll() bool {
	return len(t.Zones) == 1 && t.Zones[0].Type.closesSides()
}

// closedBy reports whether neighbor, the tile next to ours in direction d,
// closes a city or road edge of ours there.
func (gb *GameBoard) closedBy(neighbor PlacedTile, d Direction) bool {
	return neighbor.Tile.sideProfile(oppositeSide(d)).fitsAll()
}

func sideIndex(d Direction) int {
	switch d {
	case North:
		return 0
	case East:
		return 1
	case South:
		return 2
	}
	return 3
}

// segmentSlot places a segment on its side: which side, whether it is the
// full edge, and which of the three slots (ordered so opposite segments share
// a slot: NorthWest and SouthWest are both slot 0). Half of a split side is
// the full edge to a neighbour.
func segmentSlot(seg EdgeSegment) (side int, full bool, slot int, ok bool) {
	switch seg {
	case NorthFull, NorthHalfWest, NorthHalfEast:
		return 0, true, 0, true
	case NorthWest:
		return 0, false, 0, true
	case NorthMid:
		return 0, false, 1, true
	case NorthEast:
		return 0, false, 2, true
	case EastFull, EastHalfNorth, EastHalfSouth:
		return 1, true, 0, true
	case EastNorth:
		return 1, false, 0, true
	case EastMid:
		return 1, false, 1, true
	case EastSouth:
		return 1, false, 2, true
	case SouthFull, SouthHalfWest, SouthHalfEast:
		return 2, true, 0, true
	case SouthWest:
		return 2, false, 0, true
	case SouthMid:
		return 2, false, 1, true
	case SouthEast:
		return 2, false, 2, true
	case WestFull, WestHalfNorth, WestHalfSouth:
		return 3, true, 0, true
	case WestNorth:
		return 3, false, 0, true
	case WestMid:
		return 3, false, 1, true
	case WestSouth:
		return 3, false, 2, true
	}
	return 0, false, 0, false
}

// sideProfiles works out all four sides at once.
func (t Tile) sideProfiles() [4]sideProfile {
	var out [4]sideProfile
	for _, zone := range t.Zones {
		for _, seg := range zone.Edges {
			side, full, slot, ok := segmentSlot(seg)
			if !ok {
				continue
			}
			if full {
				out[side].full = true
				out[side].fullType = zone.Type
			} else {
				out[side].has[slot] = true
				out[side].types[slot] = zone.Type
			}
		}
	}
	return out
}

func (t Tile) sideProfile(d Direction) sideProfile {
	var out sideProfile
	want := sideIndex(d)
	for _, zone := range t.Zones {
		for _, seg := range zone.Edges {
			side, full, slot, ok := segmentSlot(seg)
			if !ok || side != want {
				continue
			}
			if full {
				out.full = true
				out.fullType = zone.Type
			} else {
				out.has[slot] = true
				out.types[slot] = zone.Type
			}
		}
	}
	return out
}

func (t *Tile) SegmentsOnDirection(dir Direction) map[EdgeSegment]Feature {
	segmentMap := make(map[EdgeSegment]Feature)
	for _, zone := range t.Zones {
		for _, seg := range zone.Edges {
			if seg.BaseDirection() == dir {
				segmentMap[seg] = zone.Type
			}
		}
	}
	return segmentMap
}

func segmentMapsMatch(ourMap, theirMap map[EdgeSegment]Feature) bool {
	// Check that each of our segments has a matching opposite segment
	for ourSeg, ourFeature := range ourMap {
		oppositeSeg := OppositeSegments[ourSeg]
		theirFeature, exists := theirMap[oppositeSeg]
		if !exists || theirFeature != ourFeature {
			return false
		}
	}

	// Check the reverse - all their segments must match ours
	for theirSeg := range theirMap {
		ourSeg := OppositeSegments[theirSeg]
		if _, exists := ourMap[ourSeg]; !exists {
			return false
		}
	}

	return true
}

func (gb *GameBoard) CanStart() bool {
	return gb.State == GameStateWaiting && len(gb.Players) >= 2
}

func (gb *GameBoard) IsPlayersTurn(playerID string) bool {
	return gb.Turn.PlayerID == playerID
}

// CanPlaceMeepleAt reports whether playerID may put a meeple on zone
// zoneIndex of the tile at coord: it must be their meeple phase, the tile
// must be the one they just placed, the zone must not be a river, and no
// meeple may already stand on the feature that zone belongs to.
//
// An expansion's MeepleTiles rule may also let them use other tiles this
// turn; on those, the zone's feature must not be finished either.
func (gb *GameBoard) CanPlaceMeepleAt(playerID string, coord Coord, zoneIndex int) error {
	return gb.CanPlacePieceAt(playerID, OrdinaryMeeple, coord, zoneIndex)
}

// canClaim is the part of CanPlacePieceAt that is about the spot, not
// about the player's turn or the pieces they have in hand.
func (gb *GameBoard) canClaim(playerID string, kind PieceKind, coord Coord, zoneIndex int) error {
	tile, exists := gb.tileMap[coord]
	if !exists {
		return fmt.Errorf("no tile at given coordinate")
	}

	if zoneIndex < 0 || zoneIndex >= len(tile.Tile.Zones) {
		return fmt.Errorf("zone index %d does not exist on tile", zoneIndex)
	}

	// Only allow meeple placement on the last placed tile, or on a tile an
	// expansion opens up this turn.
	if gb.LastPlacedTile == nil {
		return fmt.Errorf("can only place meeples on the tile just placed")
	}
	extra := false
	if *gb.LastPlacedTile != coord {
		if !slices.Contains(gb.extraMeepleTiles(), coord) {
			return fmt.Errorf("can only place meeples on the tile just placed")
		}
		extra = true
	}

	zone := tile.Tile.Zones[zoneIndex]
	if zone.Type.closedToMeeples() {
		return fmt.Errorf("meeples can't be placed on a %s", zone.Type)
	}
	if kind.Features != nil && !slices.Contains(kind.Features, zone.Type) {
		return fmt.Errorf("a piece of kind '%s' can't be placed on a %s", kind.ID, zone.Type)
	}

	// The feature must have no meeple yet, unless this kind may join others.
	group, _ := gb.exploreFeature(coord, zone, zoneIndex)
	if len(group.Meeples) > 0 && (!kind.Joins || gb.spared(group)) {
		for _, m := range group.Meeples {
			if m.Coord == coord && m.ZoneIndex == zoneIndex {
				return fmt.Errorf("zone already has a meeple")
			}
		}
		return fmt.Errorf("feature already has a meeple")
	}
	if extra && gb.isFeatureFinished(group) {
		return fmt.Errorf("feature is already finished")
	}
	if kind.Check != nil {
		if err := kind.Check(gb, playerID, group); err != nil {
			return err
		}
	}
	return gb.expansionsAllowMeeple(playerID, coord, zoneIndex)
}

// closedToMeeples reports whether no meeple may be placed on a zone of this
// type: it isn't a feature a player can claim.
func (f Feature) closedToMeeples() bool {
	switch f {
	case FeatureRiver, FeatureFog, FeatureTownHall, FeatureAcrobats, FeatureCircus, FeatureTower, FeatureGreatCity:
		return true
	}
	return false
}

// AreAllTileRacksEmpty checks if all players have empty tile racks
func (gb *GameBoard) AreAllTileRacksEmpty() bool {
	for _, player := range gb.Players {
		if len(player.TileRack) > 0 {
			return false
		}
	}
	return true
}

// passPlay moves Index and the turn on to the next player. In a game under
// way, players with no tile are skipped: once the draw pile is empty, a
// player holding several tiles (see GameConfig.TileLookahead) can still have
// some when others have none left. A player with no tile draws first if the
// pile has any, which it can only when an expansion has put tiles back in it.
// One who still holds a tile of an expansion's (see ExpansionRules.Holds)
// isn't skipped.
func (gb *GameBoard) passPlay() {
	next := (gb.Index + 1) % len(gb.Order)
	if gb.State == GameStatePlaying {
		for i := range gb.Order {
			at := (next + i) % len(gb.Order)
			p := gb.Players[gb.Order[at]]
			if p == nil {
				continue
			}
			if len(p.TileRack) == 0 {
				gb.FillPlayerTileRack(gb.Order[at])
			}
			if gb.hasTile(p.ID) {
				next = at
				break
			}
		}
	}
	gb.Index = next
	gb.Turn.PlayerID = gb.Order[next]
}

// AdvanceTurn moves the turn on one phase, and from the end of a turn to
// the next player who has a tile (or, when no one has, to the end of the
// game, whose scoring it returns).
// Points an expansion gives as a turn begins are scored but only reported
// by EndTurn and DiscardUnplayableTile, so pass play with those.
func (gb *GameBoard) AdvanceTurn() []ScoringEvent {
	switch gb.Turn.Phase {
	case PhaseDraw:
		gb.Turn.Phase = PhasePlace
		// Calculate valid placements when entering place phase
		gb.ValidPlacements = gb.GetValidPlacementsForPlayer()
	case PhasePlace:
		gb.Turn.Phase = PhaseMeeple
		// Clear valid placements when leaving place phase
		gb.ValidPlacements = nil
		// Calculate valid meeple placements when entering meeple phase
		gb.ValidMeeplePlacements = gb.GetValidMeeplePlacementsForPlayer()
		gb.ValidMeepleSpots = gb.extraValidMeepleSpots()
	case PhaseMeeple:
		gb.Turn.Phase = PhaseScore
		// Clear valid meeple placements when leaving meeple phase
		gb.ValidMeeplePlacements = nil
		gb.ValidMeepleSpots = nil
	case PhaseScore:
		gb.Turn.Phase = PhaseEnd
	case PhaseEnd:
		// The game ends when no one has a tile left to place
		if gb.State == GameStatePlaying && gb.noTilesLeft() {
			return gb.EndGame() // Return end-game scoring events
		}

		// Move to next player
		gb.passPlay()
		gb.Turn.Phase = PhaseDraw
		gb.turnStart(gb.Turn.PlayerID)
	}
	return nil // No scoring events in normal turn advancement
}

// PlaceTile places tile for the current player.
//
// In a started game the tile must match, zone for zone, a tile in the
// current player's rack with the same ID, turned by tile.Rotation (0, 90,
// 180 or 270): same edges, feature types, centre flags, shields and X/Y
// positions. The board stores its own copy of that rack tile, not the value
// passed in. If the rack is empty (not reachable in normal play) the rack
// and shape checks are skipped, as before.
//
// Deprecated: use PlaceTileByID, which also checks whose turn it is.
// PlaceTile cannot tell who is calling.
func (gb *GameBoard) PlaceTile(coord Coord, tile Tile) error {
	if gb.Turn.Phase != PhasePlace {
		return fmt.Errorf("cannot place tile during phase: %s", gb.Turn.Phase)
	}

	if gb.State == GameStateFinished {
		return fmt.Errorf("cannot place tile in finished game")
	}

	// Apply validations for properly started games
	var player *Player
	var snap *placeSnapshot
	if gb.State == GameStatePlaying && len(gb.Order) > 0 && len(gb.Players) > 0 {
		player = gb.Players[gb.Turn.PlayerID]
		if player == nil || len(player.TileRack) == 0 {
			// Nothing in the rack to check the tile against; only the board
			// rules apply. Not reachable in normal play.
			if err := gb.CanPlaceTileAt(coord, tile); err != nil {
				return err
			}
		} else {
			index, own, err := matchRack(player.TileRack, tile)
			if index == -1 && err == nil {
				// No tile with this ID in the rack: report the board rules
				// first, as before, then the rack.
				if err := gb.CanPlaceTileAt(coord, tile); err != nil {
					return err
				}
				return fmt.Errorf("tile not available in your rack: tile not found in player's rack: %s", tile.ID)
			}
			if err != nil {
				return err
			}
			if err := gb.CanPlaceTileAt(coord, own); err != nil {
				return err
			}
			// Remove exactly the rack tile that matched, then refill.
			snap = gb.snapshotPlace(player)
			player.TileRack = append(player.TileRack[:index], player.TileRack[index+1:]...)
			gb.FillPlayerTileRack(gb.Turn.PlayerID)
			if tile, err = gb.asPlaced(coord, own); err != nil {
				return err
			}
		}
	}

	if _, exists := gb.tileMap[coord]; exists {
		return fmt.Errorf("tile already exists at %v", coord)
	}
	if snap == nil {
		snap = gb.snapshotPlace(nil)
	}
	return gb.layTile(coord, tile, player, snap)
}

// layTile puts the turn's tile on the board and moves the turn on to the
// meeple step, once everything is checked. player is whoever's rack it came
// from, if any.
func (gb *GameBoard) layTile(coord Coord, tile Tile, player *Player, snap *placeSnapshot) error {
	placed := PlacedTile{Coord: coord, Tile: tile, PlacedBy: gb.Turn.PlayerID}
	gb.tileMap[coord] = placed
	gb.Tiles = append(gb.Tiles, placed)

	// Track the last placed tile for meeple placement
	gb.LastPlacedTile = &coord

	_ = gb.AdvanceTurn() // Ignore any end-game scoring events here
	return gb.afterPlace(coord, tile, player, snap)
}

// PlaceTileByID places a tile from playerID's rack at coord, turned
// clockwise by rotation degrees (0, 90, 180 or 270). The tile's shape comes
// from the player's rack (the first rack tile with that ID), never from the
// caller, and the call fails unless it is playerID's turn. Prefer it to
// PlaceTile.
func (gb *GameBoard) PlaceTileByID(playerID string, coord Coord, tileID string, rotation int) error {
	if gb.State != GameStatePlaying {
		return fmt.Errorf("game is not in progress")
	}
	if !gb.IsPlayersTurn(playerID) {
		return fmt.Errorf("not your turn")
	}
	if rotation%90 != 0 || rotation < 0 || rotation >= 360 {
		return fmt.Errorf("rotation must be 0, 90, 180 or 270, not %d", rotation)
	}
	player, ok := gb.Players[playerID]
	if !ok {
		return fmt.Errorf("player not found: %s", playerID)
	}
	for _, t := range player.TileRack {
		if t.ID == tileID {
			return gb.PlaceTile(coord, t.Rotated(rotation))
		}
	}
	return fmt.Errorf("tile not in your rack: %s", tileID)
}

// matchRack finds the rack tile that tile is a turned copy of. It returns
// the rack index and the board's own copy of that tile at the normalised
// rotation; index -1 with a nil error means no rack tile has tile.ID.
// Several rack tiles may share an ID (catalog keys can differ from IDs);
// any one whose shape matches is accepted.
func matchRack(rack []Tile, tile Tile) (int, Tile, error) {
	rotation := ((tile.Rotation % 360) + 360) % 360
	if rotation%90 != 0 {
		return -1, Tile{}, fmt.Errorf("tile %s: rotation must be 0, 90, 180 or 270, not %d", tile.ID, tile.Rotation)
	}
	seen := false
	for i, r := range rack {
		if r.ID != tile.ID {
			continue
		}
		seen = true
		own := r.Rotated(rotation - r.Rotation)
		own.Rotation = rotation
		if sameShape(own, tile) {
			return i, own, nil
		}
	}
	if seen {
		return -1, Tile{}, fmt.Errorf("tile %s does not match the tile in your rack", tile.ID)
	}
	return -1, Tile{}, nil
}

// sameShape reports whether two tiles have the same zones: edges, feature
// types, centre flags, positions and shields.
func sameShape(a, b Tile) bool {
	if len(a.Zones) != len(b.Zones) {
		return false
	}
	for i, z := range a.Zones {
		o := b.Zones[i]
		if o.Type != z.Type || o.Center != z.Center || o.X != z.X || o.Y != z.Y || !slices.Equal(o.Edges, z.Edges) {
			return false
		}
		if (o.Bonus == nil) != (z.Bonus == nil) {
			return false
		}
		if o.Bonus != nil && *o.Bonus != *z.Bonus {
			return false
		}
	}
	return true
}

// EndTurn finishes the current player's turn once their tile is down,
// whether or not they placed a meeple: it scores any features the turn
// finished, then passes play to the next player who has a tile (straight to
// their place phase) or, when every rack is empty, ends the game. An
// expansion can give the same player a second turn first, so read Turn
// rather than assume who is next.
//
// scored holds this turn's scoring, followed by any points an expansion
// gives as the next player's turn begins; final holds the end-of-game
// scoring and is only set on the turn that ends the game.
//
// An expansion may put a choice to a player on the way. The turn is then in
// PhaseStep, and DoMove carries on from there and returns the rest.
func (gb *GameBoard) EndTurn() (scored, final []ScoringEvent, err error) {
	if gb.State != GameStatePlaying {
		return nil, nil, fmt.Errorf("game is not in progress")
	}
	if gb.Turn.Phase == PhaseDragon {
		return nil, nil, fmt.Errorf("cannot end turn while the dragon is moving")
	}
	if gb.Turn.Phase == PhaseSwampMan {
		return nil, nil, fmt.Errorf("cannot end turn before the Swamp Man is put on an open city or road")
	}
	if gb.Turn.Phase == PhaseStep {
		return nil, nil, fmt.Errorf("cannot end turn before a choice is made (see ValidMoves)")
	}
	if gb.Turn.Phase != PhaseMeeple && gb.Turn.Phase != PhaseScore {
		return nil, nil, fmt.Errorf("cannot end turn during phase: %s (place a tile first)", gb.Turn.Phase)
	}
	gb.ValidMeeplePlacements = nil
	gb.ValidMeepleSpots = nil
	scored, final = gb.goOn(StageScoring, 0)
	return scored, final, nil
}

// PlaceMeeple puts one of playerID's ordinary meeples on zone zoneIndex of
// the tile at coord, which ends the turn's meeple step. See CanPlaceMeepleAt
// for where it may go, and PlacePiece for other kinds of piece.
func (gb *GameBoard) PlaceMeeple(coord Coord, zoneIndex int, playerID string) error {
	return gb.PlacePiece(playerID, OrdinaryMeeple, coord, zoneIndex)
}

// DiscardTile discards a specific tile from the player's rack and replaces it with a new one from the draw pile
// Only allowed if the player has no valid placements available
//
// Deprecated: use DiscardUnplayableTile. When the draw pile is empty,
// DiscardTile leaves the player with an empty rack in the place phase and
// nothing moves the game on. Its behaviour is unchanged otherwise.
func (gb *GameBoard) DiscardTile(playerID string, tileID string) error {
	return gb.discardTile(playerID, tileID)
}

// DiscardUnplayableTile discards a tile that fits nowhere and replaces it
// from the draw pile, like DiscardTile. If the draw pile is empty, so the
// rack is left empty, the turn passes to the next player who has a tile
// instead, or the game ends if no one has one left.
//
// As with EndTurn, scored holds any points an expansion gives as the next
// player's turn begins (the fairy's), and final holds the end-of-game
// scoring on the turn that ends the game. When the turn doesn't pass, final
// is nil and scored holds only points an expansion gives for the new tile.
func (gb *GameBoard) DiscardUnplayableTile(playerID string, tileID string) (scored, final []ScoringEvent, err error) {
	if err := gb.discardTile(playerID, tileID); err != nil {
		return nil, nil, err
	}
	if gb.hasTile(playerID) {
		if gb.hasStep() {
			gb.ValidPlacements = nil
			scored = gb.startPlacing(0) // as for a tile just drawn
		}
		return scored, nil, nil
	}
	// Nothing left to play this turn: pass, as EndTurn would.
	gb.ValidPlacements = nil
	gb.LastPlacedTile = nil
	scored, final = gb.passTurn()
	return scored, final, nil
}

func (gb *GameBoard) discardTile(playerID string, tileID string) error {
	if !gb.IsPlayersTurn(playerID) {
		return fmt.Errorf("not your turn")
	}

	if gb.Turn.Phase != PhasePlace {
		return fmt.Errorf("can only discard tiles during place phase")
	}

	if gb.State == GameStateFinished {
		return fmt.Errorf("cannot discard tile in finished game")
	}

	player, exists := gb.Players[playerID]
	if !exists {
		return fmt.Errorf("player not found")
	}

	// Check if player has any valid placements - refuse to discard if they do
	validPlacements := gb.GetValidPlacementsForPlayer()
	if len(validPlacements) > 0 {
		return fmt.Errorf("cannot discard tile when valid placements are available")
	}

	// Check if the tile exists in the player's rack
	tileIndex := -1
	for i, tile := range player.TileRack {
		if tile.ID == tileID {
			tileIndex = i
			break
		}
	}

	if tileIndex == -1 {
		return fmt.Errorf("tile not found in player's rack")
	}

	// Remove the tile from rack
	player.TileRack = append(player.TileRack[:tileIndex], player.TileRack[tileIndex+1:]...)
	gb.Players[playerID] = player

	// Draw a new tile to replace it (if draw pile has tiles)
	if len(gb.DrawPile) > 0 {
		gb.FillPlayerTileRack(playerID)
	}

	// Recalculate valid placements after discarding (in case new tile is playable)
	gb.ValidPlacements = gb.GetValidPlacementsForPlayer()

	return nil
}

func (t Tile) Rotated(degrees int) Tile {
	rotation := (degrees%360 + 360) % 360
	if rotation == 0 {
		return t
	}
	rotated := t
	rotated.Rotation = ((t.Rotation+rotation)%360 + 360) % 360 // rotations add up when chained; always 0-270
	rotated.Zones = make([]FeatureZone, len(t.Zones))

	for i, zone := range t.Zones {
		newZone := zone
		newZone.Edges = make([]EdgeSegment, len(zone.Edges))
		for j, seg := range zone.Edges {
			newZone.Edges[j] = RotateSegment(seg, rotation)
		}
		// Keep zone X,Y and Bonus X,Y in unrotated (catalog) space; a renderer
		// rotates the whole tile container so positions are correct without rotating coords here.
		if zone.Bonus != nil {
			newZone.Bonus = &ZoneBonus{
				Type: zone.Bonus.Type,
				X:    zone.Bonus.X,
				Y:    zone.Bonus.Y,
			}
		}
		rotated.Zones[i] = newZone
	}

	return rotated
}

func (gb *GameBoard) GetTiles() []PlacedTile {
	return gb.Tiles
}

// GameStateResponse is the board as a client sees it: everything but the
// unexported fields, the scored-feature list, the tile catalog and the draw
// pile (TilesLeft says how many tiles are still to come), with Winners
// filled in. It carries the expansions' saved state, and the moves the
// princess and dragon expansion offers now.
//
// Call it on the board itself. Called on a response, it keeps that
// response's moves and tile count, which it couldn't work out again.
func (gb *GameBoard) GameStateResponse() *GameBoard {
	if gb.tileMap == nil {
		r := *gb
		r.Winners = gb.GetWinners()
		if gb.DrawPile != nil {
			r.TilesLeft = len(gb.DrawPile) + gb.pdSetAside()
		}
		r.DrawPile, r.ScoredFeatures, r.TileCatalog = nil, nil, nil
		return &r
	}
	return &GameBoard{
		State:                 gb.State,
		Tiles:                 gb.Tiles,
		Meeples:               gb.Meeples,
		Players:               gb.Players,
		Turn:                  gb.Turn,
		Order:                 gb.Order,
		Index:                 gb.Index,
		TilesLeft:             len(gb.DrawPile) + gb.pdSetAside(),
		CreatorID:             gb.CreatorID,
		Config:                gb.Config,
		LastPlacedTile:        gb.LastPlacedTile,
		TurnStartTime:         gb.TurnStartTime,
		Winners:               gb.GetWinners(),
		ValidPlacements:       gb.ValidPlacements,
		ValidMeeplePlacements: gb.ValidMeeplePlacements,
		ValidMeepleSpots:      gb.ValidMeepleSpots,
		ExpansionState:        gb.ExpansionState,
		DragonMoves:           gb.ValidDragonMoves(),
		FairyMoves:            gb.ValidFairyMoves(),
		PrincessRemovals:      gb.ValidPrincessRemovals(),
		SwampManSpots:         gb.ValidSwampManSpots(),
		SwampManMoves:         gb.ValidSwampManMoves(),
		PiecePlacements:       gb.ValidPiecePlacements(),
		Moves:                 gb.ValidMoves(),
	}
}

// GameStateDelta is a compact representation of a game state change.
// Instead of storing the entire board (which grows linearly with tiles),
// it stores only what changed: the new tile/meeple, plus small fields
// that change every turn. A client reconstructs full state by
// accumulating placedTile entries onto a base state.
type GameStateDelta struct {
	IsDelta            bool               `json:"_isDelta"`
	PlacedTile         *PlacedTile        `json:"placedTile,omitempty"`
	PlacedMeeple       *Meeple            `json:"placedMeeple,omitempty"`
	Meeples            []*Meeple          `json:"meeples"`                      // Full meeples (DB storage only, stripped in API response)
	DeactivatedMeeples []int              `json:"deactivatedMeeples,omitempty"` // Indices of meeples deactivated this turn (API wire format)
	Players            map[string]*Player `json:"players"`
	Turn               Turn               `json:"turn"`
	State              GameState          `json:"state"`
	Index              int                `json:"index"`
	LastPlacedTile     *Coord             `json:"lastPlacedTile"`
	Winners            []string           `json:"winners,omitempty"`
	TurnStartTime      *time.Time         `json:"turnStartTime,omitempty"`
	// ExpansionState is the board's expansion state, when it has any.
	ExpansionState map[string]json.RawMessage `json:"expansionState,omitempty"`
}

// NewGameStateDelta creates a compact delta for replay storage.
// Tiles array is omitted (63% of full state) - the FE accumulates tiles
// from PlacedTile deltas. actionType is the name of the call that was just
// made: "PlaceTile" fills in PlacedTile, and "PlaceMeeple" or "PlacePiece"
// fills in PlacedMeeple. DrawPile, ValidPlacements, Config, Order, and
// CreatorID are also omitted (not needed for replay rendering). The
// expansions' saved state is carried whole, when the board has any.
func (gb *GameBoard) NewGameStateDelta(actionType string) *GameStateDelta {
	delta := &GameStateDelta{
		IsDelta:        true,
		Meeples:        gb.Meeples,
		Players:        gb.Players,
		Turn:           gb.Turn,
		State:          gb.State,
		Index:          gb.Index,
		LastPlacedTile: gb.LastPlacedTile,
		Winners:        gb.GetWinners(),
		TurnStartTime:  gb.TurnStartTime,
		ExpansionState: gb.ExpansionState,
	}

	switch actionType {
	case "PlaceTile":
		if gb.LastPlacedTile != nil {
			for i := range gb.Tiles {
				if gb.Tiles[i].Coord.X == gb.LastPlacedTile.X && gb.Tiles[i].Coord.Y == gb.LastPlacedTile.Y {
					delta.PlacedTile = &gb.Tiles[i]
					break
				}
			}
		}
	case "PlaceMeeple", "PlacePiece":
		if len(gb.Meeples) > 0 {
			delta.PlacedMeeple = gb.Meeples[len(gb.Meeples)-1]
		}
	}

	return delta
}

// RebuildTileMap rebuilds the board's index of tiles by position from
// Tiles. Call it after loading a GameBoard from JSON (and after setting
// TileCatalog from CatalogFor(b.Config)), before any other call: the index
// isn't saved, and without it the board behaves as if it were empty.
func (gb *GameBoard) RebuildTileMap() {
	gb.tileMap = make(map[Coord]PlacedTile, len(gb.Tiles))
	for _, pt := range gb.Tiles {
		gb.tileMap[pt.Coord] = pt
	}
}

// SetRNG sets the random number generator for this board. StartGame uses
// it for the turn order (expansions' Deal rules use only the pile's order,
// so they need no random source of their own). Call it before StartGame: if the draw pile is still
// exactly as NewGameBoard dealt it, SetRNG also shuffles it again with rng,
// so the same seed always gives the same game. A pile you have changed or
// arranged yourself is never reshuffled. If nil, the global rand is used.
func (gb *GameBoard) SetRNG(rng *rand.Rand) {
	gb.rng = rng
	if rng == nil || gb.State != GameStateWaiting || len(gb.Tiles) > 0 || gb.TileCatalog == nil {
		return
	}
	if gb.dealtPile == nil || !slices.Equal(gb.DrawPile, gb.dealtPile) {
		return // not the pile this board dealt; leave it alone
	}
	pile := newDrawPile(gb.TileCatalog)
	if len(pile) != len(gb.DrawPile) {
		return
	}
	rng.Shuffle(len(pile), func(i, j int) { pile[i], pile[j] = pile[j], pile[i] })
	gb.DrawPile = pile
	gb.dealtPile = slices.Clone(pile)
}

// StartGame draws the turn order, lets each expansion's Deal rule set up
// the board and pile, deals every rack and starts the first turn.
func (gb *GameBoard) StartGame() error {
	if gb.State != GameStateWaiting {
		return fmt.Errorf("game has already started")
	}
	if len(gb.Players) < 2 {
		return fmt.Errorf("a game must have at least 2 players to begin")
	}
	rules, err := gb.expansionRules()
	if err != nil {
		return err
	}

	// Randomize starting player and turn order
	// Use board's RNG if set (for deterministic tests), otherwise use global rand
	if gb.rng != nil {
		gb.rng.Shuffle(len(gb.Order), func(i, j int) {
			gb.Order[i], gb.Order[j] = gb.Order[j], gb.Order[i]
		})
	} else {
		rand.Shuffle(len(gb.Order), func(i, j int) {
			gb.Order[i], gb.Order[j] = gb.Order[j], gb.Order[i]
		})
	}
	gb.Index = 0
	gb.Turn.PlayerID = gb.Order[0]

	gb.dealPieces()

	// Expansions set up their part of the board and pile before anyone is
	// dealt a tile.
	for _, r := range rules {
		if r.Deal == nil {
			continue
		}
		if err := r.Deal(gb); err != nil {
			return err
		}
	}

	gb.State = GameStatePlaying
	gb.PopulateTileRacks()
	gb.startPlacing(0)
	return nil
}

func (gb *GameBoard) EndGame() []ScoringEvent {
	if gb.State != GameStatePlaying {
		return nil
	}

	// Copy InGameScore to TotalScore (InGameScore naturally stops accruing)
	for id, player := range gb.Players {
		player.TotalScore = player.InGameScore
		gb.Players[id] = player
	}

	// Calculate end-game scoring (adds to TotalScore)
	scoringEvents := gb.beforeFinal()
	scoringEvents = append(scoringEvents, gb.ScoreIncompleteFeatures()...)
	scoringEvents = append(scoringEvents, gb.gameEnd()...)
	gb.State = GameStateFinished
	gb.Winners = gb.GetWinners() // Populate the Winners field
	return scoringEvents
}

// GetFinalScores returns the final scores for end game action logging
func (gb *GameBoard) GetFinalScores() map[string]int {
	scores := make(map[string]int)
	for playerID, player := range gb.Players {
		scores[playerID] = player.TotalScore
	}
	return scores
}

// GetWinners returns all player IDs with the highest score (handles ties)
func (gb *GameBoard) GetWinners() []string {
	if gb.State != GameStateFinished {
		return []string{}
	}

	maxScore := -1
	var winners []string

	for _, playerID := range gb.Order {
		player, ok := gb.Players[playerID]
		if !ok {
			continue
		}
		if player.TotalScore > maxScore {
			maxScore = player.TotalScore
			winners = []string{playerID}
		} else if player.TotalScore == maxScore {
			winners = append(winners, playerID)
		}
	}

	return winners
}

func (gb *GameBoard) IsCityComplete(group *FeatureGroup) bool {
	if group.Type != FeatureCity {
		return false
	}

	for _, z := range group.Zones {
		tile, ok := gb.TileAt(z.Coord)
		if !ok {
			return false
		}

		// Find the exact zone on the tile
		if z.ZoneIndex >= len(tile.Tile.Zones) {
			return false
		}
		zone := tile.Tile.Zones[z.ZoneIndex]

		// For each edge segment, ensure it's matched by a city segment on a neighboring tile
		for _, segment := range zone.Edges {
			neighborCoord := z.Coord.neighbor(segment.BaseDirection())
			neighborTile, exists := gb.TileAt(neighborCoord)
			if !exists {
				return false // open edge
			}
			if gb.closedBy(neighborTile, segment.BaseDirection()) {
				continue // fog, or a town hall, closes the city here
			}

			connected := false
			for _, neighborZone := range neighborTile.Tile.Zones {
				if neighborZone.Type == FeatureCity && joinedTo(segment, neighborZone.Edges) {
					connected = true
					break
				}
			}

			if !connected {
				return false // edge does not connect to a matching city segment
			}
		}
	}

	return true
}

func (gb *GameBoard) IsRoadComplete(group *FeatureGroup) bool {
	if group.Type != FeatureRoad {
		return false
	}

	// Count road endpoints (unconnected road edges)
	roadEndpoints := 0

	// For each zone in the road feature group
	for _, z := range group.Zones {
		tile, ok := gb.TileAt(z.Coord)
		if !ok {
			return false
		}

		// Find the zone on the tile
		if z.ZoneIndex >= len(tile.Tile.Zones) {
			return false
		}
		zone := tile.Tile.Zones[z.ZoneIndex]

		// For each edge segment where this road zone connects
		for _, segment := range zone.Edges {
			neighborCoord := z.Coord.neighbor(segment.BaseDirection())
			neighborTile, exists := gb.TileAt(neighborCoord)

			// If no neighbor tile, this is definitely an open end
			if !exists {
				roadEndpoints++
				continue
			}
			if gb.closedBy(neighborTile, segment.BaseDirection()) {
				continue // fog, or a town hall, closes the road here
			}

			// Check if the neighboring tile has a road connecting back
			oppositeSegment := opposite(segment)
			hasConnection := false

			for _, neighborZone := range neighborTile.Tile.Zones {
				if neighborZone.Type != FeatureRoad {
					continue
				}
				for _, edge := range neighborZone.Edges {
					if edge == oppositeSegment {
						hasConnection = true
						break
					}
				}
				if hasConnection {
					break
				}
			}

			// If no connection found, this is an open end
			if !hasConnection {
				roadEndpoints++
			}
		}
	}

	// A road is complete only if it forms a closed loop (0 endpoints)
	return roadEndpoints == 0
}

// countShields counts the number of shields in a feature group
func (gb *GameBoard) countShields(group *FeatureGroup) int {
	shieldCount := 0
	for _, zoneCoord := range group.Zones {
		placedTile, ok := gb.TileAt(zoneCoord.Coord)
		if !ok {
			continue
		}
		if zoneCoord.ZoneIndex >= len(placedTile.Tile.Zones) {
			continue
		}
		zone := placedTile.Tile.Zones[zoneCoord.ZoneIndex]
		if zone.Bonus != nil {
			switch zone.Bonus.Type {
			case BonusShield:
				shieldCount++
			case BonusTwoShields:
				shieldCount += 2
			}
		}
	}
	return shieldCount
}

// finishedPoints is what a finished city, road or monastery scores for each
// player who has the most there.
func (gb *GameBoard) finishedPoints(group *FeatureGroup) int {
	rules := gb.scoring()
	points := 0
	switch group.Type {
	case FeatureCity:
		points = rules.CityTile*group.tiles() + rules.CityShield*gb.countShields(group)
	case FeatureRoad:
		points = rules.RoadTile * group.tiles()
	case FeatureMonastery:
		points = rules.Monastery
	}
	return gb.featurePoints(group, false, points)
}

// tiles is how many tiles the feature is on.
func (g *FeatureGroup) tiles() int {
	on := make(map[Coord]bool, len(g.Zones))
	for _, z := range g.Zones {
		on[z.Coord] = true
	}
	return len(on)
}

func (gb *GameBoard) ScoreCompletedFeatures() []ScoringEvent {
	// Ensure ScoredFeatures map is initialized
	if gb.ScoredFeatures == nil {
		gb.ScoredFeatures = make(map[string]bool)
	}

	var scoringEvents []ScoringEvent

	for _, group := range gb.featuresInBoardOrder() {
		// Skip already scored features
		if gb.ScoredFeatures[group.ID] {
			continue
		}

		// Only score completed cities, roads, and monasteries
		isComplete := false
		switch group.Type {
		case FeatureCity:
			isComplete = gb.IsCityComplete(group)
		case FeatureRoad:
			isComplete = gb.IsRoadComplete(group)
		case FeatureMonastery:
			isComplete = gb.IsMonasteryComplete(group)
		default:
			continue // only scoring city, road, and monastery
		}
		if !isComplete {
			continue
		}

		// Determine majority ownership
		meepleCounts := gb.meepleStrength(group)

		if len(group.Meeples) == 0 {
			continue // no meeples → no one scores
		}
		if gb.spared(group) {
			continue
		}

		// Collect players with majority, in turn order
		majorityOwners := gb.breakTie(group, gb.majorityOwners(meepleCounts))

		// Score it
		points := gb.finishedPoints(group)

		// Apply scoring to players and create scoring events
		for _, playerID := range majorityOwners {
			player := gb.Players[playerID]
			player.InGameScore += points
			gb.Players[playerID] = player

			// Find the actual meeple location for this player in this group
			var meepleCoord Coord
			var meepleZoneIndex int
			for _, m := range group.Meeples {
				if m.Active && m.PlayerID == playerID {
					meepleCoord = m.Coord
					meepleZoneIndex = m.ZoneIndex
					break
				}
			}

			// Create appropriate scoring event based on feature type
			var event ScoringEvent
			switch group.Type {
			case FeatureCity:
				event = &CompletedCityScoringEvent{
					PlayerID:        playerID,
					PlayerName:      gb.Players[playerID].Name,
					Points:          points,
					FeatureZones:    group.Zones,
					MeepleCoord:     meepleCoord,
					MeepleZoneIndex: meepleZoneIndex,
				}
			case FeatureRoad:
				event = &CompletedRoadScoringEvent{
					PlayerID:        playerID,
					PlayerName:      gb.Players[playerID].Name,
					Points:          points,
					FeatureZones:    group.Zones,
					MeepleCoord:     meepleCoord,
					MeepleZoneIndex: meepleZoneIndex,
				}
			case FeatureMonastery:
				event = &CompletedMonasteryScoringEvent{
					PlayerID:        playerID,
					PlayerName:      gb.Players[playerID].Name,
					Points:          points,
					FeatureZones:    group.Zones,
					MeepleCoord:     meepleCoord,
					MeepleZoneIndex: meepleZoneIndex,
				}
			}
			scoringEvents = append(scoringEvents, event)
		}
		scoringEvents = append(scoringEvents, gb.featureScored(group, false)...)

		// Return all meeples in the group
		for _, m := range group.Meeples {
			if m.Active {
				gb.sendHome(m)
			}
		}

		// Mark group as scored
		gb.ScoredFeatures[group.ID] = true
	}

	return scoringEvents
}

func (gb *GameBoard) IsMonasteryComplete(group *FeatureGroup) bool {
	// Check if the group is a monastery
	if group.Type != FeatureMonastery || len(group.Zones) == 0 {
		return false
	}
	center := group.Zones[0].Coord

	// Check 3x3 grid around the center
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			c := Coord{X: center.X + dx, Y: center.Y + dy}
			if _, ok := gb.tileMap[c]; !ok {
				return false
			}
		}
	}
	return true
}

func (gb *GameBoard) ScoreIncompleteFeatures() []ScoringEvent {
	rules := gb.scoring()
	// Ensure ScoredFeatures map is initialized
	if gb.ScoredFeatures == nil {
		gb.ScoredFeatures = make(map[string]bool)
	}

	features := gb.featuresInBoardOrder()
	var scoringEvents []ScoringEvent

	// Pre-compute completed cities once for field scoring optimization
	completedCities := make([]*FeatureGroup, 0)
	for _, feature := range features {
		if feature.Type == FeatureCity && gb.IsCityComplete(feature) {
			completedCities = append(completedCities, feature)
		}
	}

	for _, group := range features {
		if gb.ScoredFeatures[group.ID] {
			continue
		}

		// Only score features that are incomplete but have meeples
		meepleCounts := gb.meepleStrength(group)
		if len(meepleCounts) == 0 || gb.spared(group) {
			continue
		}

		// Score by feature type
		points := 0
		tileCoords := map[Coord]bool{}
		for _, z := range group.Zones {
			tileCoords[z.Coord] = true
		}

		switch group.Type {
		case FeatureCity:
			shieldCount := gb.countShields(group)
			points = rules.OpenCityTile*len(tileCoords) + rules.OpenCityShield*shieldCount
		case FeatureRoad:
			points = rules.OpenRoadTile * len(tileCoords)
		case FeatureMonastery:
			center := group.Zones[0].Coord
			for dx := -1; dx <= 1; dx++ {
				for dy := -1; dy <= 1; dy++ {
					c := Coord{X: center.X + dx, Y: center.Y + dy}
					if _, ok := gb.tileMap[c]; ok {
						points += rules.OpenMonasteryTile
					}
				}
			}
		case FeatureField:
			// Use optimized helper method with pre-computed cities
			touchedCities := gb.getTouchedCompletedCitiesFrom(group, completedCities)
			points = len(touchedCities) * rules.FieldCity
		default:
			continue
		}
		zeroed := false // an expansion took away all the points it had
		if group.Type != FeatureField {
			core := points
			points = gb.featurePoints(group, true, core)
			zeroed = core > 0 && points == 0
		}

		// Majority scoring, owners in turn order
		majorityOwners := gb.breakTie(group, gb.majorityOwners(meepleCounts))

		// Apply scoring to players and create scoring events, if there are
		// points, or if an expansion took them all away: then the event says
		// 0, as it does during play, so players can see what happened.
		if points > 0 || zeroed {
			for _, playerID := range majorityOwners {
				player := gb.Players[playerID]
				player.TotalScore += points
				gb.Players[playerID] = player

				// Find the actual meeple location for this player in this group
				var meepleCoord Coord
				var meepleZoneIndex int
				for _, m := range group.Meeples {
					if m.Active && m.PlayerID == playerID {
						meepleCoord = m.Coord
						meepleZoneIndex = m.ZoneIndex
						break
					}
				}

				// Create appropriate scoring event based on feature type
				var event ScoringEvent
				switch group.Type {
				case FeatureCity:
					event = &IncompleteCityScoringEvent{
						PlayerID:        playerID,
						PlayerName:      gb.Players[playerID].Name,
						Points:          points,
						FeatureZones:    group.Zones,
						MeepleCoord:     meepleCoord,
						MeepleZoneIndex: meepleZoneIndex,
					}
				case FeatureRoad:
					event = &IncompleteRoadScoringEvent{
						PlayerID:        playerID,
						PlayerName:      gb.Players[playerID].Name,
						Points:          points,
						FeatureZones:    group.Zones,
						MeepleCoord:     meepleCoord,
						MeepleZoneIndex: meepleZoneIndex,
					}
				case FeatureMonastery:
					event = &IncompleteMonasteryScoringEvent{
						PlayerID:        playerID,
						PlayerName:      gb.Players[playerID].Name,
						Points:          points,
						FeatureZones:    group.Zones,
						MeepleCoord:     meepleCoord,
						MeepleZoneIndex: meepleZoneIndex,
					}
				case FeatureField:
					touchedCities := gb.getTouchedCompletedCitiesFrom(group, completedCities)
					event = &FieldScoringEvent{
						PlayerID:        playerID,
						PlayerName:      gb.Players[playerID].Name,
						Points:          points,
						FeatureZones:    group.Zones,
						TouchedCities:   touchedCities,
						MeepleCoord:     meepleCoord,
						MeepleZoneIndex: meepleZoneIndex,
					}
				}
				scoringEvents = append(scoringEvents, event)
			}
		}
		scoringEvents = append(scoringEvents, gb.featureScored(group, true)...)

		// At game end, meeples remain on the board (consistent with Board Game Arena)
		// They stay active for display purposes but are not returned to players
		// Unlike normal gameplay where meeples are marked inactive when returned to player pool

		gb.ScoredFeatures[group.ID] = true
	}

	return scoringEvents
}

// getTouchedCompletedCitiesFrom returns completed cities that the field touches, using pre-computed completed cities
// This is an optimized version that avoids redundant RebuildFeatureMap() calls
func (gb *GameBoard) getTouchedCompletedCitiesFrom(fieldGroup *FeatureGroup, completedCities []*FeatureGroup) []*FeatureGroup {
	if fieldGroup.Type != FeatureField {
		return nil
	}

	// Count unique completed cities that this field touches
	touchedCities := make(map[string]bool)
	var result []*FeatureGroup

	for _, fieldZoneCoord := range fieldGroup.Zones {
		// Get the actual tile and zone for this field zone
		fieldTile, exists := gb.TileAt(fieldZoneCoord.Coord)
		if !exists {
			continue
		}
		if fieldZoneCoord.ZoneIndex >= len(fieldTile.Tile.Zones) {
			continue
		}
		fieldZone := fieldTile.Tile.Zones[fieldZoneCoord.ZoneIndex]

		// First, check for same-tile adjacency: field and city zones on the same tile
		// are adjacent if their edge segments are physically next to each other,
		// OR if the field is a center zone (which touches all other zones on the tile)
		for cityZoneIndex, cityZone := range fieldTile.Tile.Zones {
			if cityZone.Type != FeatureCity {
				continue
			}

			// Check adjacency
			adjacent := false

			// Special case: center zones (like monasteries or center fields) touch all other zones
			if fieldZone.Center {
				adjacent = true
			} else {
				// Check if any field edge segment is adjacent to any city edge segment
				for _, fieldSeg := range fieldZone.Edges {
					for _, citySeg := range cityZone.Edges {
						if gb.areSegmentsAdjacentOnTile(fieldSeg, citySeg, fieldTile.Tile) {
							adjacent = true
							break
						}
					}
					if adjacent {
						break
					}
				}
			}

			if adjacent {
				// These zones are adjacent on the same tile
				// Check if this city zone belongs to a completed city
				for _, city := range completedCities {
					for _, completedCityZone := range city.Zones {
						if completedCityZone.Coord == fieldZoneCoord.Coord && completedCityZone.ZoneIndex == cityZoneIndex {
							cityKey := city.ID
							if !touchedCities[cityKey] {
								touchedCities[cityKey] = true
								result = append(result, city)
							}
							break
						}
					}
				}
			}
		}

		// Second, check cross-tile adjacency: field edges that connect to city edges on neighboring tiles
		for _, fieldSegment := range fieldZone.Edges {
			direction := fieldSegment.BaseDirection()
			neighborCoord := fieldZoneCoord.Coord.neighbor(direction)
			neighborTile, exists := gb.TileAt(neighborCoord)
			if !exists {
				continue
			}

			// Check if the opposite edge segment connects to a city zone
			oppositeSegment := opposite(fieldSegment)
			for zoneIndex, neighborZone := range neighborTile.Tile.Zones {
				if neighborZone.Type != FeatureCity {
					continue
				}

				// Check if this city zone has an edge segment that matches the opposite segment
				for _, edge := range neighborZone.Edges {
					if edge == oppositeSegment {
						// This field zone edge connects to a city zone edge
						// Check if this city zone belongs to any completed city
						for _, city := range completedCities {
							for _, cityZone := range city.Zones {
								if cityZone.Coord == neighborCoord && cityZone.ZoneIndex == zoneIndex {
									// Use city ID as key to ensure we only count each completed city once
									// regardless of how many zones/tiles the city spans
									cityKey := city.ID
									if !touchedCities[cityKey] {
										touchedCities[cityKey] = true
										result = append(result, city)
									}
									break
								}
							}
						}
						break
					}
				}
			}
		}
	}

	return result
}

// areSegmentsAdjacent checks if two edge segments are physically next to each other on a tile
// For example: NorthFull is adjacent to WestNorth, WestFull, EastFull, EastNorth
func (gb *GameBoard) areSegmentsAdjacent(seg1, seg2 EdgeSegment) bool {
	// Check if seg2 is in seg1's adjacency list
	for _, adj := range segmentAdjacency[seg1] {
		if adj == seg2 {
			return true
		}
	}

	return false
}

// segmentAdjacency lists, for each edge segment, the segments that share a
// corner with it or sit next to it along the perimeter.
var segmentAdjacency = map[EdgeSegment][]EdgeSegment{
	NorthFull: {WestNorth, WestFull, EastFull, EastNorth, WestHalfNorth, EastHalfNorth},
	NorthWest: {WestNorth, WestFull, NorthMid, WestHalfNorth},
	NorthMid:  {NorthWest, NorthEast},
	NorthEast: {NorthMid, EastNorth, EastFull, EastHalfNorth},
	EastFull:  {NorthEast, NorthFull, SouthFull, SouthEast, NorthHalfEast, SouthHalfEast},
	EastNorth: {NorthEast, NorthFull, EastMid, NorthHalfEast},
	EastMid:   {EastNorth, EastSouth},
	EastSouth: {EastMid, SouthEast, SouthFull, SouthHalfEast},
	SouthFull: {EastSouth, EastFull, WestFull, WestSouth, EastHalfSouth, WestHalfSouth},
	SouthEast: {EastSouth, EastFull, SouthMid, EastHalfSouth},
	SouthMid:  {SouthEast, SouthWest},
	SouthWest: {SouthMid, WestSouth, WestFull, WestHalfSouth},
	WestFull:  {SouthWest, SouthFull, NorthFull, NorthWest, NorthHalfWest, SouthHalfWest},
	WestSouth: {SouthWest, SouthFull, WestMid, SouthHalfWest},
	WestMid:   {WestSouth, WestNorth},
	WestNorth: {WestMid, NorthWest, NorthFull, NorthHalfWest},

	NorthHalfWest: {WestNorth, WestFull, WestHalfNorth},
	NorthHalfEast: {EastNorth, EastFull, EastHalfNorth},
	EastHalfNorth: {NorthEast, NorthFull, NorthHalfEast},
	EastHalfSouth: {SouthEast, SouthFull, SouthHalfEast},
	SouthHalfEast: {EastSouth, EastFull, EastHalfSouth},
	SouthHalfWest: {WestSouth, WestFull, WestHalfSouth},
	WestHalfNorth: {NorthWest, NorthFull, NorthHalfWest},
	WestHalfSouth: {SouthWest, SouthFull, SouthHalfWest},
}

// oppositeFullEdgesAdjacent returns true if seg1 and seg2 are opposite full edges
// (NorthFull/SouthFull or EastFull/WestFull) and no zone on the tile separates them.
// A zone separates North/South if it has segments on both East and West sides;
// it separates East/West if it has segments on both North and South sides.
func oppositeFullEdgesAdjacent(seg1, seg2 EdgeSegment, tile Tile) bool {
	var isNorthSouth, isEastWest bool
	if (seg1 == NorthFull && seg2 == SouthFull) || (seg1 == SouthFull && seg2 == NorthFull) {
		isNorthSouth = true
	} else if (seg1 == EastFull && seg2 == WestFull) || (seg1 == WestFull && seg2 == EastFull) {
		isEastWest = true
	} else {
		return false
	}
	for _, z := range tile.Zones {
		hasEast, hasWest := false, false
		hasNorth, hasSouth := false, false
		for _, e := range z.Edges {
			switch e.BaseDirection() {
			case East:
				hasEast = true
			case West:
				hasWest = true
			case North:
				hasNorth = true
			case South:
				hasSouth = true
			}
		}
		if isNorthSouth && hasEast && hasWest {
			return false
		}
		if isEastWest && hasNorth && hasSouth {
			return false
		}
	}
	return true
}

// areSegmentsAdjacentOnTile returns true if two segments are adjacent on a tile,
// either by perimeter adjacency or by being opposite full edges with no separator.
func (gb *GameBoard) areSegmentsAdjacentOnTile(seg1, seg2 EdgeSegment, tile Tile) bool {
	if (seg1 == NorthFull && seg2 == SouthFull) || (seg1 == SouthFull && seg2 == NorthFull) ||
		(seg1 == EastFull && seg2 == WestFull) || (seg1 == WestFull && seg2 == EastFull) {
		return oppositeFullEdgesAdjacent(seg1, seg2, tile)
	}
	return gb.areSegmentsAdjacent(seg1, seg2)
}

// IsCreator checks if the given player ID is the creator of the game
func (gb *GameBoard) IsCreator(playerID string) bool {
	return gb.CreatorID == playerID
}

// StartTurnTimer records when the current turn began (shown as "waiting since")
func (gb *GameBoard) StartTurnTimer() {
	now := time.Now()
	gb.TurnStartTime = &now
}

// ClearTurnTimer clears the turn start timestamp
func (gb *GameBoard) ClearTurnTimer() {
	gb.TurnStartTime = nil
}

// GetEmptyAdjacentPositions returns all empty positions adjacent to placed tiles
func (gb *GameBoard) GetEmptyAdjacentPositions() []Coord {
	// If no tiles placed, return origin
	if len(gb.tileMap) == 0 {
		return []Coord{{X: 0, Y: 0}}
	}

	// For each placed tile, collect the empty neighbours, once each
	seen := make(map[Coord]bool, len(gb.Tiles)*2)
	result := make([]Coord, 0, len(gb.Tiles)*2)
	for _, placedTile := range gb.Tiles {
		for _, dir := range sides {
			c := placedTile.Coord.neighbor(dir)
			if _, exists := gb.tileMap[c]; !exists && !seen[c] {
				seen[c] = true
				result = append(result, c)
			}
		}
	}

	// Sort coordinates for deterministic ordering (map iteration is non-deterministic)
	sort.Slice(result, func(i, j int) bool {
		if result[i].X != result[j].X {
			return result[i].X < result[j].X
		}
		return result[i].Y < result[j].Y
	})

	return result
}

// CanPlaceTileAtIgnorePhase is CanPlaceTileAt without the phase check: the
// board rules and every expansion's CanPlace rule.
func (gb *GameBoard) CanPlaceTileAtIgnorePhase(coord Coord, tile Tile) error {
	return gb.canPlace(coord, tile)
}

// GetValidPlacementsForTile lists every position and rotation where tile
// may go, by the same rules as CanPlaceTileAt (expansion rules included).
func (gb *GameBoard) GetValidPlacementsForTile(tile Tile) []ValidPlacement {
	emptyPositions := gb.GetEmptyAdjacentPositions()
	validPlacements := []ValidPlacement{}

	// Work out each rotation once, not once per position.
	rotations := [4]int{0, 90, 180, 270}
	if tile.fitsAll() {
		// Every rotation of a tile like this is the same move: list it once.
		validPlacements = make([]ValidPlacement, 0, len(emptyPositions))
		for _, coord := range emptyPositions {
			if gb.canPlace(coord, tile) == nil {
				validPlacements = append(validPlacements, ValidPlacement{Coord: coord, Rotations: []int{0}})
			}
		}
		return validPlacements
	}
	var rotated [4]Tile
	for i, r := range rotations {
		rotated[i] = tile.Rotated(r)
	}

	// Test each empty position
	for _, coord := range emptyPositions {
		validRotations := []int{}

		// Test all 4 rotations
		for i, rotation := range rotations {
			if err := gb.canPlace(coord, rotated[i]); err == nil {
				validRotations = append(validRotations, rotation)
			}
		}

		// If at least one rotation is valid, add this position
		if len(validRotations) > 0 {
			validPlacements = append(validPlacements, ValidPlacement{
				Coord:     coord,
				Rotations: validRotations,
			})
		}
	}

	return validPlacements
}

// GetValidPlacementsForPlayer calculates valid placements for all tiles in the current player's rack
func (gb *GameBoard) GetValidPlacementsForPlayer() map[string][]ValidPlacement {
	// Only calculate if game is playing and in place phase
	if gb.State != GameStatePlaying || gb.Turn.Phase != PhasePlace {
		return nil
	}

	// Get current player
	player, exists := gb.Players[gb.Turn.PlayerID]
	if !exists || len(player.TileRack) == 0 {
		return nil
	}

	validPlacements := make(map[string][]ValidPlacement)

	// Calculate valid placements for each tile in player's rack
	for _, tile := range player.TileRack {
		placements := gb.GetValidPlacementsForTile(tile)
		if len(placements) > 0 {
			validPlacements[tile.ID] = placements
		}
	}

	return validPlacements
}

// GetValidMeeplePlacementsForPlayer lists the zones of the tile just placed
// where the current player may put an ordinary meeple, by the same rules as
// CanPlaceMeepleAt. River zones are never listed.
func (gb *GameBoard) GetValidMeeplePlacementsForPlayer() []int {
	// Only calculate if game is playing and in meeple phase
	if gb.State != GameStatePlaying || gb.Turn.Phase != PhaseMeeple {
		return nil
	}

	// Get current player
	player, exists := gb.Players[gb.Turn.PlayerID]
	if !exists || player.Meeples <= 0 {
		return nil
	}
	return gb.openMeepleZones()
}

// openMeepleZones lists the zones of the tile just placed that the current
// player may claim, whatever pieces they have in hand.
func (gb *GameBoard) openMeepleZones() []int {
	// Must have a last placed tile
	if gb.LastPlacedTile == nil {
		return nil
	}

	// Get the tile at the last placed position
	tile, exists := gb.tileMap[*gb.LastPlacedTile]
	if !exists {
		return nil
	}

	validZones := []int{}
	// Which feature each zone of the new tile belongs to; one rebuild serves
	// every zone.
	featureMap := gb.RebuildFeatureMap()

	// Check each zone on the last placed tile
	for zoneIndex := range tile.Tile.Zones {
		// Check if there's already a meeple on this specific tile and zone
		hasMeeple := false
		for _, m := range gb.Meeples {
			if m.Active && m.Coord == *gb.LastPlacedTile && m.ZoneIndex == zoneIndex {
				hasMeeple = true
				break
			}
		}
		if hasMeeple {
			continue
		}

		// Check if the connected feature network already has a meeple
		targetZone := tile.Tile.Zones[zoneIndex]
		if targetZone.Type.closedToMeeples() {
			continue
		}

		// Find the feature group that contains this specific zone
		last := *gb.LastPlacedTile
		hasFeatureMeeple := false
		for _, group := range featureMap {
			if group.Type != targetZone.Type {
				continue
			}

			// Check if this zone is part of this feature group
			isPartOfGroup := false
			for _, zoneCoord := range group.Zones {
				if zoneCoord.Coord == last && zoneCoord.ZoneIndex == zoneIndex {
					isPartOfGroup = true
					break
				}
			}

			// If this zone is part of a feature group that already has meeples, reject placement
			if isPartOfGroup && len(group.Meeples) > 0 {
				hasFeatureMeeple = true
				break
			}
		}

		if !hasFeatureMeeple && gb.expansionsAllowMeeple(gb.Turn.PlayerID, last, zoneIndex) == nil {
			validZones = append(validZones, zoneIndex)
		}
	}

	return validZones
}

// CanAnyPlayerMove checks if any player has tiles and can make a valid placement
func (gb *GameBoard) CanAnyPlayerMove() bool {
	if len(gb.DrawPile) > 0 {
		return true // Tiles available, players can potentially draw
	}

	// No tiles in draw pile, check if any player can place their current tiles
	emptyPositions := gb.GetEmptyAdjacentPositions()
	if len(emptyPositions) == 0 {
		return false
	}

	for _, player := range gb.Players {
		for _, tile := range player.TileRack {
			rotated := [4]Tile{tile, tile.Rotated(90), tile.Rotated(180), tile.Rotated(270)}
			for _, coord := range emptyPositions {
				for _, rt := range rotated {
					if err := gb.canPlace(coord, rt); err == nil {
						return true
					}
				}
			}
		}
	}

	return false
}

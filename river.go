package tileengine

import (
	"fmt"
	"slices"
	"sort"
)

// The river expansion: a river of 12 tiles that is laid before any other
// tile. It follows the classic single-river rules.
//
//   - Setup: the spring goes down at (0,0) before the first turn, flowing
//     east. The other river tiles go on top of the draw pile, in the order
//     the shuffle left them, with the lake last.
//   - Placement: a river tile must continue the river, at its open end. A
//     bend may not turn the same way (left or right) as the previous bend
//     on the river, even with straight tiles between them; this stops the
//     river turning back on itself. No other tile may be placed while a
//     river tile is still in the pile or in a rack.
//   - A river tile that fits nowhere is discarded and replaced by the next
//     tile, as for any tile (DiscardUnplayableTile).
//   - Meeples may go on a river tile's roads, cities, monastery and fields,
//     never on the river itself, and the river scores nothing. Placing the
//     lake is a normal turn.
//
// The expansion works with a TileLookahead of 1 only: with more tiles in
// hand, a player could hold the lake while the river is unfinished, so
// NewGame refuses it.
const (
	RiverExpansionID = "river"
	RiverVersion     = 1

	riverSpringID = "river-spring"
	riverLakeID   = "river-lake"
)

// RiverExpansion returns the river expansion, as registered under
// RiverExpansionID. Switch it on with
//
//	cfg.Expansions = append(cfg.Expansions, tileengine.RiverExpansion().Ref())
func RiverExpansion() *Expansion {
	return riverExpansion
}

var riverExpansion = &Expansion{
	ID:               RiverExpansionID,
	Version:          RiverVersion,
	Tiles:            riverTiles,
	MaxTileLookahead: 1,
	Rules: ExpansionRules{
		Deal:     riverDeal,
		CanPlace: riverCanPlace,
	},
}

func init() {
	RegisterExpansion(riverExpansion)
}

// riverZone returns the index of the tile's river zone, or -1 if it has none.
func riverZone(t Tile) int {
	for i, z := range t.Zones {
		if z.Type == FeatureRiver {
			return i
		}
	}
	return -1
}

// riverDeal puts the spring down and the other river tiles on top of the
// pile, keeping the order the shuffle gave them, with the lake last. A river
// that forks (see RiverTwoExpansion) forks at once, and has a lake for each
// arm: one last, and one somewhere among the rest. With both rivers in the
// game they are laid as one, so the second spring and the third lake stay in
// the box. It leaves a river that is dealt already as it is.
func riverDeal(gb *GameBoard) error {
	forks := slices.Contains(gb.DrawPile, riverForkID)
	var springs, first, middle, last, rest []string
	for _, id := range gb.DrawPile {
		switch {
		case id == riverSpringID || id == riverTwoSpringID:
			springs = append(springs, id)
		case id == riverForkID:
			first = append(first, id)
		case id == riverLakeID && forks:
			// a third lake
		case id == riverLakeID || id == riverTwoLakeID:
			last = append(last, id)
		case riverTileKey(id):
			middle = append(middle, id)
		default:
			rest = append(rest, id)
		}
	}
	if len(springs) > 0 {
		sort.Strings(springs) // so it is always the same one
		rotation := 0
		if springs[0] == riverTwoSpringID {
			rotation = 270 // it is drawn flowing south
		}
		if err := gb.PlaceStartTile(Coord{0, 0}, springs[0], rotation); err != nil {
			return fmt.Errorf("river: can't place the spring: %v", err)
		}
	}
	gb.DrawPile = slices.Concat(first, middle, last, rest)
	return nil
}

func riverTileKey(id string) bool {
	if _, ok := riverTiles[id]; ok {
		return true
	}
	_, ok := riverTwoTiles[id]
	return ok
}

// riverWaiting reports whether a river tile is still in a rack or the pile.
func riverWaiting(gb *GameBoard) bool {
	for _, p := range gb.Players {
		for _, t := range p.TileRack {
			if riverZone(t) >= 0 {
				return true
			}
		}
	}
	for _, id := range gb.DrawPile {
		if riverTileKey(id) {
			return true
		}
	}
	return false
}

// riverEnd is a place where the river leaves a tile with no tile beyond it.
type riverEnd struct {
	at      Coord     // the empty square the river flows into
	heading Direction // the way the river flows into it
	bend    turn      // the way its last bend turned, straight if it has none yet
}

// openRiverEnds lists the river's open ends, following it from its spring,
// the first river tile placed. A river that forks can have two until its
// lakes close it.
func openRiverEnds(gb *GameBoard) []riverEnd {
	var ends []riverEnd
	steps := 0
	var follow func(end riverEnd)
	follow = func(end riverEnd) {
		placed, taken := gb.tileMap[end.at]
		if !taken {
			ends = append(ends, end)
			return
		}
		zi := riverZone(placed.Tile)
		if steps++; zi < 0 || steps > 2*len(gb.Tiles) {
			return
		}
		if placed.Tile.ID == fortRiverIn { // under the fortress and out on the far side
			follow(riverEnd{at: fortExit, heading: East, bend: end.bend})
			return
		}
		for _, out := range riverExits(placed.Tile.Zones[zi], oppositeSide(end.heading)) {
			next := riverEnd{at: end.at.neighbor(out), heading: out, bend: end.bend}
			if t := turnOf(end.heading, out); t != straight {
				next.bend = t
			}
			follow(next)
		}
	}
	for _, placed := range gb.Tiles {
		if zi := riverZone(placed.Tile); zi >= 0 && len(placed.Tile.Zones[zi].Edges) == 1 {
			d := placed.Tile.Zones[zi].Edges[0].BaseDirection()
			follow(riverEnd{at: placed.Coord.neighbor(d), heading: d})
			break
		}
	}
	return ends
}

type turn int

const (
	straight turn = iota
	turnLeft
	turnRight
)

func (t turn) String() string {
	switch t {
	case turnLeft:
		return "left"
	case turnRight:
		return "right"
	}
	return "straight"
}

// clockwise is the side 90 degrees clockwise from d.
func clockwise(d Direction) Direction {
	switch d {
	case North:
		return East
	case East:
		return South
	case South:
		return West
	}
	return North
}

// turnOf is the turn a river makes when it flows in heading `in` and leaves
// the tile through side `out`.
func turnOf(in, out Direction) turn {
	switch out {
	case clockwise(in):
		return turnRight
	case oppositeSide(clockwise(in)):
		return turnLeft
	}
	return straight
}

// riverExits are the sides a river zone leaves by when it is entered from
// side `from`: none for a lake, and two for a fork.
func riverExits(zone FeatureZone, from Direction) []Direction {
	var out []Direction
	for _, seg := range zone.Edges {
		if d := seg.BaseDirection(); d != from {
			out = append(out, d)
		}
	}
	return out
}

// riverCanPlace is the river's placement rule. It reads the board only.
func riverCanPlace(gb *GameBoard, coord Coord, tile Tile) error {
	zi := riverZone(tile)
	if zi < 0 {
		if riverWaiting(gb) {
			return fmt.Errorf("the river must be finished before other tiles are placed")
		}
		return nil
	}
	ends := openRiverEnds(gb)
	for _, end := range ends {
		if end.at != coord {
			continue
		}
		from := oppositeSide(end.heading)
		zone := tile.Zones[zi]
		if !slices.Contains(zone.Edges, midOf(from)) {
			continue
		}
		exits := riverExits(zone, from)
		for _, out := range exits {
			// Two arms may not run into each other.
			if slices.ContainsFunc(ends, func(other riverEnd) bool { return other.at != coord && other.at == coord.neighbor(out) }) {
				return fmt.Errorf("the river can't run into its other arm")
			}
			if t := turnOf(end.heading, out); len(exits) == 1 && t != straight && t == end.bend {
				return fmt.Errorf("the river can't bend %s twice in a row", t)
			}
		}
		return nil
	}
	return fmt.Errorf("a river tile must continue the river from its open end")
}

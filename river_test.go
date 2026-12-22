package tileengine

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRiverExpansionIsRegisteredAndValid(t *testing.T) {
	e, err := GetExpansion(RiverExpansionID)
	require.NoError(t, err)
	assert.Same(t, RiverExpansion(), e)
	require.NoError(t, ValidateExpansion(e))
	assert.Equal(t, 1, e.Version)
	assert.Equal(t, 1, e.MaxTileLookahead)

	require.Len(t, e.Tiles, 12)
	ends := map[string]int{}
	for key, tile := range e.Tiles {
		assert.Equal(t, key, tile.ID, "a river tile's key is its ID")
		assert.Equal(t, 1, tile.Count, "one of each river tile")
		zi := riverZone(tile)
		require.GreaterOrEqual(t, zi, 0, "%s has a river", key)
		for i, z := range tile.Zones {
			if i != zi {
				assert.NotEqual(t, FeatureRiver, z.Type, "%s has one river", key)
			}
		}
		ends[key] = len(tile.Zones[zi].Edges)
	}
	assert.Equal(t, 1, ends[riverSpringID])
	assert.Equal(t, 1, ends[riverLakeID])
	for i := 1; i <= 10; i++ {
		assert.Equal(t, 2, ends[fmt.Sprintf("river-%02d", i)])
	}
}

// sideCode is a tile's four sides, north first and clockwise: c city,
// r river, d road, f field.
func sideCode(tile Tile) string {
	code := []byte("ffff")
	for _, z := range tile.Zones {
		for _, e := range z.Edges {
			i := sideIndex(e.BaseDirection())
			switch z.Type {
			case FeatureCity:
				code[i] = 'c'
			case FeatureRiver:
				code[i] = 'r'
			case FeatureRoad:
				code[i] = 'd'
			}
		}
	}
	// The smallest of its four turns, so turning a tile doesn't change it.
	best := string(code)
	for i := 1; i < 4; i++ {
		if turned := string(code[i:]) + string(code[:i]); turned < best {
			best = turned
		}
	}
	return best
}

func TestRiverTilesMatchThePhysicalSet(t *testing.T) {
	want := map[string]string{
		riverSpringID: "fffr", // the spring
		riverLakeID:   "fffr", // the lake
		"river-01":    "frfr", // straight
		"river-02":    "frfr", // straight
		"river-03":    "ffrr", // bend
		"river-04":    "ffrr", // bend
		"river-05":    "crcr", // between two cities
		"river-06":    "ccrr", // bend beside a corner city
		"river-07":    "crdr", // city road crossing the river
		"river-08":    "drfr", // monastery road crossing the river
		"river-09":    "ddrr", // river bend beside a road bend
		"river-10":    "drdr", // road bridge
	}
	got := map[string]string{}
	for id, tile := range riverTiles {
		got[id] = sideCode(tile)
	}
	assert.Equal(t, want, got)

	// The two road crossings reach both banks, so each bank's field is split.
	for _, id := range []string{"river-07", "river-08"} {
		fields := 0
		for _, z := range riverTiles[id].Zones {
			if z.Type == FeatureField {
				fields++
			}
		}
		assert.Equal(t, map[string]int{"river-07": 4, "river-08": 3}[id], fields, id)
	}
}

func riverConfig(lookahead int) GameConfig {
	cfg := DefaultGameConfig()
	cfg.TileLookahead = lookahead
	cfg.Expansions = []ExpansionRef{RiverExpansion().Ref()}
	return cfg
}

func TestRiverRefusesALookaheadAboveOne(t *testing.T) {
	_, err := NewGame("p1", riverConfig(2))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "TileLookahead")
	_, err = NewGame("p1", riverConfig(1))
	assert.NoError(t, err)
}

// startedRiverGame is a started River game with the given players and seed.
func startedRiverGame(t *testing.T, players int, seed int64) *GameBoard {
	t.Helper()
	b, err := NewGame("p0", riverConfig(1))
	require.NoError(t, err)
	for i := 0; i < players; i++ {
		require.NoError(t, b.AddPlayer(fmt.Sprintf("p%d", i), fmt.Sprintf("Player %d", i)))
	}
	b.SetRNG(rand.New(rand.NewSource(seed)))
	require.NoError(t, b.StartGame())
	return b
}

// dealOrder is every tile still to be played, in the order players get them.
func dealOrder(b *GameBoard) []string {
	var ids []string
	for _, pid := range b.Order {
		for _, tile := range b.Players[pid].TileRack {
			ids = append(ids, tile.ID)
		}
	}
	return append(ids, b.DrawPile...)
}

func TestRiverSetup(t *testing.T) {
	orders := map[string]bool{}
	for seed := int64(1); seed <= 20; seed++ {
		players := 2 + int(seed)%4
		b := startedRiverGame(t, players, seed)

		require.Len(t, b.Tiles, 1, "only the spring is down before the first turn")
		spring := b.Tiles[0]
		assert.Equal(t, Coord{0, 0}, spring.Coord)
		assert.Equal(t, riverSpringID, spring.Tile.ID)
		assert.Equal(t, 0, spring.Tile.Rotation)
		assert.Empty(t, spring.PlacedBy)

		order := dealOrder(b)
		for i, id := range order {
			switch {
			case i < 10:
				assert.True(t, riverTileKey(id) && id != riverLakeID && id != riverSpringID, "seed %d: tile %d is %s", seed, i, id)
			case i == 10:
				assert.Equal(t, riverLakeID, id, "seed %d: the lake comes 11th", seed)
			default:
				assert.False(t, riverTileKey(id), "seed %d: tile %d is %s", seed, i, id)
			}
		}
		assert.Equal(t, order, dealOrder(startedRiverGame(t, players, seed)), "same seed, same deal")
		orders[strings.Join(order[:10], ",")] = true
	}
	assert.Greater(t, len(orders), 10, "the river tiles come in a different order from game to game")
}

// turnedRiverTile turns a river tile so its river flows in heading `in`
// and leaves through side `out` (or ends, for the lake).
func turnedRiverTile(t *testing.T, id string, in, out Direction) Tile {
	t.Helper()
	for _, r := range []int{0, 90, 180, 270} {
		tile := riverTiles[id].Rotated(r)
		edges := tile.Zones[riverZone(tile)].Edges
		var sides []Direction
		for _, e := range edges {
			sides = append(sides, e.BaseDirection())
		}
		if sides[0] != oppositeSide(in) && (len(sides) == 1 || sides[1] != oppositeSide(in)) {
			continue
		}
		if len(sides) == 1 || sides[0] == out || sides[1] == out {
			return tile
		}
	}
	t.Fatalf("%s can't flow %s then %s", id, in, out)
	return Tile{}
}

func TestRiverPlacementRules(t *testing.T) {
	b := startedRiverGame(t, 2, 1)
	can := func(c Coord, tile Tile) error { return riverCanPlace(b, c, tile) }

	// The spring flows east, so the river goes on at (1,0) only.
	straightE := turnedRiverTile(t, "river-01", East, East)
	assert.NoError(t, can(Coord{1, 0}, straightE))
	assert.ErrorContains(t, can(Coord{0, 1}, straightE), "continue the river")
	assert.ErrorContains(t, can(Coord{-1, 0}, straightE), "continue the river")
	straightN := turnedRiverTile(t, "river-01", North, North)
	assert.ErrorContains(t, can(Coord{1, 0}, straightN), "continue the river", "the river must flow in from the spring")

	// A first bend may go either way.
	rightE := turnedRiverTile(t, "river-03", East, South)
	leftE := turnedRiverTile(t, "river-03", East, North)
	assert.NoError(t, can(Coord{1, 0}, rightE))
	assert.NoError(t, can(Coord{1, 0}, leftE))

	// After a right bend and a straight, another right bend is refused and
	// a left bend is fine: the straight doesn't reset the rule.
	putTile(b, Coord{1, 0}, rightE, "p0")
	putTile(b, Coord{1, -1}, turnedRiverTile(t, "river-02", South, South), "p1")
	assert.Equal(t, turnRight, openRiverEnds(b)[0].bend)
	assert.ErrorContains(t, can(Coord{1, -2}, turnedRiverTile(t, "river-04", South, West)), "can't bend right twice")
	assert.ErrorContains(t, can(Coord{1, -2}, turnedRiverTile(t, "river-09", South, West)), "can't bend right twice")
	assert.NoError(t, can(Coord{1, -2}, turnedRiverTile(t, "river-04", South, East)))
	assert.NoError(t, can(Coord{1, -2}, turnedRiverTile(t, "river-01", South, South)))
	assert.NoError(t, can(Coord{1, -2}, turnedRiverTile(t, riverLakeID, South, South)))

	// After a left bend, the next bend must turn right.
	putTile(b, Coord{1, -2}, turnedRiverTile(t, "river-06", South, East), "p0")
	assert.Equal(t, turnLeft, openRiverEnds(b)[0].bend)
	assert.ErrorContains(t, can(Coord{2, -2}, turnedRiverTile(t, "river-04", East, North)), "can't bend left twice")
	assert.NoError(t, can(Coord{2, -2}, turnedRiverTile(t, "river-04", East, South)))

	// The lake closes the river: no open end is left.
	putTile(b, Coord{2, -2}, turnedRiverTile(t, riverLakeID, East, East), "p1")
	assert.Empty(t, openRiverEnds(b))
	assert.ErrorContains(t, can(Coord{3, -2}, straightE), "continue the river")
}

func TestOtherTilesWaitForTheRiver(t *testing.T) {
	b := startedRiverGame(t, 3, 2)
	land := b.TileCatalog["tile-E"]
	assert.ErrorContains(t, riverCanPlace(b, Coord{0, 1}, land), "river must be finished")

	// Through the engine too: no land tile has a legal place.
	b.Players[b.Turn.PlayerID].TileRack = []Tile{land}
	assert.Empty(t, b.GetValidPlacementsForPlayer()[land.ID])

	// Once no river tile is left to play, land tiles may go anywhere they fit.
	for _, p := range b.Players {
		p.TileRack = nil
	}
	var pile []string
	for _, id := range b.DrawPile {
		if !riverTileKey(id) {
			pile = append(pile, id)
		}
	}
	b.DrawPile = pile
	assert.NoError(t, riverCanPlace(b, Coord{0, 1}, land))
}

// riverRecord is what a played River game left behind.
type riverRecord struct {
	Board, Meeples, Events, Scores []string
	Discards                       int
	Save                           string
}

// playRiverGame plays a River game of random legal moves, checking the
// river's rules after every move, and saves and reloads it after saveAt
// turns if saveAt > 0.
func playRiverGame(t *testing.T, players int, seed int64, saveAt int) riverRecord {
	t.Helper()
	b := startedRiverGame(t, players, seed)
	moves := rand.New(rand.NewSource(seed * 17))
	var rec riverRecord
	turns := 0
	for b.State == GameStatePlaying {
		require.Less(t, turns+rec.Discards, 1000, "game should end")
		if saveAt > 0 && turns == saveAt {
			b = reloadBoard(t, b, true)
		}
		pid := b.Turn.PlayerID
		rack := b.Players[pid].TileRack
		valid := b.GetValidPlacementsForPlayer()
		for _, tile := range rack {
			for _, o := range valid[tile.ID] {
				for _, r := range o.Rotations {
					require.NoError(t, riverCanPlace(b, o.Coord, tile.Rotated(r)), "a legal move the river rules refuse")
				}
			}
			if riverWaiting(b) && len(valid[tile.ID]) > 0 {
				require.GreaterOrEqual(t, riverZone(tile), 0, "only river tiles are legal while the river is unfinished")
			}
		}
		held := ""
		for _, tile := range rack {
			if len(valid[tile.ID]) > 0 {
				held = tile.ID
				break
			}
		}
		if held == "" {
			_, final, err := b.DiscardUnplayableTile(pid, rack[0].ID)
			require.NoError(t, err)
			rec.Discards++
			rec.Events = append(rec.Events, riverEventLines(t, b, turns, final)...)
			continue
		}
		opts := valid[held]
		o := opts[moves.Intn(len(opts))]
		require.NoError(t, b.PlaceTileByID(pid, o.Coord, held, o.Rotations[moves.Intn(len(o.Rotations))]))
		if z := b.GetValidMeeplePlacementsForPlayer(); len(z) > 0 && moves.Intn(2) == 0 {
			require.NoError(t, b.PlaceMeeple(o.Coord, z[moves.Intn(len(z))], pid))
		}
		scored, final, err := b.EndTurn()
		require.NoError(t, err)
		rec.Events = append(rec.Events, riverEventLines(t, b, turns, scored)...)
		rec.Events = append(rec.Events, riverEventLines(t, b, turns, final)...)
		turns++
	}
	checkFinishedRiver(t, b)

	for _, p := range b.Tiles {
		rec.Board = append(rec.Board, fmt.Sprintf("%d,%d %s r%d %s", p.Coord.X, p.Coord.Y, p.Tile.ID, p.Tile.Rotation, p.PlacedBy))
	}
	for _, m := range b.Meeples {
		rec.Meeples = append(rec.Meeples, fmt.Sprintf("%d,%d#%d %s %v", m.Coord.X, m.Coord.Y, m.ZoneIndex, m.PlayerID, m.Active))
	}
	for _, id := range b.Order {
		rec.Scores = append(rec.Scores, fmt.Sprintf("%s %d %d", id, b.Players[id].InGameScore, b.Players[id].TotalScore))
	}
	data, err := json.Marshal(b)
	require.NoError(t, err)
	rec.Save = shortHash(string(data))
	return rec
}

// riverEventLines records scoring events, checking none scores a river.
func riverEventLines(t *testing.T, b *GameBoard, turn int, events []ScoringEvent) []string {
	t.Helper()
	var lines []string
	for _, e := range events {
		for _, z := range e.GetFeatureZones() {
			placed, ok := b.tileMap[z.Coord]
			require.True(t, ok)
			require.NotEqual(t, FeatureRiver, placed.Tile.Zones[z.ZoneIndex].Type, "a river scored")
		}
		lines = append(lines, replayEventLine(turn, "", e))
	}
	return lines
}

// checkFinishedRiver checks a finished game's board: the river tiles came
// first, form one river from the spring, never bend the same way twice in
// a row, and carry no meeple.
func checkFinishedRiver(t *testing.T, b *GameBoard) {
	t.Helper()
	river := 0
	for i, p := range b.Tiles {
		if riverZone(p.Tile) >= 0 {
			river++
			require.Equal(t, i+1, river, "a land tile was placed before river tile %s", p.Tile.ID)
		}
	}
	require.Equal(t, riverSpringID, b.Tiles[0].Tile.ID)

	// Walk the river from the spring.
	at, heading := Coord{0, 0}, Direction(East)
	walked, last := 1, straight
	for {
		at = at.neighbor(heading)
		placed, ok := b.tileMap[at]
		if !ok || riverZone(placed.Tile) < 0 {
			break
		}
		walked++
		exits := riverExits(placed.Tile.Zones[riverZone(placed.Tile)], oppositeSide(heading))
		if len(exits) == 0 {
			break
		}
		out := exits[0]
		if turn := turnOf(heading, out); turn != straight {
			require.NotEqual(t, last, turn, "the river bent %s twice in a row at %v", turn, at)
			last = turn
		}
		heading = out
	}
	require.Equal(t, river, walked, "every river tile is on the one river")

	for _, m := range b.Meeples {
		placed := b.tileMap[m.Coord]
		require.NotEqual(t, FeatureRiver, placed.Tile.Zones[m.ZoneIndex].Type, "a meeple on a river")
	}
}

func riverGameSeeds(t *testing.T) int64 {
	if testing.Short() {
		return 40
	}
	return 200
}

func TestRiverGamesPlayToTheEnd(t *testing.T) {
	meeplesOnRiverTiles, riverBankEvents, lakes := 0, 0, 0
	for seed := int64(1); seed <= riverGameSeeds(t); seed++ {
		rec := playRiverGame(t, 2+int(seed)%4, seed, 0)
		for _, line := range rec.Board {
			if strings.Contains(line, riverLakeID) {
				lakes++
			}
		}
		for _, line := range rec.Meeples {
			var x, y, zi int
			_, err := fmt.Sscanf(line, "%d,%d#%d", &x, &y, &zi)
			require.NoError(t, err)
			for _, b := range rec.Board[:12] {
				if strings.HasPrefix(b, fmt.Sprintf("%d,%d river-", x, y)) {
					meeplesOnRiverTiles++
				}
			}
		}
		for _, e := range rec.Events {
			if strings.Contains(e, "field") {
				riverBankEvents++
			}
		}
	}
	assert.Positive(t, meeplesOnRiverTiles, "meeples go on river tiles' other features")
	assert.Positive(t, riverBankEvents)
	assert.Positive(t, lakes, "the lake gets placed")
}

func TestRiverGamesAreRepeatable(t *testing.T) {
	for seed := int64(1); seed <= 20; seed++ {
		players := 2 + int(seed)%4
		first := playRiverGame(t, players, seed, 0)
		assert.Equal(t, first, playRiverGame(t, players, seed, 0), "seed %d", seed)
		// Saving and loading partway, during the river and after it, changes nothing.
		assert.Equal(t, first, playRiverGame(t, players, seed, 4), "seed %d saved during the river", seed)
		assert.Equal(t, first, playRiverGame(t, players, seed, 15), "seed %d saved after the river", seed)
	}
}

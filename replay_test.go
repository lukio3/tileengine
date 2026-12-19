package tileengine

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The replay file holds 50 seeded games as the engine played them at
// commit 4404b34, before expansions existed. Every change to the engine must
// replay them exactly: the same tiles in the same places, the same scoring
// events in the order reported (never sorted first), the same scores and the
// same saved JSON. Only regenerate it on purpose, with
//
//	go test -run TestReplayMain -update-replay
//
// and say why in the commit.
const replayFile = "testdata/replay_main.json"

var updateReplay = flag.Bool("update-replay", false, "rewrite "+replayFile+" from the current engine")

type replaySetup struct {
	Seed      int64 `json:"seed"`
	Players   int   `json:"players"`
	Lookahead int   `json:"lookahead"`
	SaveAt    int   `json:"saveAt"` // save to JSON and load again before this turn; 0 means never
}

type replayGame struct {
	Setup    replaySetup `json:"setup"`
	Order    []string    `json:"order"`
	Turns    int         `json:"turns"`
	Discards int         `json:"discards"`
	Board    []string    `json:"board"`   // tiles in placement order: x,y id rotation player
	Meeples  []string    `json:"meeples"` // x,y#zone player active
	Events   []string    `json:"events"`  // every scoring event, in the order the engine reported it
	Scores   []string    `json:"scores"`  // in turn order: player in-game total
	Winners  []string    `json:"winners"`
	SaveHash string      `json:"saveHash"` // sha256 of the finished board's JSON
}

// replaySetups lists the games: 2 to 5 players, lookahead 1 to 3, and some
// saved and loaded part-way through.
func replaySetups() []replaySetup {
	var out []replaySetup
	for seed := int64(1); seed <= 50; seed++ {
		s := replaySetup{Seed: seed, Players: 2 + int(seed%4), Lookahead: 1}
		if seed%5 == 0 {
			s.Lookahead = 2
		}
		if seed%10 == 0 {
			s.Lookahead = 3
		}
		if seed%7 == 0 {
			s.SaveAt = 20 + int(seed%11)
		}
		out = append(out, s)
	}
	return out
}

func shortHash(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:6])
}

func replayEventLine(turn int, when string, e ScoringEvent) string {
	zones := e.GetFeatureZones()
	return fmt.Sprintf("t%d %s %s %s %d zones=%d/%s meeple=%d,%d#%d", turn, when, e.GetFeatureType(), e.GetPlayerID(), e.GetPoints(),
		len(zones), shortHash(zones), e.GetMeepleCoord().X, e.GetMeepleCoord().Y, e.GetMeepleZoneIndex())
}

// reloadBoard saves b to JSON and loads it again, setting the catalog the
// way the README says to (CatalogFor) or the way it used to
// (MustGetTileCatalog). Both must give the same game.
func reloadBoard(t *testing.T, b *GameBoard, withCatalogFor bool) *GameBoard {
	t.Helper()
	data, err := json.Marshal(b)
	require.NoError(t, err)
	var loaded GameBoard
	require.NoError(t, json.Unmarshal(data, &loaded))
	if withCatalogFor {
		loaded.TileCatalog, err = CatalogFor(loaded.Config)
		require.NoError(t, err)
	} else {
		loaded.TileCatalog = MustGetTileCatalog(loaded.Config.TileCatalogID).Tiles
	}
	loaded.RebuildTileMap()
	return &loaded
}

// playReplay plays one game of random legal moves through the recommended
// API and records everything a player could see.
func playReplay(t *testing.T, s replaySetup) replayGame {
	t.Helper()
	cfg := DefaultGameConfig()
	cfg.TileLookahead = s.Lookahead
	b, err := NewGame("p0", cfg)
	require.NoError(t, err)
	for i := 0; i < s.Players; i++ {
		require.NoError(t, b.AddPlayer(fmt.Sprintf("p%d", i), fmt.Sprintf("Player %d", i)))
	}
	b.SetRNG(rand.New(rand.NewSource(s.Seed)))
	require.NoError(t, b.StartGame())
	moves := rand.New(rand.NewSource(s.Seed * 31))

	g := replayGame{Setup: s, Order: append([]string(nil), b.Order...)}
	for b.State == GameStatePlaying {
		require.Less(t, g.Turns+g.Discards, 1000, "game should end")
		if s.SaveAt > 0 && g.Turns == s.SaveAt {
			b = reloadBoard(t, b, s.Seed%2 == 1)
		}
		pid := b.Turn.PlayerID
		rack := b.Players[pid].TileRack
		valid := b.GetValidPlacementsForPlayer()
		// Play the first rack tile that fits anywhere, in rack order.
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
			g.Discards++
			for _, e := range final {
				g.Events = append(g.Events, replayEventLine(g.Turns, "final", e))
			}
			continue
		}
		opts := valid[held]
		o := opts[moves.Intn(len(opts))]
		require.NoError(t, b.PlaceTileByID(pid, o.Coord, held, o.Rotations[moves.Intn(len(o.Rotations))]))
		if z := b.GetValidMeeplePlacementsForPlayer(); len(z) > 0 && moves.Intn(3) == 0 {
			require.NoError(t, b.PlaceMeeple(o.Coord, z[moves.Intn(len(z))], pid))
		}
		scored, final, err := b.EndTurn()
		require.NoError(t, err)
		for _, e := range scored {
			g.Events = append(g.Events, replayEventLine(g.Turns, "turn", e))
		}
		for _, e := range final {
			g.Events = append(g.Events, replayEventLine(g.Turns, "final", e))
		}
		g.Turns++
	}

	for _, p := range b.Tiles {
		g.Board = append(g.Board, fmt.Sprintf("%d,%d %s r%d %s", p.Coord.X, p.Coord.Y, p.Tile.ID, p.Tile.Rotation, p.PlacedBy))
	}
	for _, m := range b.Meeples {
		g.Meeples = append(g.Meeples, fmt.Sprintf("%d,%d#%d %s %v", m.Coord.X, m.Coord.Y, m.ZoneIndex, m.PlayerID, m.Active))
	}
	for _, id := range b.Order {
		p := b.Players[id]
		g.Scores = append(g.Scores, fmt.Sprintf("%s %d %d", id, p.InGameScore, p.TotalScore))
	}
	g.Winners = append([]string{}, b.Winners...)
	data, err := json.Marshal(b)
	require.NoError(t, err)
	sum := sha256.Sum256(data)
	g.SaveHash = hex.EncodeToString(sum[:])
	return g
}

func TestReplayMain(t *testing.T) {
	setups := replaySetups()
	var games []replayGame
	for _, s := range setups {
		games = append(games, playReplay(t, s))
	}

	if *updateReplay {
		var sb strings.Builder
		sb.WriteString("[\n")
		for i, g := range games {
			line, err := json.Marshal(g)
			require.NoError(t, err)
			sb.Write(line)
			if i < len(games)-1 {
				sb.WriteString(",")
			}
			sb.WriteString("\n")
		}
		sb.WriteString("]\n")
		require.NoError(t, os.MkdirAll("testdata", 0o755))
		require.NoError(t, os.WriteFile(replayFile, []byte(sb.String()), 0o644))
		t.Logf("wrote %d games to %s", len(games), replayFile)
		return
	}

	data, err := os.ReadFile(replayFile)
	require.NoError(t, err)
	var want []replayGame
	require.NoError(t, json.Unmarshal(data, &want))
	require.Len(t, want, len(setups))

	for i, g := range games {
		w := want[i]
		require.Equal(t, w.Setup, g.Setup)
		// Compare field by field so a failure names what changed, then
		// everything at once.
		assert.Equal(t, w.Order, g.Order, "seed %d: turn order", w.Setup.Seed)
		assert.Equal(t, w.Board, g.Board, "seed %d: tiles", w.Setup.Seed)
		assert.Equal(t, w.Events, g.Events, "seed %d: scoring events, in reported order", w.Setup.Seed)
		assert.Equal(t, w.Scores, g.Scores, "seed %d: scores", w.Setup.Seed)
		assert.Equal(t, w, g, "seed %d", w.Setup.Seed)
	}

	// The same games again in the same process: nothing may depend on map
	// order or on anything left over from the first run.
	for i, s := range setups {
		assert.Equal(t, games[i], playReplay(t, s), "seed %d, second run", s.Seed)
	}
}

// The recorded games cover what they are meant to.
func TestReplayCoverage(t *testing.T) {
	data, err := os.ReadFile(replayFile)
	require.NoError(t, err)
	var games []replayGame
	require.NoError(t, json.Unmarshal(data, &games))

	players := map[int]bool{}
	lookahead := map[int]bool{}
	saved, discards, events, fields := 0, 0, 0, 0
	for _, g := range games {
		players[g.Setup.Players] = true
		lookahead[g.Setup.Lookahead] = true
		if g.Setup.SaveAt > 0 {
			saved++
		}
		discards += g.Discards
		events += len(g.Events)
		for _, e := range g.Events {
			if strings.Contains(e, " field ") {
				fields++
			}
		}
	}
	keys := func(m map[int]bool) []int {
		var out []int
		for k := range m {
			out = append(out, k)
		}
		sort.Ints(out)
		return out
	}
	assert.Equal(t, []int{2, 3, 4, 5}, keys(players))
	assert.Equal(t, []int{1, 2, 3}, keys(lookahead))
	assert.Equal(t, 7, saved)
	assert.Greater(t, events, 500)
	assert.Greater(t, fields, 100)
	assert.Greater(t, discards, 0, "a stuck tile is discarded at least once")
	t.Logf("%d games, %d scoring events (%d fields), %d discards", len(games), events, fields, discards)
}

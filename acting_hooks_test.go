package tileengine

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// hookLog appends a line to the log an acting-hook test expansion keeps in
// its saved state, so the log travels with the board.
func hookLog(gb *GameBoard, id, line string) {
	var lines []string
	if _, err := gb.LoadExpansionState(id, &lines); err != nil {
		panic(err)
	}
	if err := gb.SaveExpansionState(id, append(lines, line)); err != nil {
		panic(err)
	}
}

func hookLines(t *testing.T, gb *GameBoard, id string) []string {
	t.Helper()
	var lines []string
	_, err := gb.LoadExpansionState(id, &lines)
	require.NoError(t, err)
	return lines
}

// loggingRules logs every acting hook under id and changes nothing else.
func loggingRules(id string) ExpansionRules {
	return ExpansionRules{
		Draw: func(gb *GameBoard, key string) bool {
			hookLog(gb, id, "draw "+key)
			return true
		},
		AfterPlace: func(gb *GameBoard, c Coord, tile Tile) error {
			hookLog(gb, id, fmt.Sprintf("place %s %d,%d %s", tile.ID, c.X, c.Y, gb.Turn.Phase))
			return nil
		},
		TurnStart: func(gb *GameBoard, playerID string) []ScoringEvent {
			hookLog(gb, id, "turn "+playerID)
			return nil
		},
		FeatureScored: func(gb *GameBoard, g *FeatureGroup, final bool) []ScoringEvent {
			hookLog(gb, id, fmt.Sprintf("scored %s %v %d", g.ID, final, len(g.Meeples)))
			return nil
		},
	}
}

func init() {
	RegisterExpansion(&Expansion{ID: "test-log-a", Version: 1,
		Tiles: map[string]Tile{"log-a": testExtraTile("log-a")}, Rules: loggingRules("test-log-a")})
	RegisterExpansion(&Expansion{ID: "test-log-b", Version: 1,
		Tiles: map[string]Tile{"log-b": testExtraTile("log-b")}, Rules: loggingRules("test-log-b")})
	// Sets aside every tile-A it draws, keeping their keys in its state.
	RegisterExpansion(&Expansion{ID: "test-aside", Version: 1,
		Tiles: map[string]Tile{"aside": testExtraTile("aside")},
		Rules: ExpansionRules{Draw: func(gb *GameBoard, key string) bool {
			if key != "tile-A" {
				return true
			}
			hookLog(gb, "test-aside", key)
			return false
		}},
	})
	// Refuses the second tile placed after the start, once it is down.
	RegisterExpansion(&Expansion{ID: "test-afterplace-fails", Version: 1,
		Tiles: map[string]Tile{"afterplace-fails": testExtraTile("afterplace-fails")},
		Rules: ExpansionRules{
			Draw: func(gb *GameBoard, key string) bool {
				hookLog(gb, "test-afterplace-fails", "draw "+key)
				return true
			},
			AfterPlace: func(gb *GameBoard, _ Coord, _ Tile) error {
				if len(gb.Tiles) == 2 {
					gb.Turn.Phase = "test-step"
					return fmt.Errorf("refused after placing")
				}
				return nil
			},
		},
	})
	// Gives a point as each turn begins, and two per scored feature.
	RegisterExpansion(&Expansion{ID: "test-points", Version: 1,
		Tiles: map[string]Tile{"points": testExtraTile("points")},
		Rules: ExpansionRules{
			TurnStart: func(gb *GameBoard, playerID string) []ScoringEvent {
				gb.Players[playerID].InGameScore++
				return []ScoringEvent{&CompletedRoadScoringEvent{PlayerID: playerID, Points: 1}}
			},
			FeatureScored: func(gb *GameBoard, g *FeatureGroup, final bool) []ScoringEvent {
				owner := g.Meeples[0].PlayerID
				if final {
					gb.Players[owner].TotalScore += 2
				} else {
					gb.Players[owner].InGameScore += 2
				}
				return []ScoringEvent{&CompletedMonasteryScoringEvent{PlayerID: owner, Points: 2}}
			},
		},
	})
}

// playMeepleGame plays a game to the end, placing a meeple whenever one
// can go, and returns every scored and final list in order.
func playMeepleGame(t *testing.T, b *GameBoard, seed int64, each func()) (scored [][]ScoringEvent, final []ScoringEvent) {
	t.Helper()
	mv := rand.New(rand.NewSource(seed))
	for turns := 0; b.State == GameStatePlaying; turns++ {
		require.Less(t, turns, 500)
		pid := b.Turn.PlayerID
		held := heldTile(b)
		opts := b.GetValidPlacementsForPlayer()[held.ID]
		if len(opts) == 0 {
			_, f, err := b.DiscardUnplayableTile(pid, held.ID)
			require.NoError(t, err)
			final = append(final, f...)
			continue
		}
		o := opts[mv.Intn(len(opts))]
		require.NoError(t, b.PlaceTileByID(pid, o.Coord, held.ID, o.Rotations[mv.Intn(len(o.Rotations))]))
		if zones := b.GetValidMeeplePlacementsForPlayer(); len(zones) > 0 && mv.Intn(2) == 0 {
			require.NoError(t, b.PlaceMeeple(o.Coord, zones[mv.Intn(len(zones))], pid))
		}
		if each != nil {
			each()
		}
		s, f, err := b.EndTurn()
		require.NoError(t, err)
		scored = append(scored, s)
		final = append(final, f...)
	}
	return scored, final
}

// Each acting hook runs once at its point, in the order the config lists
// the expansions, and the logs agree with what happened in the game.
func TestActingHooksRunInOrder(t *testing.T) {
	b := gameWith(t, 4, "test-log-a", "test-log-b")
	require.NoError(t, b.StartGame())
	scored, final := playMeepleGame(t, b, 4, nil)

	a, bl := hookLines(t, b, "test-log-a"), hookLines(t, b, "test-log-b")
	assert.Equal(t, a, bl, "both expansions see every hook, the same number of times")

	var draws, places, turns, scoredDuring, scoredFinal int
	for _, line := range a {
		switch {
		case strings.HasPrefix(line, "draw "):
			draws++
		case strings.HasPrefix(line, "place "):
			places++
			assert.True(t, strings.HasSuffix(line, " meeple"), "AfterPlace runs in the meeple phase: %s", line)
		case strings.HasPrefix(line, "turn "):
			turns++
		case strings.HasPrefix(line, "scored ") && strings.Contains(line, " false "):
			scoredDuring++
		case strings.HasPrefix(line, "scored ") && strings.Contains(line, " true "):
			scoredFinal++
		}
	}
	assert.Equal(t, len(b.Tiles), places, "one AfterPlace per tile")
	assert.Equal(t, len(newDrawPile(b.TileCatalog)), draws, "every tile in the bag was drawn once")
	assert.Equal(t, len(scored)-1, turns, "one TurnStart per pass, none at the end")
	assert.Greater(t, scoredDuring, 0)
	assert.Greater(t, scoredFinal, 0)

	// Each scored-during line matches a feature that gave points this game.
	var completed int
	for _, s := range scored {
		completed += len(s)
	}
	assert.GreaterOrEqual(t, completed, scoredDuring)
	assert.NotEmpty(t, final)
}

// A tile a Draw rule sets aside never reaches a rack, whichever path drew
// it, and no tile is lost.
func TestDrawHookSetsTilesAside(t *testing.T) {
	for _, lookahead := range []int{1, 3} {
		cfg := DefaultGameConfig()
		cfg.TileLookahead = lookahead
		cfg.Expansions = []ExpansionRef{{ID: "test-aside", Version: 1}}
		b, err := NewGame("p1", cfg)
		require.NoError(t, err)
		require.NoError(t, b.AddPlayer("p1", "Alice"))
		require.NoError(t, b.AddPlayer("p2", "Bob"))
		b.SetRNG(rand.New(rand.NewSource(9)))
		total := len(b.DrawPile)
		require.NoError(t, b.StartGame())
		for b.State == GameStatePlaying {
			for _, p := range b.Players {
				for _, tile := range p.TileRack {
					require.NotEqual(t, "tile-A", tile.ID)
				}
			}
			inRacks := 0
			for _, p := range b.Players {
				inRacks += len(p.TileRack)
			}
			aside := len(hookLines(t, b, "test-aside"))
			require.LessOrEqual(t, len(b.DrawPile)+inRacks+len(b.Tiles)+aside, total)
			playFirstFit(t, b)
		}
		assert.Equal(t, b.TileCatalog["tile-A"].Count, len(hookLines(t, b, "test-aside")), "lookahead %d", lookahead)
	}
}

// The old DrawTile call goes through the same draw rule.
func TestDeprecatedDrawTileAsksTheDrawRule(t *testing.T) {
	b := gameWith(t, 1, "test-aside")
	b.DrawPile = []string{"tile-A", "tile-B"}
	require.NoError(t, b.DrawTile())
	assert.Empty(t, b.DrawPile)
	assert.Equal(t, []string{"tile-A"}, hookLines(t, b, "test-aside"))
	b.DrawPile = []string{"missing"}
	assert.ErrorContains(t, b.DrawTile(), "tile ID not found")
	assert.Empty(t, b.DrawPile)
}

// An AfterPlace error puts back the tile, the rack, the pile, the turn and
// the expansion state.
func TestAfterPlaceErrorUndoesThePlacement(t *testing.T) {
	b := gameWith(t, 2, "test-afterplace-fails")
	require.NoError(t, b.StartGame())
	playFirstFit(t, b)
	for len(b.Tiles) != 1 {
		playFirstFit(t, b)
	}
	before, err := json.Marshal(b)
	require.NoError(t, err)
	pid := b.Turn.PlayerID
	held := heldTile(b)
	opts := b.GetValidPlacementsForPlayer()[held.ID]
	require.NotEmpty(t, opts)
	err = b.PlaceTileByID(pid, opts[0].Coord, held.ID, opts[0].Rotations[0])
	assert.ErrorContains(t, err, "refused after placing")
	after, err := json.Marshal(b)
	require.NoError(t, err)
	assert.JSONEq(t, string(before), string(after))
	_, taken := b.TileAt(opts[0].Coord)
	assert.False(t, taken)
}

// TurnStart points come back last in the EndTurn that passed play, and
// FeatureScored points follow the feature they belong to, during play and
// at the end.
func TestActingHookPointsAreReported(t *testing.T) {
	b := gameWith(t, 6, "test-points")
	require.NoError(t, b.StartGame())
	scored, final := playMeepleGame(t, b, 6, nil)

	for i, s := range scored {
		if i == len(scored)-1 {
			for _, e := range s {
				assert.NotEqual(t, 1, e.GetPoints(), "no turn-start point once the game is over")
			}
			continue
		}
		require.NotEmpty(t, s)
		last := s[len(s)-1]
		assert.Equal(t, 1, last.GetPoints(), "the turn-start point comes last")
		for j, e := range s {
			if _, bonus := e.(*CompletedMonasteryScoringEvent); bonus && e.GetPoints() == 2 {
				assert.Greater(t, j, 0, "a feature's bonus follows its own scoring")
			}
		}
	}
	var finalBonus int
	for _, e := range final {
		if e.GetPoints() == 2 {
			if _, ok := e.(*CompletedMonasteryScoringEvent); ok {
				finalBonus++
			}
		}
	}
	assert.Greater(t, finalBonus, 0)

	// Every point listed was given.
	sum := 0
	for _, s := range scored {
		for _, e := range s {
			sum += e.GetPoints()
		}
	}
	for _, e := range final {
		sum += e.GetPoints()
	}
	total := 0
	for _, p := range b.Players {
		total += p.TotalScore
	}
	assert.Equal(t, total, sum)
}

// Hooks that change nothing leave the game exactly as it plays without
// them: same tiles, meeples and scores for the same seed and moves.
func TestLoggingHooksChangeNothing(t *testing.T) {
	plain := gameWith(t, 8)
	logged := gameWith(t, 8, "test-log-a")
	// Give both the same pile (without the logging expansion's own tile)
	// and a fresh random source, so the two games start the same.
	pile := slices.Clone(plain.DrawPile)
	slices.Reverse(pile)
	for _, b := range []*GameBoard{plain, logged} {
		b.DrawPile = slices.Clone(pile)
		b.SetRNG(rand.New(rand.NewSource(8)))
		require.NoError(t, b.StartGame())
	}
	require.Equal(t, plain.DrawPile, logged.DrawPile)
	require.Equal(t, plain.Order, logged.Order)

	ps, pf := playMeepleGame(t, plain, 8, nil)
	ls, lf := playMeepleGame(t, logged, 8, nil)
	assert.Equal(t, ps, ls)
	assert.Equal(t, pf, lf)
	assert.Equal(t, plain.Tiles, logged.Tiles)
	assert.Equal(t, plain.Meeples, logged.Meeples)
	for id, p := range plain.Players {
		assert.Equal(t, p.TotalScore, logged.Players[id].TotalScore)
	}
}

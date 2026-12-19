package tileengine

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test expansions that exercise each hook.
func init() {
	// Puts its tile down at the origin before turn one, and moves every
	// monastery tile to the top of the pile.
	RegisterExpansion(&Expansion{ID: "test-deal", Version: 1,
		Tiles: map[string]Tile{"deal-start": oneCopy(testExtraTile("deal-start"))},
		Rules: ExpansionRules{Deal: func(gb *GameBoard) error {
			if err := gb.PlaceStartTile(Coord{0, 0}, "deal-start", 0); err != nil {
				return err
			}
			var top, rest []string
			for _, id := range gb.DrawPile {
				if id == "tile-A" || id == "tile-B" {
					top = append(top, id)
				} else {
					rest = append(rest, id)
				}
			}
			gb.DrawPile = append(top, rest...)
			return nil
		}},
	})
	RegisterExpansion(&Expansion{ID: "test-deal-fails", Version: 1,
		Tiles: map[string]Tile{"deal-fails": testExtraTile("deal-fails")},
		Rules: ExpansionRules{Deal: func(gb *GameBoard) error { return fmt.Errorf("deal refused") }},
	})
	// Refuses every tile placement and every meeple.
	RegisterExpansion(&Expansion{ID: "test-refuse", Version: 1,
		Tiles: map[string]Tile{"refuse": testExtraTile("refuse")},
		Rules: ExpansionRules{
			CanPlace:       func(*GameBoard, Coord, Tile) error { return fmt.Errorf("refused by test-refuse") },
			CanPlaceMeeple: func(*GameBoard, string, Coord, int) error { return fmt.Errorf("no meeples in test-refuse") },
		},
	})
	// Allows tiles only in columns -2 to 2, and meeples only on zone 0.
	RegisterExpansion(&Expansion{ID: "test-narrow", Version: 1,
		Tiles: map[string]Tile{"narrow": testExtraTile("narrow")},
		Rules: ExpansionRules{
			CanPlace: func(_ *GameBoard, c Coord, _ Tile) error {
				if c.X < -2 || c.X > 2 {
					return fmt.Errorf("outside the narrow board")
				}
				return nil
			},
			CanPlaceMeeple: func(_ *GameBoard, _ string, _ Coord, zone int) error {
				if zone != 0 {
					return fmt.Errorf("zone 0 only")
				}
				return nil
			},
		},
	})
}

func oneCopy(t Tile) Tile {
	t.Count = 1
	return t
}

func gameWith(t *testing.T, seed int64, ids ...string) *GameBoard {
	t.Helper()
	cfg := DefaultGameConfig()
	for _, id := range ids {
		e, err := GetExpansion(id)
		require.NoError(t, err)
		cfg.Expansions = append(cfg.Expansions, e.Ref())
	}
	b, err := NewGame("p1", cfg)
	require.NoError(t, err)
	require.NoError(t, b.AddPlayer("p1", "Alice"))
	require.NoError(t, b.AddPlayer("p2", "Bob"))
	b.SetRNG(rand.New(rand.NewSource(seed)))
	return b
}

func TestDealHookRunsInStartGame(t *testing.T) {
	b := gameWith(t, 3, "test-deal")
	assert.Empty(t, b.Tiles, "nothing is placed until the game starts")
	pileBefore := len(b.DrawPile)
	require.NoError(t, b.StartGame())

	require.Len(t, b.Tiles, 1)
	start := b.Tiles[0]
	assert.Equal(t, Coord{0, 0}, start.Coord)
	assert.Equal(t, "deal-start", start.Tile.ID)
	assert.Empty(t, start.PlacedBy, "a start tile belongs to no one")
	assert.Nil(t, b.LastPlacedTile)
	assert.NotContains(t, b.DrawPile, "deal-start")
	// Racks are dealt after Deal, so they hold the tiles it put on top.
	for _, id := range b.Order {
		rack := b.Players[id].TileRack
		require.Len(t, rack, 1)
		assert.Contains(t, []string{"tile-A", "tile-B"}, rack[0].ID)
	}
	assert.Equal(t, pileBefore-1-2, len(b.DrawPile))
	assert.Equal(t, PhasePlace, b.Turn.Phase)

	// The first tile must now join the start tile.
	for _, spots := range b.GetValidPlacementsForPlayer() {
		for _, s := range spots {
			assert.NotEqual(t, Coord{0, 0}, s.Coord)
		}
	}

	// Same seed, same deal.
	again := gameWith(t, 3, "test-deal")
	require.NoError(t, again.StartGame())
	assert.Equal(t, b.DrawPile, again.DrawPile)
	assert.Equal(t, b.Order, again.Order)
}

func TestDealHookErrorStopsTheStart(t *testing.T) {
	b := gameWith(t, 1, "test-deal-fails")
	assert.ErrorContains(t, b.StartGame(), "deal refused")
	assert.Equal(t, GameStateWaiting, b.State)
	for _, p := range b.Players {
		assert.Empty(t, p.TileRack)
	}
}

func TestPlaceStartTile(t *testing.T) {
	b := NewGameBoard("x")
	require.NoError(t, b.AddPlayer("x", "X"))
	require.NoError(t, b.AddPlayer("y", "Y"))
	pile := len(b.DrawPile)
	assert.ErrorContains(t, b.PlaceStartTile(Coord{0, 0}, "tile-D", 45), "rotation")
	assert.ErrorContains(t, b.PlaceStartTile(Coord{0, 0}, "nope", 0), "not in the draw pile")
	require.NoError(t, b.PlaceStartTile(Coord{0, 0}, "tile-D", 90))
	assert.Equal(t, 90, b.Tiles[0].Tile.Rotation)
	assert.Equal(t, pile-1, len(b.DrawPile))
	assert.ErrorContains(t, b.PlaceStartTile(Coord{5, 5}, "tile-D", 0), "adjacent")
	assert.ErrorContains(t, b.PlaceStartTile(Coord{0, 0}, "tile-D", 0), "already placed")

	require.NoError(t, b.StartGame())
	assert.ErrorContains(t, b.PlaceStartTile(Coord{1, 0}, "tile-D", 0), "before the game begins")
}

func TestCanPlaceHookIsAskedEverywhere(t *testing.T) {
	b := gameWith(t, 2, "test-refuse")
	require.NoError(t, b.StartGame())
	pid := b.Turn.PlayerID
	held := heldTile(b)

	assert.Empty(t, b.GetValidPlacementsForPlayer())
	assert.Empty(t, b.GetValidPlacementsForTile(held))
	assert.ErrorContains(t, b.CanPlaceTileAt(Coord{0, 0}, held), "refused by test-refuse")
	assert.ErrorContains(t, b.CanPlaceTileAtIgnorePhase(Coord{0, 0}, held), "refused by test-refuse")
	assert.ErrorContains(t, b.PlaceTileByID(pid, Coord{0, 0}, held.ID, 0), "refused by test-refuse")
	assert.ErrorContains(t, b.PlaceTile(Coord{0, 0}, held), "refused by test-refuse")
	assert.Empty(t, b.Tiles)

	b.DrawPile = nil
	assert.False(t, b.CanAnyPlayerMove())
}

func TestMeepleHookIsAskedEverywhere(t *testing.T) {
	b := gameWith(t, 2, "test-narrow")
	require.NoError(t, b.StartGame())
	pid := b.Turn.PlayerID
	rackOf(b, "tile-D") // road, city and two fields
	require.NoError(t, b.PlaceTileByID(pid, Coord{0, 0}, "tile-D", 0))
	assert.Equal(t, []int{0}, b.GetValidMeeplePlacementsForPlayer())
	assert.ErrorContains(t, b.CanPlaceMeepleAt(pid, Coord{0, 0}, 1), "zone 0 only")
	assert.ErrorContains(t, b.PlaceMeeple(Coord{0, 0}, 1, pid), "zone 0 only")
	require.NoError(t, b.PlaceMeeple(Coord{0, 0}, 0, pid))
}

// Over whole games, every spot the legal-move list offers is accepted, and
// no tile ever lands where the expansion's rule forbids.
func TestHooksAgreeWithLegalMoves(t *testing.T) {
	for seed := int64(1); seed <= 5; seed++ {
		b := gameWith(t, seed, "test-narrow")
		require.NoError(t, b.StartGame())
		mv := rand.New(rand.NewSource(seed))
		for turns := 0; b.State == GameStatePlaying; turns++ {
			require.Less(t, turns, 500)
			pid := b.Turn.PlayerID
			held := heldTile(b)
			opts := b.GetValidPlacementsForPlayer()[held.ID]
			for _, o := range opts {
				for _, r := range o.Rotations {
					assert.NoError(t, b.CanPlaceTileAt(o.Coord, held.Rotated(r)))
				}
			}
			if len(opts) == 0 {
				_, _, err := b.DiscardUnplayableTile(pid, held.ID)
				require.NoError(t, err)
				continue
			}
			o := opts[mv.Intn(len(opts))]
			require.NoError(t, b.PlaceTileByID(pid, o.Coord, held.ID, o.Rotations[mv.Intn(len(o.Rotations))]))
			for _, z := range b.GetValidMeeplePlacementsForPlayer() {
				assert.Equal(t, 0, z)
			}
			_, _, err := b.EndTurn()
			require.NoError(t, err)
		}
		for _, p := range b.Tiles {
			assert.True(t, p.Coord.X >= -2 && p.Coord.X <= 2, "seed %d: %v", seed, p.Coord)
		}
	}
}

// Asking for legal moves changes nothing on the board, with expansion
// rules in play.
func TestHooksLeaveTheBoardAlone(t *testing.T) {
	b := gameWith(t, 5, "test-deal", "test-narrow")
	require.NoError(t, b.StartGame())
	for i := 0; i < 8; i++ {
		playFirstFit(t, b)
	}
	before, err := json.Marshal(b)
	require.NoError(t, err)
	first := b.GetValidPlacementsForPlayer()
	b.CanAnyPlayerMove()
	assert.Equal(t, first, b.GetValidPlacementsForPlayer())
	after, err := json.Marshal(b)
	require.NoError(t, err)
	assert.JSONEq(t, string(before), string(after))
}

// A saved game whose expansion is no longer registered at its version
// refuses moves instead of playing by the wrong rules.
func TestMissingExpansionRefusesMoves(t *testing.T) {
	b := gameWith(t, 1, "test-narrow")
	require.NoError(t, b.StartGame())
	b.Config.Expansions[0].Version = 7
	assert.Empty(t, b.GetValidPlacementsForPlayer())
	assert.ErrorContains(t, b.CanPlaceTileAtIgnorePhase(Coord{0, 0}, heldTile(b)), "version")
}

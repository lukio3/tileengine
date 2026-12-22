package tileengine

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// startedGame starts a game on the starter tiles with this many players and
// this lookahead.
func startedGame(t *testing.T, seed int64, players, lookahead int) *GameBoard {
	t.Helper()
	cfg := DefaultGameConfig()
	cfg.TileLookahead = lookahead
	b, err := NewGame("p0", cfg)
	require.NoError(t, err)
	for i := 0; i < players; i++ {
		require.NoError(t, b.AddPlayer(fmt.Sprintf("p%d", i), fmt.Sprintf("Player %d", i)))
	}
	b.SetRNG(rand.New(rand.NewSource(seed)))
	require.NoError(t, b.StartGame())
	return b
}

// With the bag empty, one player discards both their tiles, which fit
// nowhere, while the others still hold two each. Play must skip that player
// from then on: with no tile they could neither place nor discard, and the
// game could never go on.
func TestPlayersWithNoTilesAreSkipped(t *testing.T) {
	b := startedGame(t, 1, 3, 2)
	putTile(b, Coord{0, 0}, b.TileCatalog["tile-B"], "") // field on every side
	b.DrawPile = nil
	first, second, third := b.Order[0], b.Order[1], b.Order[2]
	city, field := b.TileCatalog["tile-C"], b.TileCatalog["tile-B"]
	b.Players[first].TileRack = []Tile{city, city} // city on every side: fits nowhere
	b.Players[second].TileRack = []Tile{field, field}
	b.Players[third].TileRack = []Tile{field, field}

	_, _, err := b.DiscardUnplayableTile(first, city.ID)
	require.NoError(t, err)
	assert.Equal(t, first, b.Turn.PlayerID, "still has a tile")
	_, _, err = b.DiscardUnplayableTile(first, city.ID)
	require.NoError(t, err)

	var played []string
	for b.State == GameStatePlaying {
		require.Less(t, len(played), 5)
		pid := b.Turn.PlayerID
		played = append(played, pid)
		require.Equal(t, PhasePlace, b.Turn.Phase)
		require.Equal(t, b.Order[b.Index], pid, "Index and PlayerID agree")
		opts := b.GetValidPlacementsForPlayer()[field.ID]
		require.NotEmpty(t, opts)
		require.NoError(t, b.PlaceTileByID(pid, opts[0].Coord, field.ID, opts[0].Rotations[0]))
		_, _, err := b.EndTurn()
		require.NoError(t, err)
	}
	assert.Equal(t, []string{second, third, second, third}, played)
}

// A discard that passes the turn skips players with no tiles too, all the
// way back round to a player who still has one.
func TestDiscardSkipsPlayersWithNoTiles(t *testing.T) {
	b := startedGame(t, 1, 3, 2)
	putTile(b, Coord{0, 0}, b.TileCatalog["tile-B"], "")
	b.DrawPile = nil
	b.Players[b.Order[0]].TileRack = []Tile{b.TileCatalog["tile-C"]}
	b.Players[b.Order[1]].TileRack = nil
	b.Players[b.Order[2]].TileRack = []Tile{b.TileCatalog["tile-B"]}
	_, final, err := b.DiscardUnplayableTile(b.Order[0], "tile-C")
	require.NoError(t, err)
	assert.Nil(t, final)
	assert.Equal(t, b.Order[2], b.Turn.PlayerID)
	assert.Equal(t, PhasePlace, b.Turn.Phase)

	// One player left with tiles plays them one after the other.
	b.Players[b.Order[2]].TileRack = []Tile{b.TileCatalog["tile-B"], b.TileCatalog["tile-B"]}
	b.AdvanceTurn() // place -> meeple, as if a tile had gone down
	_, _, err = b.EndTurn()
	require.NoError(t, err)
	assert.Equal(t, b.Order[2], b.Turn.PlayerID)
}

// Tiles an expansion puts back in an empty pile are drawn by a player who has
// run out, as their turn comes round, instead of skipping them.
func TestPlayersDrawWhenThePileFillsAgain(t *testing.T) {
	b := startedGame(t, 1, 3, 2)
	b.Players[b.Order[1]].TileRack = nil
	b.DrawPile = []string{"tile-B"}
	b.Turn.Phase = PhaseMeeple
	_, _, err := b.EndTurn()
	require.NoError(t, err)
	assert.Equal(t, b.Order[1], b.Turn.PlayerID)
	assert.Len(t, b.Players[b.Order[1]].TileRack, 1)
	assert.Empty(t, b.DrawPile)
}

// A player who is skipped has no turn, so TurnStart isn't run for them.
func TestSkippedPlayersGetNoTurnStart(t *testing.T) {
	b := startedGame(t, 1, 3, 2)
	e := &Expansion{ID: "test-turn-start-skip", Version: 1,
		Tiles: map[string]Tile{"turn-start-skip": testExtraTile("turn-start-skip")}}
	var started []string
	e.Rules.TurnStart = func(_ *GameBoard, playerID string) []ScoringEvent {
		started = append(started, playerID)
		return nil
	}
	RegisterExpansion(e)
	defer delete(expansionRegistry, e.ID)
	b.Config.Expansions = []ExpansionRef{e.Ref()}

	b.DrawPile = nil
	b.Players[b.Order[1]].TileRack = nil
	b.Turn.Phase = PhaseMeeple
	_, _, err := b.EndTurn()
	require.NoError(t, err)
	assert.Equal(t, []string{b.Order[2]}, started)
}

// Random games that run out of tiles early, with two and three tiles in
// hand, always finish, and players with tiles always get their turns.
func TestLookaheadGamesAlwaysEnd(t *testing.T) {
	skipped := 0
	for seed := int64(0); seed < 200; seed++ {
		players, lookahead := 2+int(seed%4), 2+int(seed%2)
		b := startedGame(t, seed, players, lookahead)
		// Short racks and a short bag, half of them tiles that are hard to
		// place (city on every side), so some players run out before others.
		mv := rand.New(rand.NewSource(seed))
		deal := func(n int) (ids []string) {
			for i := 0; i < n; i++ {
				ids = append(ids, []string{"tile-C", b.DrawPile[i]}[mv.Intn(2)])
			}
			return ids
		}
		for _, id := range b.Order {
			b.Players[id].TileRack = nil
			for _, tileID := range deal(lookahead) {
				b.Players[id].TileRack = append(b.Players[id].TileRack, b.TileCatalog[tileID])
			}
		}
		b.DrawPile = deal(4)
		for steps := 0; b.State == GameStatePlaying; steps++ {
			require.Less(t, steps, 200, "seed %d: the game must end", seed)
			pid, at := b.Turn.PlayerID, b.Index
			rack := b.Players[pid].TileRack
			require.NotEmpty(t, rack, "seed %d: whoever's turn it is has a tile", seed)
			valid := b.GetValidPlacementsForPlayer()
			var held string
			for _, tile := range rack {
				if len(valid[tile.ID]) > 0 {
					held = tile.ID
				}
			}
			var err error
			if held == "" {
				_, _, err = b.DiscardUnplayableTile(pid, rack[0].ID)
			} else {
				o := valid[held][mv.Intn(len(valid[held]))]
				require.NoError(t, b.PlaceTileByID(pid, o.Coord, held, o.Rotations[0]))
				_, _, err = b.EndTurn()
			}
			require.NoError(t, err)
			if b.State == GameStatePlaying && b.Turn.PlayerID != pid && b.Index != (at+1)%players {
				skipped++
			}
		}
		for id, p := range b.Players {
			require.Empty(t, p.TileRack, "seed %d: %s", seed, id)
		}
	}
	t.Logf("%d turns skipped a player", skipped)
	assert.Positive(t, skipped, "some games reach the case this is about")
}

package tileengine

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func startedBoard(t *testing.T, seed int64) *GameBoard {
	t.Helper()
	b := NewGameBoard("p1")
	require.NoError(t, b.AddPlayer("p1", "Alice"))
	require.NoError(t, b.AddPlayer("p2", "Bob"))
	b.SetRNG(rand.New(rand.NewSource(seed)))
	require.NoError(t, b.StartGame())
	return b
}

func heldTile(b *GameBoard) Tile { return b.Players[b.Turn.PlayerID].TileRack[0] }

func otherPlayer(b *GameBoard) string {
	for _, id := range b.Order {
		if id != b.Turn.PlayerID {
			return id
		}
	}
	return ""
}

func TestPlaceTileRejectsChangedShape(t *testing.T) {
	b := startedBoard(t, 1)
	held := heldTile(b)
	forged := Tile{ID: held.ID, Zones: []FeatureZone{{Type: FeatureMonastery, Center: true, X: 50, Y: 50}}}
	err := b.PlaceTile(Coord{0, 0}, forged)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not match the tile in your rack")

	// A real catalog tile, rotated, is still accepted by the old call.
	real, _ := GetTileByID(b.TileCatalog, held.ID)
	assert.NoError(t, b.PlaceTile(Coord{0, 0}, real.Rotated(90)))
}

// rackOf gives the current player exactly these catalog tiles.
func rackOf(b *GameBoard, ids ...string) {
	var rack []Tile
	for _, id := range ids {
		rack = append(rack, b.TileCatalog[id])
	}
	b.Players[b.Turn.PlayerID].TileRack = rack
}

func TestPlaceTileRejectsEdgesThatDisagreeWithRotation(t *testing.T) {
	b := startedBoard(t, 1)
	rackOf(b, "tile-D") // city on one side only, so every rotation differs
	turned := b.TileCatalog["tile-D"].Rotated(90)
	turned.Rotation = 0 // claims to be unrotated but its edges are turned
	assert.ErrorContains(t, b.PlaceTile(Coord{0, 0}, turned), "does not match")
	turned.Rotation = 90
	assert.NoError(t, b.PlaceTile(Coord{0, 0}, turned))
}

func TestPlaceTileRejectsQuarterlessRotation(t *testing.T) {
	b := startedBoard(t, 1)
	rackOf(b, "tile-D")
	crooked := b.TileCatalog["tile-D"]
	crooked.Rotation = 45 // edges unrotated, as RotateSegment leaves them for 45
	assert.ErrorContains(t, b.PlaceTile(Coord{0, 0}, crooked), "rotation must be 0, 90, 180 or 270")
	assert.Empty(t, b.Tiles)
}

func TestPlaceTileRejectsMovedPositions(t *testing.T) {
	b := startedBoard(t, 1)
	rackOf(b, "tile-D")
	moved := b.TileCatalog["tile-D"].Rotated(90)
	moved.Zones = append([]FeatureZone(nil), moved.Zones...)
	moved.Zones[0].X += 10 // meeple spot moved
	assert.ErrorContains(t, b.PlaceTile(Coord{0, 0}, moved), "does not match")

	rackOf(b, "tile-C") // has a shield
	shield := b.TileCatalog["tile-C"].Rotated(0)
	shield.Zones = append([]FeatureZone(nil), shield.Zones...)
	bonus := *shield.Zones[0].Bonus
	bonus.X += 5
	shield.Zones[0].Bonus = &bonus
	assert.ErrorContains(t, b.PlaceTile(Coord{0, 0}, shield), "does not match")
}

func TestPlaceTileStoresItsOwnCopy(t *testing.T) {
	b := startedBoard(t, 1)
	rackOf(b, "tile-D")
	given := b.TileCatalog["tile-D"].Rotated(90)
	given.Rotation = -270 // same as 90
	given.Count = 99
	require.NoError(t, b.PlaceTile(Coord{0, 0}, given))
	placed, _ := b.TileAt(Coord{0, 0})
	assert.Equal(t, 90, placed.Tile.Rotation)
	assert.Equal(t, b.TileCatalog["tile-D"].Count, placed.Tile.Count)
	assert.Equal(t, b.TileCatalog["tile-D"].Rotated(90).Zones, placed.Tile.Zones)
}

// Catalog keys may differ from tile IDs, so two keys can share an ID with
// different shapes. The shape must come from the rack, not an ID lookup.
func TestSharedIDsUseTheRackTile(t *testing.T) {
	starter := StarterCatalog()
	monastery, city := starter["tile-B"], starter["tile-E"]
	monastery.ID, city.ID = "dup", "dup"
	monastery.Count, city.Count = 6, 6
	RegisterTileCatalog(&TileCatalogInfo{ID: "shared-ids-test", Tiles: map[string]Tile{"dup-monastery": monastery, "dup-city": city}})
	cfg := DefaultGameConfig()
	cfg.TileCatalogID = "shared-ids-test"
	cfg.TileLookahead = 2

	for _, key := range []string{"dup-monastery", "dup-city"} {
		b, err := NewGame("p1", cfg)
		require.NoError(t, err)
		require.NoError(t, b.AddPlayer("p1", "Alice"))
		require.NoError(t, b.AddPlayer("p2", "Bob"))
		require.NoError(t, b.StartGame())
		me := b.Turn.PlayerID
		b.Players[me].TileRack = []Tile{b.TileCatalog[key]}
		require.NoError(t, b.PlaceTileByID(me, Coord{0, 0}, "dup", 0))
		placed, _ := b.TileAt(Coord{0, 0})
		assert.Equal(t, b.TileCatalog[key].Zones, placed.Tile.Zones, key)
	}

	// With both shapes in one rack, PlaceTile accepts either and removes
	// exactly the one played.
	b, err := NewGame("p1", cfg)
	require.NoError(t, err)
	require.NoError(t, b.AddPlayer("p1", "Alice"))
	require.NoError(t, b.AddPlayer("p2", "Bob"))
	require.NoError(t, b.StartGame())
	me := b.Turn.PlayerID
	b.DrawPile = nil // so the rack isn't refilled
	b.Players[me].TileRack = []Tile{b.TileCatalog["dup-monastery"], b.TileCatalog["dup-city"]}
	require.NoError(t, b.PlaceTile(Coord{0, 0}, b.TileCatalog["dup-city"]))
	require.Len(t, b.Players[me].TileRack, 1)
	assert.Equal(t, b.TileCatalog["dup-monastery"].Zones, b.Players[me].TileRack[0].Zones)
}

func TestRotatedNeverNegative(t *testing.T) {
	tile := StarterCatalog()["tile-D"]
	tile.Rotation = -180 // e.g. from JSON
	assert.Equal(t, 270, tile.Rotated(90).Rotation)
	tile.Rotation = -450
	assert.Equal(t, 180, tile.Rotated(270).Rotation)
}

func TestPlaceTileByID(t *testing.T) {
	b := startedBoard(t, 2)
	me, them := b.Turn.PlayerID, otherPlayer(b)
	held := heldTile(b).ID

	assert.ErrorContains(t, b.PlaceTileByID(them, Coord{0, 0}, b.Players[them].TileRack[0].ID, 0), "not your turn")
	assert.ErrorContains(t, b.PlaceTileByID(me, Coord{0, 0}, held, 45), "rotation must be")
	assert.ErrorContains(t, b.PlaceTileByID(me, Coord{0, 0}, "tile-nope", 0), "not in your rack")

	require.NoError(t, b.PlaceTileByID(me, Coord{0, 0}, held, 270))
	placed, ok := b.TileAt(Coord{0, 0})
	require.True(t, ok)
	want, _ := GetTileByID(b.TileCatalog, held)
	assert.Equal(t, want.Rotated(270).Zones, placed.Tile.Zones)
	assert.Equal(t, 270, placed.Tile.Rotation)
	assert.Equal(t, me, placed.PlacedBy)
}

func TestRotatedAddsUp(t *testing.T) {
	tile, _ := GetTileByID(StarterCatalog(), "tile-D")
	twice := tile.Rotated(90).Rotated(90)
	assert.Equal(t, 180, twice.Rotation)
	assert.Equal(t, tile.Rotated(180).Zones, twice.Zones)
	assert.Equal(t, 0, tile.Rotated(270).Rotated(90).Rotation)
}

// eventLine describes a scoring event exactly, keeping its position in the
// list, so two runs can be compared event for event.
func eventLine(e ScoringEvent) string {
	return fmt.Sprintf("%s %s %d %v %v#%d", e.GetFeatureType(), e.GetPlayerID(), e.GetPoints(), e.GetFeatureZones(), e.GetMeepleCoord(), e.GetMeepleZoneIndex())
}

// playSeeded plays a whole game of random legal moves using only the
// recommended API and returns the final scores in turn order, and every
// scoring event in the order the engine reported it.
func playSeeded(t *testing.T, seed int64) (order []string, scores []int, tiles []PlacedTile, events []string) {
	t.Helper()
	b := NewGameBoard("p0")
	for i, n := range []string{"Ada", "Grace", "Alan"} {
		require.NoError(t, b.AddPlayer(string(rune('a'+i)), n))
	}
	b.SetRNG(rand.New(rand.NewSource(seed)))
	require.NoError(t, b.StartGame())
	moves := rand.New(rand.NewSource(seed + 1))
	for b.State == GameStatePlaying {
		pid := b.Turn.PlayerID
		held := b.Players[pid].TileRack[0].ID
		opts := b.GetValidPlacementsForPlayer()[held]
		if len(opts) == 0 {
			_, final, err := b.DiscardUnplayableTile(pid, held)
			require.NoError(t, err)
			for _, e := range final {
				events = append(events, "final "+eventLine(e))
			}
			continue
		}
		o := opts[moves.Intn(len(opts))]
		require.NoError(t, b.PlaceTileByID(pid, o.Coord, held, o.Rotations[moves.Intn(len(o.Rotations))]))
		if z := b.GetValidMeeplePlacementsForPlayer(); len(z) > 0 && moves.Intn(2) == 0 {
			require.NoError(t, b.PlaceMeeple(o.Coord, z[moves.Intn(len(z))], pid))
		}
		scored, final, err := b.EndTurn()
		require.NoError(t, err)
		for _, e := range scored {
			events = append(events, eventLine(e))
		}
		for _, e := range final {
			events = append(events, "final "+eventLine(e))
		}
	}
	for _, id := range b.Order {
		scores = append(scores, b.Players[id].TotalScore)
	}
	return b.Order, scores, b.Tiles, events
}

func TestSameSeedSameGame(t *testing.T) {
	o1, s1, t1, e1 := playSeeded(t, 7)
	o2, s2, t2, e2 := playSeeded(t, 7)
	assert.Equal(t, o1, o2)
	assert.Equal(t, s1, s2)
	assert.Equal(t, t1, t2)
	// Every scoring event, in the order reported: several features scored in
	// one turn, and tied owners, must come out in the same order every time.
	require.NotEmpty(t, e1)
	assert.Equal(t, e1, e2)
	for seed := int64(1); seed <= 10; seed++ {
		_, _, _, a := playSeeded(t, seed)
		_, _, _, b := playSeeded(t, seed)
		assert.Equal(t, a, b, "seed %d", seed)
	}

	// And the pile itself is fixed by the seed.
	a, b := NewGameBoard("x"), NewGameBoard("x")
	a.SetRNG(rand.New(rand.NewSource(3)))
	b.SetRNG(rand.New(rand.NewSource(3)))
	assert.Equal(t, a.DrawPile, b.DrawPile)
	b.SetRNG(rand.New(rand.NewSource(4)))
	assert.NotEqual(t, a.DrawPile, b.DrawPile)
}

func TestSetRNGLeavesHandBuiltPileAlone(t *testing.T) {
	b := NewGameBoard("x")
	b.DrawPile = []string{"tile-A", "tile-B"}
	b.SetRNG(rand.New(rand.NewSource(1)))
	assert.Equal(t, []string{"tile-A", "tile-B"}, b.DrawPile)

	// A whole catalog stacked in a chosen order (a tutorial deck, say) is
	// the same length as a dealt pile, and must still be left alone.
	b = NewGameBoard("x")
	stacked := newDrawPile(b.TileCatalog) // sorted by ID: a deliberate order
	b.DrawPile = append([]string(nil), stacked...)
	b.SetRNG(rand.New(rand.NewSource(1)))
	assert.Equal(t, stacked, b.DrawPile)

	// The same holds for a board built by hand, which has no dealt pile.
	hand := &GameBoard{State: GameStateWaiting, TileCatalog: StarterCatalog(), DrawPile: append([]string(nil), stacked...), Players: map[string]*Player{}}
	hand.SetRNG(rand.New(rand.NewSource(1)))
	assert.Equal(t, stacked, hand.DrawPile)
}

// lastTileUnplayable sets up a board where the current player's only tile
// (a city on all four sides) fits nowhere and the draw pile is empty.
func lastTileUnplayable(t *testing.T, otherHasTile bool) *GameBoard {
	t.Helper()
	b := startedBoard(t, 5)
	cat := b.TileCatalog
	first := b.Turn.PlayerID
	b.Players[first].TileRack = []Tile{cat["tile-B"]} // monastery, field on every side
	require.NoError(t, b.PlaceTileByID(first, Coord{0, 0}, "tile-B", 0))
	_, _, err := b.EndTurn()
	require.NoError(t, err)

	b.DrawPile = nil
	b.Players[b.Turn.PlayerID].TileRack = []Tile{cat["tile-C"]} // city on every side
	b.Players[first].TileRack = nil
	if otherHasTile {
		b.Players[first].TileRack = []Tile{cat["tile-B"]}
	}
	require.Empty(t, b.GetValidPlacementsForPlayer())
	return b
}

func TestLastDiscardEndsGame(t *testing.T) {
	b := lastTileUnplayable(t, false)
	_, _, err := b.DiscardUnplayableTile(b.Turn.PlayerID, "tile-C")
	require.NoError(t, err)
	assert.Equal(t, GameStateFinished, b.State)
	assert.NotEmpty(t, b.Winners)
}

func TestLastDiscardPassesTurn(t *testing.T) {
	b := lastTileUnplayable(t, true)
	me := b.Turn.PlayerID
	_, final, err := b.DiscardUnplayableTile(me, "tile-C")
	require.NoError(t, err)
	assert.Nil(t, final)
	assert.Equal(t, GameStatePlaying, b.State)
	assert.NotEqual(t, me, b.Turn.PlayerID)
	assert.Equal(t, PhasePlace, b.Turn.Phase)
	assert.NotEmpty(t, b.GetValidPlacementsForPlayer())
}

// DiscardTile keeps its old behaviour: the player stays in the place phase,
// even with an empty rack.
func TestDiscardTileUnchanged(t *testing.T) {
	b := lastTileUnplayable(t, true)
	me := b.Turn.PlayerID
	require.NoError(t, b.DiscardTile(me, "tile-C"))
	assert.Equal(t, GameStatePlaying, b.State)
	assert.Equal(t, me, b.Turn.PlayerID)
	assert.Equal(t, PhasePlace, b.Turn.Phase)
	assert.Empty(t, b.Players[me].TileRack)

	// With tiles left in the bag it swaps, as it always did.
	b = lastTileUnplayable(t, true)
	me = b.Turn.PlayerID
	b.DrawPile = []string{"tile-B"}
	require.NoError(t, b.DiscardTile(me, "tile-C"))
	assert.Equal(t, me, b.Turn.PlayerID)
	require.Len(t, b.Players[me].TileRack, 1)
	assert.Equal(t, "tile-B", b.Players[me].TileRack[0].ID)
}

func TestWinnersFollowTurnOrder(t *testing.T) {
	b := startedBoard(t, 9)
	for _, p := range b.Players {
		p.TotalScore = 10
	}
	b.State = GameStateFinished
	for i := 0; i < 20; i++ {
		assert.Equal(t, b.Order, b.GetWinners())
	}
}

func TestNewGameReturnsError(t *testing.T) {
	_, err := NewGame("x", GameConfig{TileCatalogID: "no-such-catalog", MaxPlayers: 5, MeeplesPerPlayer: 7, TileLookahead: 1})
	assert.Error(t, err)
	_, err = NewGame("x", GameConfig{})
	assert.Error(t, err)
	b, err := NewGame("x", DefaultGameConfig())
	require.NoError(t, err)
	assert.Len(t, b.DrawPile, 72)
}

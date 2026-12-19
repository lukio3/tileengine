package tileengine

import (
	"math/rand"
	"testing"
)

// benchGame plays a full seeded game of random legal moves.
func benchGame(seed int64, players int) *GameBoard {
	b := NewGameBoard("p0")
	for i := 0; i < players; i++ {
		_ = b.AddPlayer(string(rune('a'+i)), "player")
	}
	b.SetRNG(rand.New(rand.NewSource(seed)))
	_ = b.StartGame()
	mv := rand.New(rand.NewSource(seed + 1))
	for b.State == GameStatePlaying {
		pid := b.Turn.PlayerID
		held := b.Players[pid].TileRack[0].ID
		opts := b.GetValidPlacementsForPlayer()[held]
		if len(opts) == 0 {
			_, _, _ = b.DiscardUnplayableTile(pid, held)
			continue
		}
		o := opts[mv.Intn(len(opts))]
		_ = b.PlaceTileByID(pid, o.Coord, held, o.Rotations[mv.Intn(len(o.Rotations))])
		if z := b.GetValidMeeplePlacementsForPlayer(); len(z) > 0 && mv.Intn(3) == 0 {
			_ = b.PlaceMeeple(o.Coord, z[mv.Intn(len(z))], pid)
		}
		_, _, _ = b.EndTurn()
	}
	return b
}

// BenchmarkFullGame plays a whole 72-tile, 3-player game per iteration.
func BenchmarkFullGame(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchGame(int64(i%50), 3)
	}
}

// midGame returns a board with about 40 tiles down, in its place phase.
func midGame(b *testing.B) *GameBoard {
	g := NewGameBoard("p0")
	_ = g.AddPlayer("a", "A")
	_ = g.AddPlayer("b", "B")
	g.SetRNG(rand.New(rand.NewSource(3)))
	_ = g.StartGame()
	mv := rand.New(rand.NewSource(4))
	for len(g.Tiles) < 40 && g.State == GameStatePlaying {
		pid := g.Turn.PlayerID
		held := g.Players[pid].TileRack[0].ID
		opts := g.GetValidPlacementsForPlayer()[held]
		if len(opts) == 0 {
			_, _, _ = g.DiscardUnplayableTile(pid, held)
			continue
		}
		o := opts[mv.Intn(len(opts))]
		_ = g.PlaceTileByID(pid, o.Coord, held, o.Rotations[0])
		if z := g.GetValidMeeplePlacementsForPlayer(); len(z) > 0 && mv.Intn(3) == 0 {
			_ = g.PlaceMeeple(o.Coord, z[0], pid)
		}
		_, _, _ = g.EndTurn()
	}
	return g
}

// BenchmarkValidPlacements times listing every legal spot for the tile in hand.
func BenchmarkValidPlacements(b *testing.B) {
	g := midGame(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.GetValidPlacementsForPlayer()
	}
}

// BenchmarkRebuildFeatureMap times tracing every city, road, field and monastery.
func BenchmarkRebuildFeatureMap(b *testing.B) {
	g := midGame(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.RebuildFeatureMap()
	}
}

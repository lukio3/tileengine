package tileengine

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	// Lets a meeple go on any tile in play, every turn.
	RegisterExpansion(&Expansion{ID: "test-anywhere", Version: 1,
		Tiles: map[string]Tile{"anywhere": testExtraTile("anywhere")},
		Rules: ExpansionRules{MeepleTiles: func(gb *GameBoard) []Coord {
			out := make([]Coord, 0, len(gb.Tiles))
			for i := len(gb.Tiles) - 1; i >= 0; i-- { // any order; the engine sorts
				out = append(out, gb.Tiles[i].Coord)
			}
			return out
		}},
	})
}

// allSpotsAccepted lists every zone on the board that CanPlaceMeepleAt
// accepts for the current player.
func allSpotsAccepted(b *GameBoard) []MeepleSpot {
	var out []MeepleSpot
	pid := b.Turn.PlayerID
	add := func(c Coord) {
		placed := b.tileMap[c]
		for zi := range placed.Tile.Zones {
			if b.CanPlaceMeepleAt(pid, c, zi) == nil {
				out = append(out, MeepleSpot{Coord: c, ZoneIndex: zi})
			}
		}
	}
	add(*b.LastPlacedTile)
	for _, p := range b.Tiles {
		if p.Coord != *b.LastPlacedTile {
			add(p.Coord)
		}
	}
	return out
}

// Over whole games, the spots listed are exactly the ones PlaceMeeple
// accepts, and none is on a river, an occupied feature, or a finished
// feature away from the tile just placed.
func TestMeepleSpotsAgreeWithPlaceMeeple(t *testing.T) {
	for _, exp := range [][]string{{"test-anywhere"}, {"river", "test-anywhere"}} {
		sawFinishedRefused := false
		for seed := int64(1); seed <= 4; seed++ {
			b := gameWith(t, seed, exp...)
			require.NoError(t, b.StartGame())
			mv := rand.New(rand.NewSource(seed))
			sawAway := false
			for turns := 0; b.State == GameStatePlaying; turns++ {
				require.Less(t, turns, 500)
				pid := b.Turn.PlayerID
				held := heldTile(b)
				opts := b.GetValidPlacementsForPlayer()[held.ID]
				if len(opts) == 0 {
					_, _, err := b.DiscardUnplayableTile(pid, held.ID)
					require.NoError(t, err)
					continue
				}
				o := opts[mv.Intn(len(opts))]
				require.NoError(t, b.PlaceTileByID(pid, o.Coord, held.ID, o.Rotations[mv.Intn(len(o.Rotations))]))

				spots := b.GetValidMeepleSpotsForPlayer()
				assert.Equal(t, allSpotsAccepted(b), spots, "seed %d turn %d", seed, turns)
				if len(b.Tiles) > 1 {
					assert.Equal(t, spots, b.ValidMeepleSpots, "the field matches the call")
				}
				// The old list is the spots on the tile just placed.
				var here []int
				for _, s := range spots {
					if s.Coord == o.Coord {
						here = append(here, s.ZoneIndex)
					}
				}
				old := b.GetValidMeeplePlacementsForPlayer()
				if len(old) == 0 {
					assert.Empty(t, here)
				} else {
					assert.Equal(t, here, old)
				}

				// Away from the new tile, nothing on a finished feature.
				fm := b.featuresInBoardOrder()
				for _, s := range spots {
					if s.Coord == o.Coord {
						continue
					}
					sawAway = true
					for _, g := range fm {
						for _, z := range g.Zones {
							if z.Coord == s.Coord && z.ZoneIndex == s.ZoneIndex {
								assert.False(t, b.isFeatureFinished(g))
								assert.Empty(t, g.Meeples)
							}
						}
					}
				}
				for _, g := range fm {
					if b.isFeatureFinished(g) && len(g.Meeples) == 0 {
						z := g.Zones[0]
						if z.Coord != o.Coord {
							err := b.CanPlaceMeepleAt(pid, z.Coord, z.ZoneIndex)
							if err != nil && err.Error() == "feature is already finished" {
								sawFinishedRefused = true
							}
						}
					}
				}

				if len(spots) > 0 && mv.Intn(3) == 0 {
					s := spots[mv.Intn(len(spots))]
					require.NoError(t, b.PlaceMeeple(s.Coord, s.ZoneIndex, pid))
					assert.Empty(t, b.GetValidMeepleSpotsForPlayer())
				}
				_, _, err := b.EndTurn()
				require.NoError(t, err)
				assert.Nil(t, b.ValidMeepleSpots)
			}
			assert.True(t, sawAway, "seed %d: meeples were offered away from the new tile", seed)
		}
		assert.True(t, sawFinishedRefused, "%v: a finished feature was refused", exp)
	}
}

// Without an expansion that opens up other tiles, nothing changes: the
// spots are the old zone list on the tile just placed, ValidMeepleSpots
// stays out of the JSON, and other tiles are refused as before.
func TestMeepleSpotsWithoutTheHook(t *testing.T) {
	b := startedBoard(t, 3)
	playFirstFit(t, b)
	pid := b.Turn.PlayerID
	held := heldTile(b)
	opts := b.GetValidPlacementsForPlayer()[held.ID]
	require.NotEmpty(t, opts)
	require.NoError(t, b.PlaceTileByID(pid, opts[0].Coord, held.ID, opts[0].Rotations[0]))
	zones := b.GetValidMeeplePlacementsForPlayer()
	spots := b.GetValidMeepleSpotsForPlayer()
	require.Len(t, spots, len(zones))
	for i, z := range zones {
		assert.Equal(t, MeepleSpot{Coord: opts[0].Coord, ZoneIndex: z}, spots[i])
	}
	assert.Nil(t, b.ValidMeepleSpots)
	data, err := json.Marshal(b.GameStateResponse())
	require.NoError(t, err)
	assert.NotContains(t, string(data), "validMeepleSpots")
	other := b.Tiles[0].Coord
	assert.ErrorContains(t, b.CanPlaceMeepleAt(pid, other, 0), "can only place meeples on the tile just placed")
}

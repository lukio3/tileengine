package tileengine

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func wbgGame(t *testing.T, seed int64, ids ...string) *GameBoard {
	t.Helper()
	if len(ids) == 0 {
		ids = []string{WildBaldGuyExpansionID}
	}
	return gameWith(t, seed, ids...)
}

func TestWildBaldGuyRegistersTwoFogTiles(t *testing.T) {
	e, err := GetExpansion(WildBaldGuyExpansionID)
	require.NoError(t, err)
	assert.Equal(t, WildBaldGuyVersion, e.Version)
	require.Len(t, e.Tiles, 1)
	assert.Equal(t, 2, e.Tiles[WildBaldGuyFogTileID].Count)

	b := wbgGame(t, 1)
	fog := 0
	for _, k := range b.DrawPile {
		if k == WildBaldGuyFogTileID {
			fog++
		}
	}
	assert.Equal(t, 2, fog)
}

func TestWildBaldGuyGameRepeats(t *testing.T) {
	play := func() []PlacedTile {
		b := wbgGame(t, 21)
		require.NoError(t, b.StartGame())
		playMeepleGame(t, b, 21, nil)
		return b.Tiles
	}
	assert.Equal(t, play(), play())
}

func TestFogMonasteryPoints(t *testing.T) {
	b := fogBoardWith(t, WildBaldGuyExpansionID)
	putTile(b, Coord{0, 0}, testCloister, "")
	ring := grid(-1, 1, -1, 1)
	putTile(b, Coord{-1, -1}, testFog, "")
	for _, c := range ring {
		if c != (Coord{0, 0}) && c != (Coord{-1, -1}) {
			putTile(b, c, testCloister, "")
		}
	}
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	events := b.ScoreCompletedFeatures()
	require.NotEmpty(t, events)
	assert.Equal(t, 8, events[0].GetPoints(), "finished, but the fog tile scores nothing")

	open := fogBoardWith(t, WildBaldGuyExpansionID)
	putTile(open, Coord{0, 0}, testCloister, "")
	putTile(open, Coord{1, 0}, testFog, "")
	putTile(open, Coord{-1, 0}, testCityCap, "")
	open.Meeples = append(open.Meeples, &Meeple{PlayerID: "p2", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	open.ScoreIncompleteFeatures()
	assert.Equal(t, 2, open.Players["p2"].TotalScore, "the monastery and the city tile; not the fog")
}

// Random games with the fog tiles end cleanly and never discard a fog tile.
func TestFogGamesEnd(t *testing.T) {
	for seed := int64(0); seed < 40; seed++ {
		b := wbgGame(t, seed)
		require.NoError(t, b.StartGame())
		mv := rand.New(rand.NewSource(seed))
		for turns := 0; b.State == GameStatePlaying; turns++ {
			require.Less(t, turns, 500)
			pid := b.Turn.PlayerID
			held := heldTile(b)
			opts := b.GetValidPlacementsForPlayer()[held.ID]
			if len(opts) == 0 {
				require.NotEqual(t, WildBaldGuyFogTileID, held.ID)
				_, err := b.DiscardUnplayableTile(pid, held.ID)
				require.NoError(t, err)
				continue
			}
			o := opts[mv.Intn(len(opts))]
			require.NoError(t, b.PlaceTileByID(pid, o.Coord, held.ID, o.Rotations[mv.Intn(len(o.Rotations))]))
			_, _, err := b.EndTurn()
			require.NoError(t, err)
		}
	}
}

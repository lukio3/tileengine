package tileengine

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	// Each player has one closed tile of their own to place as a turn's tile.
	hall := Tile{ID: "own-hall", Count: -1, Zones: []FeatureZone{{Type: FeatureTownHall, X: 50, Y: 50, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}}}}
	placed := func(gb *GameBoard) map[string]bool {
		s := map[string]bool{}
		_, _ = gb.LoadExpansionState("test-own-tile", &s)
		return s
	}
	RegisterExpansion(&Expansion{ID: "test-own-tile", Version: 1,
		Tiles: map[string]Tile{"own-hall": hall, "own-other": testExtraTile("own-other")},
		Rules: ExpansionRules{
			Holds: func(gb *GameBoard, playerID string) bool { return !placed(gb)[playerID] },
			Moves: func(gb *GameBoard) []Move {
				if gb.Turn.Phase != PhasePlace || placed(gb)[gb.Turn.PlayerID] {
					return nil
				}
				var out []Move
				for _, o := range gb.GetValidPlacementsForTile(hall) {
					out = append(out, Move{PlayerID: gb.Turn.PlayerID, Kind: "own", Coord: o.Coord})
				}
				return out
			},
			Do: func(gb *GameBoard, m Move) ([]ScoringEvent, error) {
				if err := gb.placeOwnTile(m.Coord, hall); err != nil {
					return nil, err
				}
				s := placed(gb)
				s[m.PlayerID] = true
				return nil, gb.SaveExpansionState("test-own-tile", s)
			},
		},
	})
}

// A tile with a negative count isn't in the bag. Placed by its owner as the
// turn's tile it closes what it touches, takes no meeple, and leaves the
// tile in their rack for next time.
func TestAPlayersOwnTile(t *testing.T) {
	b := startedWith(t, "test-own-tile")
	assert.NotContains(t, b.DrawPile, "own-hall")
	putTile(b, Coord{0, 0}, testCityCap, "")
	b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 0)
	b.Turn.Phase = PhasePlace
	rack := b.Players["p1"].TileRack
	assert.Len(t, b.ValidMoves(), 4)
	for _, m := range b.ValidMoves() {
		if m.Coord == (Coord{0, 1}) {
			_, _, err := b.DoMove(m)
			require.NoError(t, err)
		}
	}
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Empty(t, b.ValidMeeplePlacements)
	assert.ErrorContains(t, b.PlaceMeeple(Coord{0, 1}, 0, "p1"), "townhall")
	assert.Equal(t, rack, b.Players["p1"].TileRack)
	events := endTurn(t, b)
	require.Len(t, events, 1)
	assert.Equal(t, 2, events[0].GetPoints(), "a finished city of one tile")
	assert.Equal(t, "p2", events[0].GetPlayerID())
	placed, _ := b.TileAt(Coord{0, 1})
	assert.Equal(t, "p1", placed.PlacedBy)
}

// Once the bag and the racks are empty, players who still hold a tile get
// turns for it, and the game ends when no one does.
func TestTheGameWaitsForOwnTiles(t *testing.T) {
	b := startedWith(t, "test-own-tile")
	b.DrawPile = nil
	b.Players["p2"].TileRack = nil
	require.NoError(t, b.SaveExpansionState("test-own-tile", map[string]bool{"p2": true}))
	putTile(b, Coord{0, 0}, testCloister, "")
	play(t, b, 1, 0, testCloister)
	require.Empty(t, b.Players["p1"].TileRack)
	endTurn(t, b)
	assert.Equal(t, []any{"p1", PhasePlace}, []any{b.Turn.PlayerID, b.Turn.Phase}, "p2 has nothing left")
	m, _, _, err := b.AutoMove()
	require.NoError(t, err)
	assert.Equal(t, "own", m.Kind)
	_, _, err = b.EndTurn()
	require.NoError(t, err)
	assert.Equal(t, GameStateFinished, b.State)
}

// A tile that fits nowhere can be thrown away with the bag empty, and the
// player still has their own to place.
func TestOwnTileAfterADiscard(t *testing.T) {
	b := startedWith(t, "test-own-tile")
	b.DrawPile = nil
	putTile(b, Coord{0, 0}, testCloister, "")
	b.Players["p1"].TileRack = []Tile{b.TileCatalog["tile-C"]}
	turnFor(b, "p1")
	_, _, err := b.DiscardUnplayableTile("p1", "tile-C")
	require.NoError(t, err)
	assert.Equal(t, []any{"p1", PhasePlace}, []any{b.Turn.PlayerID, b.Turn.Phase})
	assert.NotEmpty(t, b.ValidMoves())
}

func TestWholeGamesWithOwnTiles(t *testing.T) {
	for seed := int64(1); seed <= 6; seed++ {
		b := pdGame(t, seed, 1, "test-own-tile", RiverExpansionID, SmellySwampManExpansionID)
		playOut(t, b, rand.New(rand.NewSource(seed)), nil)
		n := 0
		for _, placed := range b.Tiles {
			if placed.Tile.Zones[0].Type == FeatureTownHall {
				n++
			}
		}
		assert.Equal(t, len(b.Players), n)
		raw, err := json.Marshal(b.GameStateResponse())
		require.NoError(t, err)
		assert.NotContains(t, string(raw), "count")
	}
}

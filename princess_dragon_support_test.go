package tileengine

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The meeple rules follow the rulebook: no meeple on a volcano tile, then or
// later through a portal; any other tile is fine, the dragon's included.
func TestMeeplesOnTheDragonsTileAndVolcanoes(t *testing.T) {
	b := pdGame(t, 1, 1, PrincessDragonExpansionID)
	pid := b.Turn.PlayerID
	pdPutTile(b, Coord{0, 0}, "pd-dragon-9", 0)  // straight road, north to south
	pdPutTile(b, Coord{1, 0}, "pd-volcano-4", 0) // a volcano the dragon has left
	pdPutTile(b, Coord{0, 1}, "pd-dragon-9", 0)
	dragon := Coord{0, 0}
	require.NoError(t, b.savePrincessDragon(PrincessDragonState{Dragon: &dragon}))
	rackOf(b, "pd-portal-6")
	require.NoError(t, b.PlaceTileByID(pid, Coord{0, 2}, "pd-portal-6", 180))

	spots := b.GetValidMeepleSpotsForPlayer()
	assert.Contains(t, spots, MeepleSpot{Coord: dragon, ZoneIndex: 1}, "the dragon's tile is open")
	for _, sp := range spots {
		assert.NotEqual(t, Coord{1, 0}, sp.Coord, "a volcano stays closed")
	}
	assert.ErrorContains(t, b.PlaceMeeple(Coord{1, 0}, 0, pid), "volcano")
	require.NoError(t, b.PlaceMeeple(dragon, 1, pid))
}

// The journey saves with lower-case names, like the rest of the board, and
// a game saved with the old capitalised names still loads.
func TestDragonJourneyJSON(t *testing.T) {
	b := pdBoard(t, Coord{0, 0}, grid(-1, 1, -1, 1)...)
	first := b.Turn.PlayerID
	placeDragonTile(t, b, Coord{2, 0})
	raw := string(b.ExpansionState[PrincessDragonExpansionID])
	assert.Contains(t, raw, `"journey":{"mover":"`+first+`","steps":0,"visited":[{"x":0,"y":0}]}`)

	old := `{"dragon":{"x":0,"y":0},"journey":{"Mover":"` + first + `","Steps":2,"Visited":[{"x":0,"y":0}]}}`
	b.ExpansionState[PrincessDragonExpansionID] = json.RawMessage(old)
	s := pdState(t, b)
	require.NotNil(t, s.Journey)
	assert.Equal(t, first, s.Journey.Mover)
	assert.Equal(t, 2, s.Journey.Steps)
}

// When a discard passes the turn, the fairy's point for the next player is
// reported, as EndTurn reports it.
func TestDiscardReportsTheFairysPoint(t *testing.T) {
	b := pdBoard(t, Coord{0, 0}, grid(-1, 1, -1, 1)...) // fields all round
	first, second := b.Turn.PlayerID, otherPlayer(b)
	addMeeple(b, second, Coord{1, 1})
	s := pdState(t, b)
	at, i := Coord{1, 1}, 0
	s.Fairy, s.FairyMeeple = &at, &i
	require.NoError(t, b.savePrincessDragon(s))

	b.DrawPile = nil
	rackOf(b, "tile-C") // city on every side: fits nowhere among the fields
	b.Players[second].TileRack = []Tile{b.TileCatalog["pd-volcano-4"]}
	require.Empty(t, b.GetValidPlacementsForPlayer())

	scored, final, err := b.DiscardUnplayableTile(first, "tile-C")
	require.NoError(t, err)
	assert.Nil(t, final)
	assert.Equal(t, second, b.Turn.PlayerID)
	require.Len(t, scored, 1)
	point, ok := scored[0].(*FairyTurnScoringEvent)
	require.True(t, ok)
	assert.Equal(t, second, point.PlayerID)
	assert.Equal(t, 1, b.Players[second].InGameScore)
}

// What a client gets carries the dragon's, the fairy's and the princess's
// moves, so it needn't work them out.
func TestGameStateResponseCarriesTheMoves(t *testing.T) {
	asJSON := func(b *GameBoard) map[string]any {
		raw, err := json.Marshal(b.GameStateResponse())
		require.NoError(t, err)
		var m map[string]any
		require.NoError(t, json.Unmarshal(raw, &m))
		return m
	}

	// The dragon on its journey.
	b := pdBoard(t, Coord{0, 0}, grid(-1, 1, -1, 1)...)
	placeDragonTile(t, b, Coord{2, 0})
	r := b.GameStateResponse()
	assert.Equal(t, b.ValidDragonMoves(), r.DragonMoves)
	assert.Equal(t, []any{"N", "E", "S", "W"}, asJSON(b)["validDragonMoves"])
	assert.Nil(t, r.FairyMoves, "no meeple step while the dragon flies")
	assert.Nil(t, b.DragonMoves, "kept off the board itself")

	// The princess and the fairy, in the meeple step.
	b, first, _ := princessBoard(t)
	rackOf(b, "pd-princess-3")
	require.NoError(t, b.PlaceTileByID(first, Coord{-1, 0}, "pd-princess-3", 0))
	r = b.GameStateResponse()
	assert.Equal(t, []int{0}, r.PrincessRemovals)
	assert.Equal(t, []int{1}, r.FairyMoves, "the first player's own meeple")
	assert.Nil(t, r.DragonMoves)
	m := asJSON(b)
	assert.Equal(t, []any{float64(0)}, m["validPrincessRemovals"])
	assert.Equal(t, []any{float64(1)}, m["validFairyMoves"])

	// A response of a response keeps them; the tile index isn't sent.
	assert.Equal(t, r.FairyMoves, r.GameStateResponse().FairyMoves)
	assert.Equal(t, r.PrincessRemovals, r.GameStateResponse().PrincessRemovals)

	// A game without the expansion sends none of it.
	plain := pdGame(t, 1, 1)
	m = asJSON(plain)
	for _, k := range []string{"validDragonMoves", "validFairyMoves", "validPrincessRemovals"} {
		assert.NotContains(t, m, k)
	}
}

// Players get how many tiles are still to come, never the pile's order. The
// dragon tiles set aside for the first volcano count as still to come.
func TestGameStateResponseHidesThePile(t *testing.T) {
	b := pdGame(t, 1, 1, PrincessDragonExpansionID)
	require.NoError(t, b.savePrincessDragon(PrincessDragonState{SetAside: []string{"pd-dragon-1", "pd-dragon-2"}}))
	r := b.GameStateResponse()
	assert.Nil(t, r.DrawPile)
	assert.Equal(t, len(b.DrawPile)+2, r.TilesLeft)
	assert.Equal(t, r.TilesLeft, r.GameStateResponse().TilesLeft, "kept by a response of a response")
	raw, err := json.Marshal(r)
	require.NoError(t, err)
	var m map[string]any
	require.NoError(t, json.Unmarshal(raw, &m))
	assert.Nil(t, m["drawPile"], "the pile isn't sent")
	assert.Equal(t, float64(len(b.DrawPile)+2), m["tilesLeft"])
	assert.NotEmpty(t, b.DrawPile, "the board itself keeps it")

	// Without the expansion, it's the pile alone.
	plain := pdGame(t, 1, 1)
	assert.Equal(t, len(plain.DrawPile), plain.GameStateResponse().TilesLeft)
}

// A client that passes play with AdvanceTurn alone holds no more than the
// turn just begun's turn-start points.
func TestTurnStartPointsDontPileUp(t *testing.T) {
	b := pdBoard(t, Coord{0, 0}, grid(-1, 1, -1, 1)...)
	second := otherPlayer(b)
	addMeeple(b, second, Coord{1, 1})
	s := pdState(t, b)
	at, i := Coord{1, 1}, 0
	s.Fairy, s.FairyMeeple = &at, &i
	require.NoError(t, b.savePrincessDragon(s))
	for n := 0; n < 6; n++ {
		b.Turn.Phase = PhaseEnd
		b.AdvanceTurn()
		b.AdvanceTurn()
		assert.LessOrEqual(t, len(b.turnStartEvents), 1)
	}
	assert.Equal(t, 3, b.Players[second].InGameScore, "the points are still given")
}

func init() {
	// Reverses the draw pile where it lies, then refuses: the undo must
	// still put the pile back as it was.
	RegisterExpansion(&Expansion{ID: "test-afterplace-reorders", Version: 1,
		Tiles: map[string]Tile{"afterplace-reorders": testExtraTile("afterplace-reorders")},
		Rules: ExpansionRules{
			AfterPlace: func(gb *GameBoard, _ Coord, _ Tile) error {
				if len(gb.Tiles) == 2 {
					slices.Reverse(gb.DrawPile)
					return fmt.Errorf("refused after reordering")
				}
				return nil
			},
		},
	})
}

func TestAfterPlaceUndoRestoresAPileReorderedInPlace(t *testing.T) {
	b := gameWith(t, 2, "test-afterplace-reorders")
	require.NoError(t, b.StartGame())
	for len(b.Tiles) != 1 {
		playFirstFit(t, b)
	}
	before := slices.Clone(b.DrawPile)
	pid, held := b.Turn.PlayerID, heldTile(b)
	opts := b.GetValidPlacementsForPlayer()[held.ID]
	require.NotEmpty(t, opts)
	err := b.PlaceTileByID(pid, opts[0].Coord, held.ID, opts[0].Rotations[0])
	assert.ErrorContains(t, err, "refused after reordering")
	assert.Equal(t, before, b.DrawPile)
}

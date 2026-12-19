package tileengine

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// No meeple goes on the tile the dragon is on, through a portal either.
func TestNoMeepleOnTheDragonsTile(t *testing.T) {
	b := pdGame(t, 1, 1, PrincessDragonExpansionID)
	pid := b.Turn.PlayerID
	pdPutTile(b, Coord{0, 0}, "pd-dragon-9", 0) // straight road, north to south
	pdPutTile(b, Coord{0, 1}, "pd-dragon-9", 0)
	dragon := Coord{0, 0}
	require.NoError(t, b.savePrincessDragon(PrincessDragonState{Dragon: &dragon}))
	rackOf(b, "pd-portal-6")
	require.NoError(t, b.PlaceTileByID(pid, Coord{0, 2}, "pd-portal-6", 180))

	spots := b.GetValidMeepleSpotsForPlayer()
	require.NotEmpty(t, spots)
	for _, sp := range spots {
		assert.NotEqual(t, dragon, sp.Coord, "the portal doesn't open the dragon's tile")
	}
	assert.Contains(t, spots, MeepleSpot{Coord: Coord{0, 1}, ZoneIndex: 1}, "a tile beside it is open")
	assert.ErrorContains(t, b.PlaceMeeple(dragon, 1, pid), "dragon's tile")
	require.NoError(t, b.PlaceMeeple(Coord{0, 1}, 1, pid))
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

	// A game without the expansion sends none of it.
	plain := pdGame(t, 1, 1)
	m = asJSON(plain)
	for _, k := range []string{"validDragonMoves", "validFairyMoves", "validPrincessRemovals"} {
		assert.NotContains(t, m, k)
	}
}

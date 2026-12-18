package tileengine

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testState struct {
	Count int   `json:"count"`
	At    Coord `json:"at"`
}

// A game that never saves expansion state saves exactly as before: no new
// key in the board, the client view or the delta.
func TestNoExpansionStateNoNewKey(t *testing.T) {
	b := playedGame(t, 4, 6)
	for name, v := range map[string]any{
		"board":    b,
		"response": b.GameStateResponse(),
		"delta":    b.NewGameStateDelta("PlaceTile"),
	} {
		data, err := json.Marshal(v)
		require.NoError(t, err)
		assert.NotContains(t, string(data), "expansionState", name)
	}
}

func TestExpansionStateSavesAndLoads(t *testing.T) {
	b := playedGame(t, 4, 6)
	var got testState
	found, err := b.LoadExpansionState("test", &got)
	require.NoError(t, err)
	assert.False(t, found)

	want := testState{Count: 3, At: Coord{2, -1}}
	require.NoError(t, b.SaveExpansionState("test", want))
	found, err = b.LoadExpansionState("test", &got)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, want, got)

	// Carried by the client view and the delta.
	for name, v := range map[string]any{
		"response": b.GameStateResponse(),
		"delta":    b.NewGameStateDelta("PlaceMeeple"),
	} {
		data, err := json.Marshal(v)
		require.NoError(t, err)
		assert.Contains(t, string(data), `"expansionState":{"test":{"count":3,"at":{"x":2,"y":-1}}}`, name)
	}

	// Survives a save and reload, and play goes on.
	data, err := json.Marshal(b)
	require.NoError(t, err)
	var loaded GameBoard
	require.NoError(t, json.Unmarshal(data, &loaded))
	loaded.TileCatalog = MustGetTileCatalog(loaded.Config.TileCatalogID).Tiles
	loaded.RebuildTileMap()
	got = testState{}
	found, err = loaded.LoadExpansionState("test", &got)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, want, got)
	playFirstFit(t, &loaded)

	// Removing the only state removes the key.
	require.NoError(t, loaded.SaveExpansionState("test", nil))
	assert.Nil(t, loaded.ExpansionState)
	data, err = json.Marshal(&loaded)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "expansionState")
}

func TestExpansionStateErrors(t *testing.T) {
	b := NewGameBoard("x")
	assert.ErrorContains(t, b.SaveExpansionState("test", make(chan int)), "can't save")
	b.ExpansionState = map[string]json.RawMessage{"test": json.RawMessage(`"not an object"`)}
	var got testState
	found, err := b.LoadExpansionState("test", &got)
	assert.True(t, found)
	assert.ErrorContains(t, err, "can't read")
}

// A save from before expansion state existed has no such key, and loads and
// plays on as before.
func TestOldSaveHasNoExpansionState(t *testing.T) {
	b := playedGame(t, 7, 5)
	data, err := json.Marshal(b)
	require.NoError(t, err)
	var raw map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &raw))
	_, has := raw["expansionState"]
	require.False(t, has)

	var loaded GameBoard
	require.NoError(t, json.Unmarshal(data, &loaded))
	loaded.TileCatalog = MustGetTileCatalog(loaded.Config.TileCatalogID).Tiles
	loaded.RebuildTileMap()
	assert.Nil(t, loaded.ExpansionState)
	playFirstFit(t, &loaded)
}

// playedGame is a started two-player game after turns turns of playFirstFit.
func playedGame(t *testing.T, seed int64, turns int) *GameBoard {
	t.Helper()
	b := startedBoard(t, seed)
	for i := 0; i < turns; i++ {
		playFirstFit(t, b)
	}
	return b
}

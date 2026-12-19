package tileengine

import (
	"encoding/json"
	"math/rand"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testExtraTile is a plain field, the only tile of the test expansions.
func testExtraTile(id string) Tile {
	return Tile{ID: id, Zones: []FeatureZone{
		{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}, X: 50, Y: 50},
	}, Count: 3}
}

func init() {
	RegisterExpansion(&Expansion{ID: "test-extra", Version: 2, Tiles: map[string]Tile{"extra-field": testExtraTile("extra-field")}})
	// Clashes with the starter catalog's tile-B, by tile ID.
	RegisterExpansion(&Expansion{ID: "test-clash-id", Version: 1, Tiles: map[string]Tile{"other-key": testExtraTile("tile-B")}})
	// Clashes with test-extra, by key.
	RegisterExpansion(&Expansion{ID: "test-clash-key", Version: 1, Tiles: map[string]Tile{"extra-field": testExtraTile("another")}})
}

func extraConfig(refs ...ExpansionRef) GameConfig {
	cfg := DefaultGameConfig()
	cfg.Expansions = refs
	return cfg
}

func TestCatalogForWithoutExpansionsIsTheBaseCatalog(t *testing.T) {
	for _, cfg := range []GameConfig{DefaultGameConfig(), extraConfig(), extraConfig([]ExpansionRef{}...)} {
		got, err := CatalogFor(cfg)
		require.NoError(t, err)
		want := MustGetTileCatalog(StarterCatalogID).Tiles
		assert.Equal(t, reflect.ValueOf(want).Pointer(), reflect.ValueOf(got).Pointer(), "the registered map itself, as before")
	}
}

func TestCatalogForAddsExpansionTilesOnlyWhenOn(t *testing.T) {
	starter := MustGetTileCatalog(StarterCatalogID).Tiles
	before := len(starter)

	merged, err := CatalogFor(extraConfig(ExpansionRef{ID: "test-extra", Version: 2}))
	require.NoError(t, err)
	assert.Len(t, merged, before+1)
	assert.Equal(t, "extra-field", merged["extra-field"].ID)
	assert.Len(t, starter, before, "the registered catalog is not changed")
	_, inStarter := starter["extra-field"]
	assert.False(t, inStarter)

	on := NewGameBoardWithConfig("x", extraConfig(ExpansionRef{ID: "test-extra", Version: 2}))
	off := NewGameBoard("x")
	assert.Len(t, on.DrawPile, len(off.DrawPile)+3, "three copies of the extra tile")
	assert.NotContains(t, off.DrawPile, "extra-field")
	assert.Contains(t, on.DrawPile, "extra-field")
}

func TestNewGameChecksExpansions(t *testing.T) {
	cases := map[string]struct {
		refs []ExpansionRef
		want string
	}{
		"unknown":         {[]ExpansionRef{{ID: "nope", Version: 1}}, "expansion 'nope' not found"},
		"wrong version":   {[]ExpansionRef{{ID: "test-extra", Version: 1}}, "asks for version 1, but version 2 is registered"},
		"listed twice":    {[]ExpansionRef{{ID: "test-extra", Version: 2}, {ID: "test-extra", Version: 2}}, "listed more than once"},
		"clashing ID":     {[]ExpansionRef{{ID: "test-clash-id", Version: 1}}, "tile 'tile-B' is in both catalog starter and expansion test-clash-id"},
		"clashing key":    {[]ExpansionRef{{ID: "test-extra", Version: 2}, {ID: "test-clash-key", Version: 1}}, "tile 'extra-field' is in both expansion test-extra and expansion test-clash-key"},
		"unknown catalog": {nil, "tile catalog 'missing' not found"},
	}
	for name, c := range cases {
		cfg := extraConfig(c.refs...)
		if name == "unknown catalog" {
			cfg.TileCatalogID = "missing"
		}
		b, err := NewGame("x", cfg)
		assert.Nil(t, b, name)
		if assert.Error(t, err, name) {
			assert.Contains(t, err.Error(), c.want, name)
		}
		_, err = CatalogFor(cfg)
		assert.Error(t, err, name)
		assert.Panics(t, func() { NewGameBoardWithConfig("x", cfg) }, name)
	}
}

func TestValidateAndRegisterExpansion(t *testing.T) {
	assert.ErrorContains(t, ValidateExpansion(nil), "nil")
	assert.ErrorContains(t, ValidateExpansion(&Expansion{Version: 1, Tiles: map[string]Tile{"a": testExtraTile("a")}}), "ID cannot be empty")
	assert.ErrorContains(t, ValidateExpansion(&Expansion{ID: "e", Tiles: map[string]Tile{"a": testExtraTile("a")}}), "version must be 1 or more")
	assert.ErrorContains(t, ValidateExpansion(&Expansion{ID: "e", Version: 1}), "has no tiles")
	assert.ErrorContains(t, ValidateExpansion(&Expansion{ID: "e", Version: 1, Tiles: map[string]Tile{"a": {ID: "a"}}}), "has no zones")
	assert.Panics(t, func() { RegisterExpansion(&Expansion{ID: "e"}) })
	_, err := GetExpansion("e")
	assert.Error(t, err, "a refused expansion is not registered")

	e, err := GetExpansion("test-extra")
	require.NoError(t, err)
	assert.Equal(t, ExpansionRef{ID: "test-extra", Version: 2}, e.Ref())
	ids := GetAllExpansionIDs()
	assert.IsIncreasing(t, ids)
	assert.Subset(t, ids, []string{"test-clash-id", "test-clash-key", "test-extra"})
}

func TestNewGameKeepsItsOwnExpansionList(t *testing.T) {
	refs := []ExpansionRef{{ID: "test-extra", Version: 2}}
	b, err := NewGame("x", extraConfig(refs...))
	require.NoError(t, err)
	refs[0].Version = 99
	assert.Equal(t, 2, b.Config.Expansions[0].Version)
}

func TestSaveAndLoadWithExpansions(t *testing.T) {
	// Without expansions the saved config has no expansions key at all, as
	// before, and loading through CatalogFor gives the same catalog.
	plain := startedBoard(t, 4)
	data, err := json.Marshal(plain)
	require.NoError(t, err)
	assert.NotContains(t, string(data), `"expansions"`)

	cfg := extraConfig(ExpansionRef{ID: "test-extra", Version: 2})
	b, err := NewGame("p1", cfg)
	require.NoError(t, err)
	require.NoError(t, b.AddPlayer("p1", "Alice"))
	require.NoError(t, b.AddPlayer("p2", "Bob"))
	b.SetRNG(rand.New(rand.NewSource(4)))
	require.NoError(t, b.StartGame())
	for i := 0; i < 10; i++ {
		playFirstFit(t, b)
	}

	data, err = json.Marshal(b)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"expansions":[{"id":"test-extra","version":2}]`)

	var loaded GameBoard
	require.NoError(t, json.Unmarshal(data, &loaded))
	loaded.TileCatalog, err = CatalogFor(loaded.Config)
	require.NoError(t, err)
	loaded.RebuildTileMap()
	for loaded.State == GameStatePlaying {
		playFirstFit(t, &loaded)
	}
	assert.Equal(t, GameStateFinished, loaded.State)
	extra := 0
	for _, p := range loaded.Tiles {
		if p.Tile.ID == "extra-field" {
			extra++
		}
	}
	assert.Equal(t, 3, extra, "the expansion's tiles were dealt and played")
}

// playFirstFit plays one turn: the first rack tile that fits, at its first
// spot and rotation, or a discard if nothing fits.
func playFirstFit(t *testing.T, b *GameBoard) {
	t.Helper()
	pid := b.Turn.PlayerID
	valid := b.GetValidPlacementsForPlayer()
	for _, tile := range b.Players[pid].TileRack {
		if opts := valid[tile.ID]; len(opts) > 0 {
			require.NoError(t, b.PlaceTileByID(pid, opts[0].Coord, tile.ID, opts[0].Rotations[0]))
			_, _, err := b.EndTurn()
			require.NoError(t, err)
			return
		}
	}
	_, _, err := b.DiscardUnplayableTile(pid, b.Players[pid].TileRack[0].ID)
	require.NoError(t, err)
}

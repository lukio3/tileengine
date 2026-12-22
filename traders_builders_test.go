package tileengine

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every tile, as it is in the box: a slip in the data shows up here.
func TestTradersBuildersTiles(t *testing.T) {
	want := map[string]string{
		"tb-wine-1":  "RCCR city:ES+wine road:N road:W field:NW>0 field:N>0 field:W>0",
		"tb-wine-2":  "CCCC city:ES+wine city:NW field:>0>1",
		"tb-wine-3":  "CCFF city:NE+wine field:SW>0",
		"tb-wine-4":  "CCFC city:EW+wine city:N field:>0>1 field:S>0",
		"tb-wine-5":  "CCRC city:NEW+wine road:S field:S>0 field:S>0",
		"tb-wine-6":  "CRFC city:NW+wine road:E field:E>0 field:E>0 field:S>0",
		"tb-wine-7":  "CFCF city:NS+wine field:W>0 field:E>0",
		"tb-wine-8":  "CRCR city:NS+wine road:W road:E field:W>0 field:W>0 field:E>0 field:E>0",
		"tb-wine-9":  "CFCR city:NS+wine road:W field:W>0 field:W>0 field:E>0",
		"tb-grain-1": "FFCC city:SW+grain field:NE>0",
		"tb-grain-2": "FCRC city:EW+grain road:S field:N>0 field:S>0 field:S>0",
		"tb-grain-3": "FRCC city:SW+grain road:E field:NE>0 field:E>0",
		"tb-grain-4": "RCCC city:SW+grain city:E road:N field:N>0 field:N>0>1",
		"tb-grain-5": "CCFC city:NEW+grain field:S>0",
		"tb-grain-6": "RCCF city:ES+grain road:N field:N>0 field:N>0 field:W>0",
		"tb-cloth-1": "RCCR city:ES+cloth road:N road:W field:N>0 field:N>0 field:W>0 field:W>0",
		"tb-cloth-2": "CCCC city:NW+cloth city:E city:S field:>0>1>2",
		"tb-cloth-3": "FCCC city:EW+cloth city:S field:>0>1 field:N>0",
		"tb-cloth-4": "RFCC city:SW+cloth road:N field:N>0 field:NE>0",
		"tb-cloth-5": "CRCC city:NW+cloth city:S road:E field:E>0 field:E>0>1",
		"tb-plain-1": "FRRC city:W road:E road:S field:NE>0 field:ES field:S>0",
		"tb-plain-2": "FRRR monastery: road:W road:S road:E field:NEW field:ES field:SW",
		"tb-plain-3": "RRRR road:NS road:EW field:NW field:NE field:ES field:SW",
		"tb-plain-4": "FCRF city:E road:S field:S>0 field:NSW>0",
	}
	checkTiles(t, TradersBuildersExpansion(), want)
	kinds := map[BonusType]int{}
	for _, tile := range tbTiles {
		for i, z := range tile.Zones {
			if z.Bonus != nil {
				assert.Zero(t, i, "%s: the goods are in the first city", tile.ID)
				kinds[z.Bonus.Type]++
			}
		}
	}
	assert.Equal(t, map[BonusType]int{BonusWine: 9, BonusGrain: 6, BonusCloth: 5}, kinds)
}

// checkTiles checks an expansion's tiles against want, one described line
// for each by describeTile, and that no two meeples would overlap.
func checkTiles(t *testing.T, e *Expansion, want map[string]string) {
	t.Helper()
	require.NoError(t, ValidateExpansion(e))
	require.Len(t, e.Tiles, len(want))
	for id, tile := range e.Tiles {
		assert.Equal(t, id, tile.ID)
		assert.Equal(t, want[id], describeTile(t, tile), id)
		for i, a := range tile.Zones {
			for _, b := range tile.Zones[i+1:] {
				dx, dy := a.X-b.X, a.Y-b.Y
				assert.Greater(t, dx*dx+dy*dy, 100.0, "%s: meeples would overlap", id)
			}
		}
	}
}

func TestGoodsNeedACity(t *testing.T) {
	tile := testRoadStraight
	tile.Zones = append([]FeatureZone(nil), tile.Zones...)
	tile.Zones[0].Bonus = &ZoneBonus{Type: BonusGrain, X: 50, Y: 50}
	assert.ErrorContains(t, ValidateTileCatalog(map[string]Tile{"x": tile}, "c"), "only cities can have goods")
}

func tbState(t *testing.T, b *GameBoard) TradersBuildersState {
	t.Helper()
	s, err := b.TradersBuilders()
	require.NoError(t, err)
	return s
}

// turnFor starts a turn of pid's own on b, ready to place a tile.
func turnFor(b *GameBoard, pid string) {
	b.Index = slices.Index(b.Order, pid)
	b.Turn = Turn{PlayerID: pid, Phase: PhasePlace}
}

// play gives the current player this tile and plays it as it is turned.
func play(t *testing.T, b *GameBoard, x, y int, tile Tile) {
	t.Helper()
	held := tile.Rotated(-tile.Rotation)
	if rack := b.Players[b.Turn.PlayerID].TileRack; len(rack) > 0 {
		rack[0] = held
	} else {
		b.Players[b.Turn.PlayerID].TileRack = []Tile{held}
	}
	require.NoError(t, b.PlaceTile(Coord{x, y}, tile))
}

func endTurn(t *testing.T, b *GameBoard) []ScoringEvent {
	t.Helper()
	scored, _, err := b.EndTurn()
	require.NoError(t, err)
	return scored
}

// startedWith is a started game with these expansions and an empty board,
// on p1's turn.
func startedWith(t *testing.T, ids ...string) *GameBoard {
	t.Helper()
	b := gameWith(t, 1, ids...)
	require.NoError(t, b.StartGame())
	b.Tiles, b.Order = nil, []string{"p1", "p2"}
	b.RebuildTileMap()
	turnFor(b, "p1")
	return b
}

// Whoever finishes a city takes its goods, though only someone else has a
// meeple in it. The city itself scores as always.
func TestGoodsGoToWhoeverFinishesTheCity(t *testing.T) {
	b := startedWith(t, TradersBuildersExpansionID)
	play(t, b, 0, 0, tbTiles["tb-wine-7"]) // city from north to south
	require.NoError(t, b.PlaceMeeple(Coord{0, 0}, 0, "p1"))
	endTurn(t, b)
	play(t, b, 0, 1, testCityCap.Rotated(180))
	assert.Empty(t, tbState(t, b).Goods, "not finished yet")
	endTurn(t, b)
	turnFor(b, "p2")
	play(t, b, 0, -1, testCityCap)
	want := map[string]map[BonusType]int{"p2": {BonusWine: 1}}
	assert.Equal(t, want, tbState(t, b).Goods, "as soon as the tile is down")
	b = reloadBoard(t, b, true)
	endTurn(t, b)
	assert.Equal(t, want, tbState(t, b).Goods, "once")
	assert.Equal(t, 6, b.Players["p1"].InGameScore)
	assert.Equal(t, 0, b.Players["p2"].InGameScore)
}

// Goods come without any meeple in the city, for each city the tile
// finishes, and once for a city that meets the tile twice.
func TestGoodsWithoutMeeples(t *testing.T) {
	b := startedWith(t, TradersBuildersExpansionID)
	putTile(b, Coord{0, 1}, tbTiles["tb-grain-5"].Rotated(180), "") // its field to the north
	putTile(b, Coord{-1, 1}, testCityCap.Rotated(90), "")
	putTile(b, Coord{1, 1}, testCityCap.Rotated(270), "")
	putTile(b, Coord{0, -1}, tbTiles["tb-cloth-3"].Rotated(180), "") // the city with no goods to the north
	play(t, b, 0, 0, Tile{ID: "two-cities", Zones: []FeatureZone{
		icZone(FeatureCity, 50, 90, NorthFull), icZone(FeatureCity, 50, 10, SouthFull),
		icZone(FeatureField, 10, 50, WestFull), icZone(FeatureField, 90, 50, EastFull),
	}})
	assert.Equal(t, map[string]map[BonusType]int{"p1": {BonusGrain: 1}}, tbState(t, b).Goods)

	b = startedWith(t, TradersBuildersExpansionID, SmellySwampManExpansionID)
	putTile(b, Coord{0, 0}, tbTiles["tb-wine-7"], "")
	putTile(b, Coord{0, 1}, tbTiles["tb-cloth-2"].Rotated(180), "") // cloth on its south and east sides
	putTile(b, Coord{1, 1}, testCityCap.Rotated(270), "")
	setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})
	play(t, b, 0, -1, testFog)
	assert.Equal(t, map[string]map[BonusType]int{"p1": {BonusWine: 1, BonusCloth: 1}}, tbState(t, b).Goods,
		"a fog tile finished it, with the Swamp Man in it")
}

// The most of each kind scores 10 at the end, a tie gives each player 10,
// and nobody scores for a kind nobody has.
func TestGoodsAtTheEnd(t *testing.T) {
	b := startedWith(t, TradersBuildersExpansionID)
	require.NoError(t, b.saveTradersBuilders(TradersBuildersState{Goods: map[string]map[BonusType]int{
		"p1": {BonusWine: 3, BonusGrain: 1},
		"p2": {BonusWine: 2, BonusGrain: 1},
	}}))
	events := b.EndGame()
	require.Len(t, events, 3)
	for i, want := range []struct{ who, kind string }{{"p1", "goods_wine"}, {"p1", "goods_grain"}, {"p2", "goods_grain"}} {
		assert.Equal(t, want.who, events[i].GetPlayerID())
		assert.Equal(t, want.kind, events[i].GetFeatureType())
		assert.Equal(t, 10, events[i].GetPoints())
	}
	assert.Equal(t, 20, b.Players["p1"].TotalScore)
	assert.Equal(t, 10, b.Players["p2"].TotalScore)
	assert.Equal(t, []string{"p1"}, b.Winners)
}

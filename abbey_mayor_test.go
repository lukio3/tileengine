package tileengine

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAbbeyMayorTiles(t *testing.T) {
	checkTiles(t, AbbeyMayorExpansion(), map[string]string{
		"am-1":         "RRRR monastery: road:N road:E road:S road:W field:NW field:NE field:ES field:SW",
		"am-2":         "CCCC city:NS+shield city:EW field:>0>1 field:>0>1",
		"am-3":         "CCCC city:NESW+two_shields",
		"am-4":         "CCFC city:N+shield city:EW field:>0>1 field:S>0>1",
		"am-5":         "CFFR city:N road:W field:W>0 field:ESW>0",
		"am-6":         "CCRR city:N city:E road:W road:S field:W>0 field:SW>0>1 field:S>1",
		"am-7":         "FFRF road:S field:NESW",
		"am-8":         "FFFC city:W+shield field:N>0 field:E>0 field:S>0",
		"am-9":         "CRRF city:N road:ES field:SW>0 field:E>0 field:ES",
		"am-10":        "CFRR city:N road:SW field:ES>0 field:W>0 field:SW",
		"am-11":        "RCRC city:EW+shield road:NS field:N>0 field:N>0 field:S>0",
		"am-12":        "RFRR road:NSW field:NES field:NW field:SW",
		TownHallTileID: "TTTT townhall:NESW",
	})
	b := gameWith(t, 1, AbbeyMayorExpansionID)
	assert.NotContains(t, b.DrawPile, TownHallTileID)
	assert.Len(t, b.DrawPile, 72+12)
	putTile(b, Coord{}, amTiles["am-3"], "")
	assert.Equal(t, 2, b.countShields(groupAt(t, b, Coord{}, 0)))
}

// What each road that ends on a tile with a city leads to, read tile by tile.
func TestWhereRoadsEnd(t *testing.T) {
	all := StarterCatalog()
	for _, id := range []string{InnsCathedralsExpansionID, TradersBuildersExpansionID, HillsSheepExpansionID, BigTopExpansionID, AbbeyMayorExpansionID, BridgesCastlesExpansionID, PrincessDragonExpansionID, RiverExpansionID, RiverTwoExpansionID, CountKingExpansionID, TowerExpansionID, SiegeExpansionID} {
		e, err := GetExpansion(id)
		require.NoError(t, err)
		for _, tile := range e.Tiles {
			all[tile.ID] = tile
		}
	}
	want := map[string]string{ // each road's zone, and the zones it meets
		"am-5": "1:[0]", "am-6": "2:[0] 3:[1]",
		"bc-bazaar-2": "1:[]", "bc-plain-3": "3:[1]", "bc-plain-4": "1:[0]",
		"bt-circus-6": "2:[]", "bt-circus-7": "2:[]", "bt-circus-8": "2:[3] 3:[2]", "bt-circus-10": "3:[]", "bt-circus-11": "2:[3] 3:[2]",
		"hs-hill-3": "1:[0]", "hs-vineyard-4": "2:[]",
		"ic-inn-4": "1:[0]", "ic-plain-3": "1:[0] 2:[0]", "ic-plain-6": "1:[0]", "ic-plain-8": "1:[0]", "ic-plain-9": "2:[3] 3:[2]",
		"pd-princess-6": "1:[2 3] 2:[1 3] 3:[1 2]",
		"river-07":      "2:[]",
		"tb-cloth-1":    "1:[0] 2:[0]", "tb-cloth-4": "1:[0]", "tb-cloth-5": "2:[0]",
		"tb-grain-2": "1:[0]", "tb-grain-3": "1:[0]", "tb-grain-4": "2:[0]", "tb-grain-6": "1:[0]",
		"tb-plain-1": "1:[2] 2:[1]", "tb-plain-4": "1:[0]",
		"tb-wine-1": "1:[0] 2:[0]", "tb-wine-5": "1:[0]", "tb-wine-6": "1:[0]", "tb-wine-8": "1:[0] 2:[0]", "tb-wine-9": "1:[0]",
		"ck-plain-1": "1:[0] 2:[0]", "ck-plain-2": "1:[0]", "ck-plain-4": "1:[0]", "ck-shrine-3": "2:[]", "river-two-07": "2:[]",
		"sd-16": "1:[2 3] 2:[1 3] 3:[1 2]", "sd-18": "1:[0]", "sd-fort-1": "1:[]",
		"tw-thief-3": "1:[0]", "tw-thief-8": "1:[0]", "tw-thief-11": "1:[0]",
		"tile-L": "1:[2 3] 2:[1 3] 3:[1 2]", "tile-S": "1:[0]", "tile-T": "1:[0]",
	}
	got := map[string]string{}
	for id, tile := range all {
		city, out := false, ""
		for i, z := range tile.Zones {
			city = city || z.Type == FeatureCity
			if z.Type == FeatureRoad && len(z.Edges) == 1 {
				out += fmt.Sprintf(" %d:%v", i, tile.meetsAt(i))
			}
		}
		if city && out != "" {
			got[id] = out[1:]
		}
	}
	assert.Equal(t, want, got)
	assert.Equal(t, []int{2, 3, 4}, amTiles["am-1"].meetsAt(1), "a monastery at a crossroads")
	assert.Empty(t, amTiles["am-7"].meetsAt(0), "a village with one road")
}

func amState(t *testing.T, b *GameBoard) AbbeyMayorState {
	t.Helper()
	s, err := b.AbbeyMayor()
	require.NoError(t, err)
	return s
}

// amCity is a board where p1's mayor and a meeple of p2's share a city, and
// all but the south side of the mayor's tile are surrounded.
func amCity(t *testing.T) (b *GameBoard, mayor *Meeple) {
	t.Helper()
	b = startedWith(t, AbbeyMayorExpansionID)
	putTile(b, Coord{0, 1}, testCityTube, "")
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{1, 0}, testCloister, "")
	putTile(b, Coord{-1, 0}, testCloister, "")
	b.putPiece("p2", OrdinaryMeeple, Coord{0, 1}, 0)
	return b, b.putPiece("p1", Mayor, Coord{0, 0}, 0)
}

// A mayor may join a city, but nobody else may once he is in it. Sharing it
// he counts for nothing; alone he scores.
func TestMayorInACity(t *testing.T) {
	b := startedWith(t, AbbeyMayorExpansionID)
	putTile(b, Coord{0, 0}, testCityCap, "")
	b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 0)
	play(t, b, 0, 1, testCityCap.Rotated(180))
	require.NoError(t, b.PlacePiece("p1", Mayor, Coord{0, 1}, 0))
	events := endTurn(t, b)
	require.Len(t, events, 1)
	assert.Equal(t, "p2", events[0].GetPlayerID())
	assert.Equal(t, 1, b.Players["p1"].Supply[Mayor], "he goes home all the same")

	putTile(b, Coord{4, 0}, testCityCap, "")
	b.putPiece("p1", Mayor, Coord{4, 0}, 0)
	turnFor(b, "p2")
	play(t, b, 4, 1, testCityCap.Rotated(180))
	assert.NotContains(t, b.ValidMeeplePlacements, 0)
	assert.Contains(t, b.ValidPiecePlacements()[Mayor], spot(4, 1, 0))
	events = endTurn(t, b)
	require.Len(t, events, 1)
	assert.Equal(t, []any{"p1", 4}, []any{events[0].GetPlayerID(), events[0].GetPoints()})
}

// Whoever's tile surrounds him, the mayor's owner chooses.
func TestMayorsFavor(t *testing.T) {
	b, mayor := amCity(t)
	b.putPiece("p2", Mayor, Coord{0, 1}, 0)
	turnFor(b, "p2")
	play(t, b, 0, -1, testCloister)
	assert.Equal(t, []Move{
		{PlayerID: "p1", Expansion: AbbeyMayorExpansionID, Kind: MoveMayorHome, Coord: Coord{0, 0}, Meeple: 1},
		{PlayerID: "p1", Expansion: AbbeyMayorExpansionID, Kind: MoveFavor, Coord: Coord{0, 1}, Meeple: 0},
	}, b.ValidMoves(), "not p2's mayor, whose tile isn't surrounded")
	b = reloadBoard(t, b, true)
	mayor = b.Meeples[1]
	_, _, err := b.DoMove(b.ValidMoves()[1])
	require.NoError(t, err)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.False(t, b.Meeples[0].Active)
	assert.False(t, mayor.Active)
	assert.Equal(t, 7, b.Players["p2"].Meeples)
	assert.Equal(t, 6, b.Players["p1"].Meeples)
	last := b.Meeples[len(b.Meeples)-1]
	assert.Equal(t, Meeple{PlayerID: "p1", Type: OrdinaryMeeple, Coord: Coord{0, 1}, Active: true}, *last)

	// With no meeple to put there he just goes home.
	b, mayor = amCity(t)
	b.Players["p1"].Meeples = 0
	play(t, b, 0, -1, testCloister)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.False(t, mayor.Active)

	// Nor is he asked when he is put on a tile that is surrounded already.
	b = startedWith(t, AbbeyMayorExpansionID)
	for _, c := range []Coord{{1, 0}, {0, -1}, {-1, 0}} {
		putTile(b, c, testCloister, "")
	}
	putTile(b, Coord{0, 1}, testCityCap.Rotated(180), "")
	play(t, b, 0, 0, testCityCap)
	require.NoError(t, b.PlacePiece("p1", Mayor, Coord{0, 0}, 0))
	assert.Len(t, endTurn(t, b), 1)
}

// A town hall goes down in place of the rack's tile and sends every mayor
// beside it home at once.
func TestTownHall(t *testing.T) {
	b, mayor := amCity(t)
	putTile(b, Coord{0, 2}, testCityCap.Rotated(180), "")
	b.putPiece("p2", OrdinaryMeeple, Coord{1, 0}, 0)
	b.Turn.Phase = PhasePlace
	rack := b.Players["p1"].TileRack[0].ID
	for _, m := range b.ValidMoves() {
		require.Equal(t, MoveTownHall, m.Kind)
		if m.Coord == (Coord{0, -1}) {
			_, _, err := b.DoMove(m)
			require.NoError(t, err)
			break
		}
	}
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Empty(t, b.ValidMeeplePlacements)
	assert.False(t, mayor.Active, "with no say in it")
	assert.True(t, b.Meeples[0].Active)
	assert.Equal(t, rack, b.Players["p1"].TileRack[0].ID)
	assert.Equal(t, []string{"p1"}, amState(t, b).TownHalls)
	endTurn(t, b)
	b.Turn = Turn{PlayerID: "p1", Phase: PhasePlace}
	assert.Empty(t, b.ValidMoves(), "each player has one")

	// It fills a monastery's square, but earns nothing there.
	for _, c := range []Coord{{1, 1}, {2, 1}, {2, 0}, {2, -1}, {1, -1}} {
		putTile(b, c, testCloister, "")
	}
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, 8, events[0].GetPoints())
	b.putPiece("p1", OrdinaryMeeple, Coord{1, 1}, 0)
	b.EndGame()
	assert.Equal(t, 9-2, b.Players["p1"].TotalScore, "no town hall round this one, but two empty spaces")
}

func TestScarecrow(t *testing.T) {
	setup := func() *GameBoard {
		b := startedWith(t, AbbeyMayorExpansionID)
		for _, c := range []Coord{{0, 0}, {0, 1}, {1, 0}} {
			putTile(b, c, testCloister, "")
		}
		b.putPiece("p2", OrdinaryMeeple, Coord{0, 1}, 1)
		b.putPiece("p1", Scarecrow, Coord{0, 0}, 1)
		return b
	}
	b := setup()
	assert.Equal(t, map[string]int{"p1": 0, "p2": 1}, b.meepleStrength(groupAt(t, b, Coord{0, 0}, 1)))
	play(t, b, -1, 0, testCloister)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase, "a side is open")
	assert.NotContains(t, b.ValidMeeplePlacements, 1)
	endTurn(t, b)
	play(t, b, 0, -1, testCloister)
	assert.Equal(t, []string{MoveLieDown, MoveFarmer, MoveScarecrowHome}, kinds(b))
	assert.Equal(t, "p1", b.ValidMoves()[0].PlayerID)
	doKind(t, b, MoveLieDown)
	b = reloadBoard(t, b, true)
	assert.Equal(t, map[string]int{"p1": 1, "p2": 1}, b.meepleStrength(groupAt(t, b, Coord{0, 0}, 1)))
	b.sendHome(b.Meeples[1])
	assert.Empty(t, amState(t, b).LyingDown)

	b = setup()
	putTile(b, Coord{-1, 0}, testCloister, "")
	play(t, b, 0, -1, testCloister)
	doKind(t, b, MoveFarmer)
	assert.Equal(t, 1, b.Players["p1"].Supply[Scarecrow])
	assert.Equal(t, 6, b.Players["p1"].Meeples)
	assert.Equal(t, map[string]int{"p1": 1, "p2": 1}, b.meepleStrength(groupAt(t, b, Coord{0, 0}, 1)))
}

func TestMessenger(t *testing.T) {
	// A road from a crossroads to a city gate.
	setup := func() *GameBoard {
		b := startedWith(t, AbbeyMayorExpansionID)
		putTile(b, Coord{0, 0}, b.TileCatalog["tile-X"], "")
		b.putPiece("p1", Messenger, Coord{0, 0}, 1)
		b.putPiece("p2", OrdinaryMeeple, Coord{0, 0}, 0)
		play(t, b, 1, 0, amTiles["am-5"])
		return b
	}
	b := setup()
	assert.NotContains(t, b.ValidPiecePlacements(), Messenger, "he is on the board")
	scored, final, err := b.EndTurn()
	require.NoError(t, err)
	assert.Empty(t, final)
	require.Len(t, scored, 1)
	assert.Equal(t, []any{"completed_road", "p1", 2}, []any{scored[0].GetFeatureType(), scored[0].GetPlayerID(), scored[0].GetPoints()})
	assert.Equal(t, 1, b.Players["p1"].Supply[Messenger])
	b = reloadBoard(t, b, true)
	require.Equal(t, []string{MoveMessengerHome, MoveRide, MoveRide, MoveRide, MoveRide}, kinds(b))
	var to []MeepleSpot
	for _, m := range b.ValidMoves()[1:] {
		to = append(to, MeepleSpot{m.Coord, m.ZoneIndex})
	}
	assert.ElementsMatch(t, []MeepleSpot{spot(0, 0, 0), spot(0, 0, 2), spot(0, 0, 3), spot(1, 0, 0)}, to)
	for _, m := range b.ValidMoves() {
		if m.Coord == (Coord{0, 0}) && m.ZoneIndex == 0 && m.Kind == MoveRide {
			_, _, err := b.DoMove(m)
			require.NoError(t, err)
		}
	}
	assert.Equal(t, "p2", b.Turn.PlayerID, "play goes on")
	assert.Equal(t, map[string]int{"p1": 1, "p2": 1}, b.meepleStrength(groupAt(t, b, Coord{0, 0}, 0)), "though p2 was there first")
	assert.Zero(t, amState(t, b))

	b = setup()
	_, _, err = b.EndTurn()
	require.NoError(t, err)
	doKind(t, b, MoveMessengerHome)
	assert.Equal(t, 1, b.Players["p1"].Supply[Messenger])

	// With nowhere to go the turn doesn't wait.
	b = startedWith(t, AbbeyMayorExpansionID)
	putTile(b, Coord{0, 0}, amTiles["am-7"].Rotated(270), "")
	b.putPiece("p1", Messenger, Coord{0, 0}, 0)
	play(t, b, -1, 0, amTiles["am-7"].Rotated(270+180))
	endTurn(t, b)
	assert.Equal(t, "p2", b.Turn.PlayerID)
}

func TestAbbeyMayorWholeGames(t *testing.T) {
	seen := map[string]int{}
	for _, su := range []struct {
		lookahead int
		ids       []string
	}{
		{1, []string{AbbeyMayorExpansionID}},
		{2, []string{AbbeyMayorExpansionID, HillsSheepExpansionID, TradersBuildersExpansionID}},
		{1, []string{RiverExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID, InnsCathedralsExpansionID, TradersBuildersExpansionID, HillsSheepExpansionID, BigTopExpansionID, AbbeyMayorExpansionID}},
	} {
		for seed := int64(1); seed <= soak(8, 150); seed++ {
			b := pdGame(t, seed, su.lookahead, su.ids...)
			playOut(t, b, rand.New(rand.NewSource(seed)), func(b *GameBoard) {
				if b.Turn.Phase == PhaseStep {
					for _, m := range b.ValidMoves() {
						seen[m.Kind]++
					}
				}
				s := amState(t, b)
				for _, i := range s.LyingDown {
					require.True(t, b.Meeples[i].Active)
				}
			})
			require.Len(t, amState(t, b).TownHalls, len(b.Players), "every town hall is down")
		}
	}
	if soak(0, 1) == 1 { // too rare for a few games with random moves
		assert.Positive(t, seen[MoveFavor])
	}
	for _, kind := range []string{MoveLieDown, MoveFarmer, MoveScarecrowHome, MoveRide, MoveMessengerHome} {
		assert.Positive(t, seen[kind], "%s in %v", kind, seen)
	}
}

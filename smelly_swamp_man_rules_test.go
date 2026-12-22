package tileengine

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ssmBoard(t *testing.T) *GameBoard {
	t.Helper()
	return fogBoardWith(t, SmellySwampManExpansionID)
}

// placeAs places a catalog tile for player through the normal turn calls.
func placeAs(t *testing.T, b *GameBoard, player string, c Coord, id string, rot int) {
	t.Helper()
	b.Turn = Turn{PlayerID: player, Phase: PhasePlace}
	rackOf(b, id)
	require.NoError(t, b.PlaceTileByID(player, c, id, rot))
}

func setSwamp(t *testing.T, b *GameBoard, s SwampManState) {
	t.Helper()
	require.NoError(t, b.saveSwampMan(s))
}

func swamp(t *testing.T, b *GameBoard) SwampManState {
	t.Helper()
	s, err := b.SwampMan()
	require.NoError(t, err)
	return s
}

func spot(x, y, zone int) MeepleSpot { return MeepleSpot{Coord: Coord{x, y}, ZoneIndex: zone} }

func TestSwampManEntersWithFirstFogTile(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	placeAs(t, b, "p1", Coord{1, 0}, testFog.ID, 0)

	assert.Equal(t, PhaseSwampMan, b.Turn.Phase)
	assert.Equal(t, []MeepleSpot{spot(0, 0, 0)}, b.ValidSwampManSpots(), "the only open city or road")
	assert.Empty(t, b.ValidMeeplePlacements, "no meeple lists until he is placed")
	_, _, err := b.EndTurn()
	assert.Error(t, err)
	assert.Error(t, b.PlaceSwampMan("p1", spot(0, 0, 1)), "not on a field")
	assert.Error(t, b.PlaceSwampMan("p1", spot(1, 0, 0)), "not on fog")
	assert.Error(t, b.PlaceSwampMan("p2", spot(0, 0, 0)), "only the player whose turn it is")

	require.NoError(t, b.PlaceSwampMan("p1", spot(0, 0, 0)))
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Equal(t, SwampManState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}}, swamp(t, b))
	_, _, err = b.EndTurn()
	assert.NoError(t, err)
}

func TestSwampManWaitsWhenNothingIsOpen(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	placeAs(t, b, "p1", Coord{0, 1}, testFog.ID, 0) // closes the only city
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Equal(t, "p1", swamp(t, b).WaitsFor)

	// The second fog tile, played by someone else, does nothing extra.
	placeAs(t, b, "p2", Coord{1, 0}, testFog.ID, 0)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Equal(t, "p1", swamp(t, b).WaitsFor)

	// p2 opens a road; he still waits for p1.
	placeAs(t, b, "p2", Coord{0, -1}, testRoadStraight.ID, 0)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)

	// p1's next tile: now he comes in.
	placeAs(t, b, "p1", Coord{-1, 0}, testCityCap.ID, 0)
	assert.Equal(t, PhaseSwampMan, b.Turn.Phase)
	require.NoError(t, b.PlaceSwampMan("p1", spot(0, -1, 0)))
	assert.Empty(t, swamp(t, b).WaitsFor)
}

func TestSwampManZeroesCompletedCityAndComesBack(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, 1}, testCityTube, "")
	putTile(b, Coord{5, 5}, testRoadStraight, "") // an open road elsewhere
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p2", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 1}, 0}})
	b.Index = 0
	before := b.Players["p2"].Meeples

	placeAs(t, b, "p1", Coord{0, 2}, testFog.ID, 0) // completes the city
	assert.Empty(t, b.ValidSwampManMoves(), "p1 has no meeple there")
	scored, _, err := b.EndTurn()
	require.NoError(t, err)
	require.Len(t, scored, 1)
	assert.Equal(t, 0, scored[0].GetPoints())
	assert.Equal(t, 0, b.Players["p2"].InGameScore)
	assert.Equal(t, before+1, b.Players["p2"].Meeples, "the meeple still goes home")

	s := swamp(t, b)
	assert.Nil(t, s.At, "he leaves the finished city")
	assert.Equal(t, "p1", s.WaitsFor, "the player who completed it puts him back")
}

func TestSwampManZeroesOpenCityAtGameEnd(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{1, 0}, testCityCap, "")
	b.Meeples = append(b.Meeples,
		&Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true},
		&Meeple{PlayerID: "p2", Coord: Coord{1, 0}, ZoneIndex: 0, Active: true})
	setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})
	b.ScoreIncompleteFeatures()
	assert.Equal(t, 0, b.Players["p1"].TotalScore)
	assert.Equal(t, 1, b.Players["p2"].TotalScore)
}

func TestFigureMayJoinSwampMansCity(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})
	placeAs(t, b, "p1", Coord{0, 1}, testCityTube.ID, 0)
	assert.Contains(t, b.GetValidMeeplePlacementsForPlayer(), 0, "he belongs to nobody, so the city is free")
}

func TestMovingTheSwampMan(t *testing.T) {
	setup := func(t *testing.T, withMeeple bool) *GameBoard {
		b := ssmBoard(t)
		putTile(b, Coord{0, 0}, testCityCap, "")
		putTile(b, Coord{0, 1}, testCityTube, "")
		putTile(b, Coord{5, 5}, testRoadStraight, "")
		if withMeeple {
			b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
		}
		setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 1}, 0}})
		placeAs(t, b, "p1", Coord{5, 6}, testCityCap.ID, 0) // leaves the city open
		return b
	}

	t.Run("with a meeple there", func(t *testing.T) {
		b := setup(t, true)
		moves := b.ValidSwampManMoves()
		assert.NotContains(t, moves, spot(0, 0, 0), "not within the same city")
		assert.Contains(t, moves, spot(5, 5, 0), "to the open road")
		assert.Contains(t, moves, spot(5, 6, 0), "to the new open city")
		assert.NotContains(t, moves, spot(5, 5, 1), "not to a field")
		assert.Error(t, b.MoveSwampMan("p1", spot(0, 0, 0)))
		assert.Error(t, b.MoveSwampMan("p1", spot(5, 5, 1)))
		require.NoError(t, b.MoveSwampMan("p1", spot(5, 5, 0)))
		assert.Equal(t, PhaseScore, b.Turn.Phase, "moving him uses up the meeple step")
		assert.Equal(t, spot(5, 5, 0), *swamp(t, b).At)
		assert.Error(t, b.PlaceMeeple(Coord{5, 6}, 0, "p1"))
	})
	t.Run("without a meeple there", func(t *testing.T) {
		b := setup(t, false)
		assert.Empty(t, b.ValidSwampManMoves())
		assert.Error(t, b.MoveSwampMan("p1", spot(5, 5, 0)))
	})
	t.Run("with no meeples left", func(t *testing.T) {
		b := setup(t, true)
		b.Players["p1"].Meeples = 0
		assert.NoError(t, b.MoveSwampMan("p1", spot(5, 5, 0)), "moving him costs no meeple")
	})
}

// Decision 3: once your tile completes his city, he can't be moved off it.
func TestSwampManCantLeaveCityCompletedThisTurn(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{5, 5}, testRoadStraight, "")
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})
	placeAs(t, b, "p1", Coord{0, 1}, testCityCap.ID, 180)
	assert.Empty(t, b.ValidSwampManMoves())
	assert.Error(t, b.MoveSwampMan("p1", spot(5, 5, 0)))
}

func TestSwampManFollowsMergedCity(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, 2}, testCityCap.Rotated(180), "")
	setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 2}, 0}})
	assert.False(t, b.SwampManInFeature(groupAt(t, b, Coord{0, 0}, 0)))
	putTile(b, Coord{0, 1}, testCityTube, "")
	assert.True(t, b.SwampManInFeature(groupAt(t, b, Coord{0, 0}, 0)), "the two cities are one now")
}

func TestSwampManSavesAndLoadsMidStep(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	placeAs(t, b, "p1", Coord{1, 0}, testFog.ID, 0)
	require.Equal(t, PhaseSwampMan, b.Turn.Phase)

	data, err := json.Marshal(b)
	require.NoError(t, err)
	var loaded GameBoard
	require.NoError(t, json.Unmarshal(data, &loaded))
	loaded.TileCatalog = b.TileCatalog
	loaded.RebuildTileMap()
	assert.Equal(t, b.ValidSwampManSpots(), loaded.ValidSwampManSpots())
	require.NoError(t, loaded.PlaceSwampMan("p1", spot(0, 0, 0)))
	assert.Equal(t, PhaseMeeple, loaded.Turn.Phase)
}

func TestNoSwampManStateWithoutFog(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	placeAs(t, b, "p1", Coord{0, 1}, testCityTube.ID, 0)
	assert.Nil(t, b.ExpansionState, "nothing is saved until a fog tile is played")
}

// With the dragon on too, in either order, his step never overwrites the
// dragon's journey, and comes after it when both fall on one turn.
func TestSwampManWithTheDragon(t *testing.T) {
	for _, order := range [][]string{
		{PrincessDragonExpansionID, SmellySwampManExpansionID},
		{SmellySwampManExpansionID, PrincessDragonExpansionID},
	} {
		var total ssmStats
		for seed := int64(0); seed < 40; seed++ {
			b := ssmGame(t, seed, order...)
			require.NoError(t, b.StartGame())
			st := ssmPlay(t, b, seed)
			total.placedSwampMan += st.placedSwampMan
			total.movedSwampMan += st.movedSwampMan
			total.dragonThenSwampMan += st.dragonThenSwampMan
		}
		assert.Positive(t, total.placedSwampMan, "order %v", order)
		t.Logf("order %v: placed %d, moved %d, placed right after a dragon journey %d", order, total.placedSwampMan, total.movedSwampMan, total.dragonThenSwampMan)
	}
}

func TestSwampManWithTheRiver(t *testing.T) {
	for seed := int64(0); seed < 30; seed++ {
		b := ssmGame(t, seed, RiverExpansionID, SmellySwampManExpansionID)
		require.NoError(t, b.StartGame())
		ssmPlay(t, b, seed)
	}
}

// The spot lists say exactly what PlaceSwampMan and MoveSwampMan accept.
func TestSwampManListsMatchWhatIsAccepted(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, -1}, testRoadStraight, "")
	putTile(b, Coord{1, -1}, testRoadStraight, "")
	placeAs(t, b, "p1", Coord{-1, 0}, testFog.ID, 0)
	valid := b.ValidSwampManSpots()
	for _, placed := range b.Tiles {
		for zi := range placed.Tile.Zones {
			sp := MeepleSpot{placed.Coord, zi}
			c := *b
			c.ExpansionState = cloneState(b.ExpansionState)
			err := c.PlaceSwampMan("p1", sp)
			assert.Equal(t, err == nil, slicesContains(valid, sp), "spot %v", sp)
		}
	}
}

func cloneState(m map[string]json.RawMessage) map[string]json.RawMessage {
	out := make(map[string]json.RawMessage, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func slicesContains(s []MeepleSpot, v MeepleSpot) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// A waiting Swamp Man whose player places a dragon tile comes in after the
// dragon's journey, whichever order the expansions are listed in.
func TestSwampManComesInAfterDragonJourney(t *testing.T) {
	for _, order := range [][]string{
		{PrincessDragonExpansionID, SmellySwampManExpansionID},
		{SmellySwampManExpansionID, PrincessDragonExpansionID},
	} {
		b := pdGame(t, 1, 1, order...)
		for _, c := range grid(-1, 1, -1, 1) {
			placed := PlacedTile{Coord: c, Tile: pdTiles["pd-volcano-4"]}
			b.Tiles = append(b.Tiles, placed)
			b.tileMap[c] = placed
		}
		dragon := Coord{0, 0}
		require.NoError(t, b.savePrincessDragon(PrincessDragonState{Dragon: &dragon}))
		setSwamp(t, b, SwampManState{In: true, WaitsFor: b.Turn.PlayerID})

		placeDragonTile(t, b, Coord{2, 0})
		require.Equal(t, PhaseDragon, b.Turn.Phase, "order %v: the dragon goes first", order)
		for b.Turn.Phase == PhaseDragon {
			s, err := b.PrincessDragon()
			require.NoError(t, err)
			moves := b.ValidDragonMoves()
			require.NotEmpty(t, moves)
			_, err = b.MoveDragon(s.Journey.Mover, moves[0])
			require.NoError(t, err)
		}
		assert.Equal(t, PhaseSwampMan, b.Turn.Phase, "order %v: then the Swamp Man", order)
		spots := b.ValidSwampManSpots()
		require.NotEmpty(t, spots)
		require.NoError(t, b.PlaceSwampMan(b.Turn.PlayerID, spots[0]))
		assert.Equal(t, PhaseMeeple, b.Turn.Phase)
		assert.NotNil(t, b.ValidMeeplePlacements, "order %v: meeple lists worked out after him", order)
	}
}

// GameStateResponse sends the Swamp Man's choices, so a client needn't work
// them out, and leaves them off the board itself and out of other games.
func TestGameStateResponseSendsSwampManChoices(t *testing.T) {
	asJSON := func(b *GameBoard) map[string]any {
		raw, err := json.Marshal(b.GameStateResponse())
		require.NoError(t, err)
		var m map[string]any
		require.NoError(t, json.Unmarshal(raw, &m))
		return m
	}

	// Where to put him, in his own step.
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	placeAs(t, b, "p1", Coord{1, 0}, testFog.ID, 0)
	r := b.GameStateResponse()
	assert.Equal(t, []MeepleSpot{spot(0, 0, 0)}, r.SwampManSpots)
	assert.Nil(t, r.SwampManMoves)
	assert.Contains(t, asJSON(b), "validSwampManSpots")
	assert.Nil(t, b.SwampManSpots, "kept off the board itself")
	assert.Equal(t, r.SwampManSpots, r.GameStateResponse().SwampManSpots, "a response of a response keeps them")

	// Where to move him, in the meeple step.
	b = ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, 1}, testCityTube, "")
	putTile(b, Coord{5, 5}, testRoadStraight, "")
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 1}, 0}})
	placeAs(t, b, "p1", Coord{5, 6}, testCityCap.ID, 0)
	r = b.GameStateResponse()
	assert.Equal(t, b.ValidSwampManMoves(), r.SwampManMoves)
	assert.Contains(t, r.SwampManMoves, spot(5, 5, 0))
	assert.Nil(t, r.SwampManSpots)
	assert.Contains(t, asJSON(b), "validSwampManMoves")

	// A game without the expansion sends none of it.
	m := asJSON(pdGame(t, 1, 1))
	assert.NotContains(t, m, "validSwampManSpots")
	assert.NotContains(t, m, "validSwampManMoves")
}

// He can't be moved straight back to the city or road he just left, though
// he can return later.
func TestSwampManCantGoStraightBack(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")        // city A
	putTile(b, Coord{5, 5}, testRoadStraight, "")   // road R
	putTile(b, Coord{9, 9}, testCityCap, "")        // city C
	putTile(b, Coord{20, 20}, testRoadStraight, "") // somewhere for tiles to go
	b.Meeples = append(b.Meeples,
		&Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true},
		&Meeple{PlayerID: "p2", Coord: Coord{5, 5}, ZoneIndex: 0, Active: true},
		&Meeple{PlayerID: "p1", Coord: Coord{9, 9}, ZoneIndex: 0, Active: true})
	setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})

	placeAs(t, b, "p1", Coord{21, 20}, testRoadStraight.ID, 0)
	require.NoError(t, b.MoveSwampMan("p1", spot(5, 5, 0)), "A to R")

	placeAs(t, b, "p2", Coord{22, 20}, testRoadStraight.ID, 0)
	moves := b.ValidSwampManMoves()
	assert.NotContains(t, moves, spot(0, 0, 0), "not straight back to A")
	assert.Contains(t, moves, spot(9, 9, 0))
	assert.Error(t, b.MoveSwampMan("p2", spot(0, 0, 0)))
	require.NoError(t, b.MoveSwampMan("p2", spot(9, 9, 0)), "R to C")

	placeAs(t, b, "p1", Coord{23, 20}, testRoadStraight.ID, 0)
	moves = b.ValidSwampManMoves()
	assert.NotContains(t, moves, spot(5, 5, 0), "not straight back to R")
	assert.Contains(t, moves, spot(0, 0, 0), "A is allowed again")

	// Put on the board afresh, he may go anywhere open.
	setSwamp(t, b, SwampManState{In: true, WaitsFor: "p1"})
	placeAs(t, b, "p1", Coord{24, 20}, testRoadStraight.ID, 0)
	require.Equal(t, PhaseSwampMan, b.Turn.Phase)
	require.NoError(t, b.PlaceSwampMan("p1", spot(5, 5, 0)))
	assert.Nil(t, swamp(t, b).CameFrom)
}

// A server can pass the turn of a player who is away in the Swamp Man's step.
func TestAutoPlaceSwampMan(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, -1}, testRoadStraight, "")
	_, err := b.AutoPlaceSwampMan()
	assert.Error(t, err, "not in his step")
	assert.Nil(t, swamp(t, b).At)

	placeAs(t, b, "p1", Coord{1, 0}, testFog.ID, 0)
	require.Equal(t, PhaseSwampMan, b.Turn.Phase)
	_, _, err = b.EndTurn()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Swamp Man")
	assert.NotContains(t, err.Error(), "place a tile first")

	want := b.ValidSwampManSpots()[0]
	got, err := b.AutoPlaceSwampMan()
	require.NoError(t, err)
	assert.Equal(t, want, got)
	assert.Equal(t, want, *swamp(t, b).At)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	_, _, err = b.EndTurn()
	assert.NoError(t, err, "the turn can pass now")

	b.State = GameStateFinished
	_, err = b.AutoPlaceSwampMan()
	assert.Error(t, err)
}

// SwampManInFeature still explains a 0 once EndTurn has scored the feature
// and he has left it, after a save and reload too, until he is put back.
func TestSwampManInFeatureAfterEndTurn(t *testing.T) {
	b := ssmBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{5, 5}, testRoadStraight, "")
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p2", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})
	b.Players["p2"].TileRack = []Tile{testCityCap} // the game goes on

	placeAs(t, b, "p1", Coord{0, 1}, testCityCap.ID, 180) // finishes the city
	scored, _, err := b.EndTurn()
	require.NoError(t, err)
	require.Len(t, scored, 1)
	require.Equal(t, 0, scored[0].GetPoints())
	require.Nil(t, swamp(t, b).At, "he has left")

	scoredGroup := &FeatureGroup{Type: FeatureCity, Zones: scored[0].GetFeatureZones()}
	road := groupAt(t, b, Coord{5, 5}, 0)
	assert.True(t, b.SwampManInFeature(scoredGroup))
	assert.False(t, b.SwampManInFeature(road))

	data, err := json.Marshal(b)
	require.NoError(t, err)
	var loaded GameBoard
	require.NoError(t, json.Unmarshal(data, &loaded))
	loaded.TileCatalog = b.TileCatalog
	loaded.RebuildTileMap()
	assert.True(t, loaded.SwampManInFeature(scoredGroup), "saved with the game")

	placeAs(t, b, "p1", Coord{6, 5}, testRoadStraight.ID, 0)
	require.Equal(t, PhaseSwampMan, b.Turn.Phase)
	require.NoError(t, b.PlaceSwampMan("p1", spot(5, 5, 0)))
	assert.False(t, b.SwampManInFeature(scoredGroup))
	assert.True(t, b.SwampManInFeature(road))
	assert.Nil(t, swamp(t, b).LeftFrom)
}

// Another expansion's MeepleStep rule runs once he is placed, whichever
// order the expansions are listed in. One listed first has already run once,
// before his step.
func TestOtherMeepleStepsRunAfterSwampMan(t *testing.T) {
	for _, tc := range []struct {
		order         []string
		before, after int
	}{
		{[]string{SmellySwampManExpansionID, "test-meeple-step"}, 0, 1},
		{[]string{"test-meeple-step", SmellySwampManExpansionID}, 1, 2},
	} {
		b := fogBoardWith(t, tc.order...)
		putTile(b, Coord{0, 0}, testCityCap, "")
		placeAs(t, b, "p1", Coord{1, 0}, testFog.ID, 0)
		require.Equal(t, PhaseSwampMan, b.Turn.Phase)
		assert.Len(t, hookLines(t, b, "test-meeple-step"), tc.before, "order %v", tc.order)

		require.NoError(t, b.PlaceSwampMan("p1", spot(0, 0, 0)))
		assert.Equal(t, PhaseMeeple, b.Turn.Phase, "order %v", tc.order)
		assert.Len(t, hookLines(t, b, "test-meeple-step"), tc.after, "order %v", tc.order)
	}
}

// The player who finished his city puts him back even when the next player
// was skipped for having no tile left: he doesn't wait for the skipped one.
func TestSwampManWaitsForWhoeverFinishedHisCity(t *testing.T) {
	b := ssmBoard(t)
	b.Players["p3"] = &Player{ID: "p3", Name: "Cleo", Meeples: 7}
	b.Order = append(b.Order, "p3")
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{5, 5}, testRoadStraight, "")
	setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})
	b.DrawPile = nil
	b.Players["p3"].TileRack = []Tile{testRoadStraight}
	b.Index = 0
	placeAs(t, b, "p1", Coord{0, 1}, testFog.ID, 0) // finishes the city; p2 has no tile

	_, _, err := b.EndTurn()
	require.NoError(t, err)
	assert.Equal(t, "p3", b.Turn.PlayerID)
	assert.Equal(t, "p1", swamp(t, b).WaitsFor)
}

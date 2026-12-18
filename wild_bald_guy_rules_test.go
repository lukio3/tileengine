package tileengine

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func wbgBoard(t *testing.T) *GameBoard {
	t.Helper()
	return fogBoardWith(t, WildBaldGuyExpansionID)
}

// placeAs places a catalog tile for player through the normal turn calls.
func placeAs(t *testing.T, b *GameBoard, player string, c Coord, id string, rot int) {
	t.Helper()
	b.Turn = Turn{PlayerID: player, Phase: PhasePlace}
	rackOf(b, id)
	require.NoError(t, b.PlaceTileByID(player, c, id, rot))
}

func setBald(t *testing.T, b *GameBoard, s BaldGuyState) {
	t.Helper()
	require.NoError(t, b.saveBaldGuy(s))
}

func bald(t *testing.T, b *GameBoard) BaldGuyState {
	t.Helper()
	s, err := b.BaldGuy()
	require.NoError(t, err)
	return s
}

func spot(x, y, zone int) MeepleSpot { return MeepleSpot{Coord: Coord{x, y}, ZoneIndex: zone} }

func TestBaldGuyEntersWithFirstFogTile(t *testing.T) {
	b := wbgBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	placeAs(t, b, "p1", Coord{1, 0}, testFog.ID, 0)

	assert.Equal(t, PhaseBaldGuy, b.Turn.Phase)
	assert.Equal(t, []MeepleSpot{spot(0, 0, 0)}, b.ValidBaldGuySpots(), "the only open city or road")
	assert.Empty(t, b.ValidMeeplePlacements, "no meeple lists until he is placed")
	_, _, err := b.EndTurn()
	assert.Error(t, err)
	assert.Error(t, b.PlaceBaldGuy("p1", spot(0, 0, 1)), "not on a field")
	assert.Error(t, b.PlaceBaldGuy("p1", spot(1, 0, 0)), "not on fog")
	assert.Error(t, b.PlaceBaldGuy("p2", spot(0, 0, 0)), "only the player whose turn it is")

	require.NoError(t, b.PlaceBaldGuy("p1", spot(0, 0, 0)))
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Equal(t, BaldGuyState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}}, bald(t, b))
	_, _, err = b.EndTurn()
	assert.NoError(t, err)
}

func TestBaldGuyWaitsWhenNothingIsOpen(t *testing.T) {
	b := wbgBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	placeAs(t, b, "p1", Coord{0, 1}, testFog.ID, 0) // closes the only city
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Equal(t, "p1", bald(t, b).WaitsFor)

	// The second fog tile, played by someone else, does nothing extra.
	placeAs(t, b, "p2", Coord{1, 0}, testFog.ID, 0)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Equal(t, "p1", bald(t, b).WaitsFor)

	// p2 opens a road; he still waits for p1.
	placeAs(t, b, "p2", Coord{0, -1}, testRoadStraight.ID, 0)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)

	// p1's next tile: now he comes in.
	placeAs(t, b, "p1", Coord{-1, 0}, testCityCap.ID, 0)
	assert.Equal(t, PhaseBaldGuy, b.Turn.Phase)
	require.NoError(t, b.PlaceBaldGuy("p1", spot(0, -1, 0)))
	assert.Empty(t, bald(t, b).WaitsFor)
}

func TestBaldGuyZeroesCompletedCityAndComesBack(t *testing.T) {
	b := wbgBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, 1}, testCityTube, "")
	putTile(b, Coord{5, 5}, testRoadStraight, "") // an open road elsewhere
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p2", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	setBald(t, b, BaldGuyState{In: true, At: &MeepleSpot{Coord{0, 1}, 0}})
	b.Index = 0
	before := b.Players["p2"].Meeples

	placeAs(t, b, "p1", Coord{0, 2}, testFog.ID, 0) // completes the city
	assert.Empty(t, b.ValidBaldGuyMoves(), "p1 has no meeple there")
	scored, _, err := b.EndTurn()
	require.NoError(t, err)
	require.Len(t, scored, 1)
	assert.Equal(t, 0, scored[0].GetPoints())
	assert.Equal(t, 0, b.Players["p2"].InGameScore)
	assert.Equal(t, before+1, b.Players["p2"].Meeples, "the meeple still goes home")

	s := bald(t, b)
	assert.Nil(t, s.At, "he leaves the finished city")
	assert.Equal(t, "p1", s.WaitsFor, "the player who completed it puts him back")
}

func TestBaldGuyZeroesOpenCityAtGameEnd(t *testing.T) {
	b := wbgBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{1, 0}, testCityCap, "")
	b.Meeples = append(b.Meeples,
		&Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true},
		&Meeple{PlayerID: "p2", Coord: Coord{1, 0}, ZoneIndex: 0, Active: true})
	setBald(t, b, BaldGuyState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})
	b.ScoreIncompleteFeatures()
	assert.Equal(t, 0, b.Players["p1"].TotalScore)
	assert.Equal(t, 1, b.Players["p2"].TotalScore)
}

func TestFigureMayJoinBaldGuysCity(t *testing.T) {
	b := wbgBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	setBald(t, b, BaldGuyState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})
	placeAs(t, b, "p1", Coord{0, 1}, testCityTube.ID, 0)
	assert.Contains(t, b.GetValidMeeplePlacementsForPlayer(), 0, "he belongs to nobody, so the city is free")
}

func TestMovingTheBaldGuy(t *testing.T) {
	setup := func(t *testing.T, withMeeple bool) *GameBoard {
		b := wbgBoard(t)
		putTile(b, Coord{0, 0}, testCityCap, "")
		putTile(b, Coord{0, 1}, testCityTube, "")
		putTile(b, Coord{5, 5}, testRoadStraight, "")
		if withMeeple {
			b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
		}
		setBald(t, b, BaldGuyState{In: true, At: &MeepleSpot{Coord{0, 1}, 0}})
		placeAs(t, b, "p1", Coord{5, 6}, testCityCap.ID, 0) // leaves the city open
		return b
	}

	t.Run("with a meeple there", func(t *testing.T) {
		b := setup(t, true)
		moves := b.ValidBaldGuyMoves()
		assert.NotContains(t, moves, spot(0, 0, 0), "not within the same city")
		assert.Contains(t, moves, spot(5, 5, 0), "to the open road")
		assert.Contains(t, moves, spot(5, 6, 0), "to the new open city")
		assert.NotContains(t, moves, spot(5, 5, 1), "not to a field")
		assert.Error(t, b.MoveBaldGuy("p1", spot(0, 0, 0)))
		assert.Error(t, b.MoveBaldGuy("p1", spot(5, 5, 1)))
		require.NoError(t, b.MoveBaldGuy("p1", spot(5, 5, 0)))
		assert.Equal(t, PhaseScore, b.Turn.Phase, "moving him uses up the meeple step")
		assert.Equal(t, spot(5, 5, 0), *bald(t, b).At)
		assert.Error(t, b.PlaceMeeple(Coord{5, 6}, 0, "p1"))
	})
	t.Run("without a meeple there", func(t *testing.T) {
		b := setup(t, false)
		assert.Empty(t, b.ValidBaldGuyMoves())
		assert.Error(t, b.MoveBaldGuy("p1", spot(5, 5, 0)))
	})
	t.Run("with no meeples left", func(t *testing.T) {
		b := setup(t, true)
		b.Players["p1"].Meeples = 0
		assert.NoError(t, b.MoveBaldGuy("p1", spot(5, 5, 0)), "moving him costs no meeple")
	})
}

// Decision 3: once your tile completes his city, he can't be moved off it.
func TestBaldGuyCantLeaveCityCompletedThisTurn(t *testing.T) {
	b := wbgBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{5, 5}, testRoadStraight, "")
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	setBald(t, b, BaldGuyState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})
	placeAs(t, b, "p1", Coord{0, 1}, testCityCap.ID, 180)
	assert.Empty(t, b.ValidBaldGuyMoves())
	assert.Error(t, b.MoveBaldGuy("p1", spot(5, 5, 0)))
}

func TestBaldGuyFollowsMergedCity(t *testing.T) {
	b := wbgBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, 2}, testCityCap.Rotated(180), "")
	setBald(t, b, BaldGuyState{In: true, At: &MeepleSpot{Coord{0, 2}, 0}})
	assert.False(t, b.BaldGuyInFeature(groupAt(t, b, Coord{0, 0}, 0)))
	putTile(b, Coord{0, 1}, testCityTube, "")
	assert.True(t, b.BaldGuyInFeature(groupAt(t, b, Coord{0, 0}, 0)), "the two cities are one now")
}

func TestBaldGuySavesAndLoadsMidStep(t *testing.T) {
	b := wbgBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	placeAs(t, b, "p1", Coord{1, 0}, testFog.ID, 0)
	require.Equal(t, PhaseBaldGuy, b.Turn.Phase)

	data, err := json.Marshal(b)
	require.NoError(t, err)
	var loaded GameBoard
	require.NoError(t, json.Unmarshal(data, &loaded))
	loaded.TileCatalog = b.TileCatalog
	loaded.RebuildTileMap()
	assert.Equal(t, b.ValidBaldGuySpots(), loaded.ValidBaldGuySpots())
	require.NoError(t, loaded.PlaceBaldGuy("p1", spot(0, 0, 0)))
	assert.Equal(t, PhaseMeeple, loaded.Turn.Phase)
}

func TestNoBaldGuyStateWithoutFog(t *testing.T) {
	b := wbgBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	placeAs(t, b, "p1", Coord{0, 1}, testCityTube.ID, 0)
	assert.Nil(t, b.ExpansionState, "nothing is saved until a fog tile is played")
}

// With the dragon on too, in either order, his step never overwrites the
// dragon's journey, and comes after it when both fall on one turn.
func TestBaldGuyWithTheDragon(t *testing.T) {
	for _, order := range [][]string{
		{PrincessDragonExpansionID, WildBaldGuyExpansionID},
		{WildBaldGuyExpansionID, PrincessDragonExpansionID},
	} {
		var total wbgStats
		for seed := int64(0); seed < 40; seed++ {
			b := wbgGame(t, seed, order...)
			require.NoError(t, b.StartGame())
			st := wbgPlay(t, b, seed)
			total.placedBald += st.placedBald
			total.movedBald += st.movedBald
			total.dragonThenBald += st.dragonThenBald
		}
		assert.Positive(t, total.placedBald, "order %v", order)
		t.Logf("order %v: placed %d, moved %d, placed right after a dragon journey %d", order, total.placedBald, total.movedBald, total.dragonThenBald)
	}
}

func TestBaldGuyWithTheRiver(t *testing.T) {
	for seed := int64(0); seed < 30; seed++ {
		b := wbgGame(t, seed, RiverExpansionID, WildBaldGuyExpansionID)
		require.NoError(t, b.StartGame())
		wbgPlay(t, b, seed)
	}
}

// The spot lists say exactly what PlaceBaldGuy and MoveBaldGuy accept.
func TestBaldGuyListsMatchWhatIsAccepted(t *testing.T) {
	b := wbgBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, -1}, testRoadStraight, "")
	putTile(b, Coord{1, -1}, testRoadStraight, "")
	placeAs(t, b, "p1", Coord{-1, 0}, testFog.ID, 0)
	valid := b.ValidBaldGuySpots()
	for _, placed := range b.Tiles {
		for zi := range placed.Tile.Zones {
			sp := MeepleSpot{placed.Coord, zi}
			c := *b
			c.ExpansionState = cloneState(b.ExpansionState)
			err := c.PlaceBaldGuy("p1", sp)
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

// A waiting Bald Guy whose player places a dragon tile comes in after the
// dragon's journey, whichever order the expansions are listed in.
func TestBaldGuyComesInAfterDragonJourney(t *testing.T) {
	for _, order := range [][]string{
		{PrincessDragonExpansionID, WildBaldGuyExpansionID},
		{WildBaldGuyExpansionID, PrincessDragonExpansionID},
	} {
		b := pdGame(t, 1, 1, order...)
		for _, c := range grid(-1, 1, -1, 1) {
			placed := PlacedTile{Coord: c, Tile: pdTiles["pd-volcano-4"]}
			b.Tiles = append(b.Tiles, placed)
			b.tileMap[c] = placed
		}
		dragon := Coord{0, 0}
		require.NoError(t, b.savePrincessDragon(PrincessDragonState{Dragon: &dragon}))
		setBald(t, b, BaldGuyState{In: true, WaitsFor: b.Turn.PlayerID})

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
		assert.Equal(t, PhaseBaldGuy, b.Turn.Phase, "order %v: then the Bald Guy", order)
		spots := b.ValidBaldGuySpots()
		require.NotEmpty(t, spots)
		require.NoError(t, b.PlaceBaldGuy(b.Turn.PlayerID, spots[0]))
		assert.Equal(t, PhaseMeeple, b.Turn.Phase)
		assert.NotNil(t, b.ValidMeeplePlacements, "order %v: meeple lists worked out after him", order)
	}
}

// He can't be moved straight back to the city or road he just left, though
// he can return later.
func TestBaldGuyCantGoStraightBack(t *testing.T) {
	b := wbgBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")        // city A
	putTile(b, Coord{5, 5}, testRoadStraight, "")   // road R
	putTile(b, Coord{9, 9}, testCityCap, "")        // city C
	putTile(b, Coord{20, 20}, testRoadStraight, "") // somewhere for tiles to go
	b.Meeples = append(b.Meeples,
		&Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true},
		&Meeple{PlayerID: "p2", Coord: Coord{5, 5}, ZoneIndex: 0, Active: true},
		&Meeple{PlayerID: "p1", Coord: Coord{9, 9}, ZoneIndex: 0, Active: true})
	setBald(t, b, BaldGuyState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})

	placeAs(t, b, "p1", Coord{21, 20}, testRoadStraight.ID, 0)
	require.NoError(t, b.MoveBaldGuy("p1", spot(5, 5, 0)), "A to R")

	placeAs(t, b, "p2", Coord{22, 20}, testRoadStraight.ID, 0)
	moves := b.ValidBaldGuyMoves()
	assert.NotContains(t, moves, spot(0, 0, 0), "not straight back to A")
	assert.Contains(t, moves, spot(9, 9, 0))
	assert.Error(t, b.MoveBaldGuy("p2", spot(0, 0, 0)))
	require.NoError(t, b.MoveBaldGuy("p2", spot(9, 9, 0)), "R to C")

	placeAs(t, b, "p1", Coord{23, 20}, testRoadStraight.ID, 0)
	moves = b.ValidBaldGuyMoves()
	assert.NotContains(t, moves, spot(5, 5, 0), "not straight back to R")
	assert.Contains(t, moves, spot(0, 0, 0), "A is allowed again")

	// Put on the board afresh, he may go anywhere open.
	setBald(t, b, BaldGuyState{In: true, WaitsFor: "p1"})
	placeAs(t, b, "p1", Coord{24, 20}, testRoadStraight.ID, 0)
	require.Equal(t, PhaseBaldGuy, b.Turn.Phase)
	require.NoError(t, b.PlaceBaldGuy("p1", spot(5, 5, 0)))
	assert.Nil(t, bald(t, b).CameFrom)
}

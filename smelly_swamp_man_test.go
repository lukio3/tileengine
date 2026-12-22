package tileengine

import (
	"encoding/json"
	"math/rand"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ssmGame(t *testing.T, seed int64, ids ...string) *GameBoard {
	t.Helper()
	if len(ids) == 0 {
		ids = []string{SmellySwampManExpansionID}
	}
	return gameWith(t, seed, ids...)
}

func TestSmellySwampManRegistersTwoFogTiles(t *testing.T) {
	e, err := GetExpansion(SmellySwampManExpansionID)
	require.NoError(t, err)
	assert.Equal(t, SmellySwampManVersion, e.Version)
	require.Len(t, e.Tiles, 1)
	assert.Equal(t, 2, e.Tiles[SmellySwampManFogTileID].Count)

	b := ssmGame(t, 1)
	fog := 0
	for _, k := range b.DrawPile {
		if k == SmellySwampManFogTileID {
			fog++
		}
	}
	assert.Equal(t, 2, fog)
}

func TestSmellySwampManGameRepeats(t *testing.T) {
	play := func() ([]PlacedTile, map[string]json.RawMessage) {
		b := ssmGame(t, 21)
		require.NoError(t, b.StartGame())
		ssmPlay(t, b, 21)
		return b.Tiles, b.ExpansionState
	}
	tiles1, state1 := play()
	tiles2, state2 := play()
	assert.Equal(t, tiles1, tiles2)
	assert.Equal(t, state1, state2)
}

func TestFogMonasteryPoints(t *testing.T) {
	b := fogBoardWith(t, SmellySwampManExpansionID)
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

	open := fogBoardWith(t, SmellySwampManExpansionID)
	putTile(open, Coord{0, 0}, testCloister, "")
	putTile(open, Coord{1, 0}, testFog, "")
	putTile(open, Coord{-1, 0}, testCityCap, "")
	open.Meeples = append(open.Meeples, &Meeple{PlayerID: "p2", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	open.ScoreIncompleteFeatures()
	assert.Equal(t, 2, open.Players["p2"].TotalScore, "the monastery and the city tile; not the fog")
}

// ssmStats counts what the random games did, so tests can check that each
// rule was actually reached.
type ssmStats struct {
	games, entered, placedSwampMan, movedSwampMan, dragonThenSwampMan, zeroed, pieces int
}

// ssmPlay plays a game to the end with random choices: every step of the
// River, the dragon and the Swamp Man as they come, a big meeple one time in
// four that it can go down, a meeple half the time, and a Swamp Man move a
// third of the time it is allowed. After every action it checks the Swamp
// Man's rules.
func ssmPlay(t *testing.T, b *GameBoard, seed int64) ssmStats {
	t.Helper()
	var st ssmStats
	st.games = 1
	mv := rand.New(rand.NewSource(seed))
	afterDragon := false
	for steps := 0; b.State == GameStatePlaying; steps++ {
		require.Less(t, steps, 3000, "the game must end")
		pid := b.Turn.PlayerID
		switch b.Turn.Phase {
		case PhaseDragon:
			s, err := b.PrincessDragon()
			require.NoError(t, err)
			require.NotNil(t, s.Journey)
			moves := b.ValidDragonMoves()
			require.NotEmpty(t, moves)
			_, err = b.MoveDragon(s.Journey.Mover, moves[mv.Intn(len(moves))])
			require.NoError(t, err)
			afterDragon = true
			continue
		case PhaseSwampMan:
			spots := b.ValidSwampManSpots()
			require.NotEmpty(t, spots, "the Swamp Man's step always has somewhere to go")
			_, _, err := b.EndTurn()
			require.Error(t, err, "the turn can't end before he is placed")
			require.NoError(t, b.PlaceSwampMan(pid, spots[mv.Intn(len(spots))]))
			st.placedSwampMan++
			if afterDragon {
				st.dragonThenSwampMan++
			}
		case PhasePlace:
			afterDragon = false
			held := heldTile(b)
			opts := b.GetValidPlacementsForPlayer()[held.ID]
			if len(opts) == 0 {
				require.NotEqual(t, SmellySwampManFogTileID, held.ID, "a fog tile always fits")
				_, _, err := b.DiscardUnplayableTile(pid, held.ID)
				require.NoError(t, err)
				continue
			}
			o := opts[mv.Intn(len(opts))]
			require.NoError(t, b.PlaceTileByID(pid, o.Coord, held.ID, o.Rotations[mv.Intn(len(o.Rotations))]))
		case PhaseMeeple:
			if moves := b.ValidSwampManMoves(); len(moves) > 0 && mv.Intn(3) == 0 {
				require.NoError(t, b.MoveSwampMan(pid, moves[mv.Intn(len(moves))]))
				st.movedSwampMan++
			} else if big := b.ValidPiecePlacements()[BigMeeple]; len(big) > 0 && mv.Intn(4) == 0 {
				sp := big[mv.Intn(len(big))]
				require.NoError(t, b.PlacePiece(pid, BigMeeple, sp.Coord, sp.ZoneIndex))
				st.pieces++
			} else if spots := b.GetValidMeepleSpotsForPlayer(); len(spots) > 0 && mv.Intn(2) == 0 {
				sp := spots[mv.Intn(len(spots))]
				require.NoError(t, b.PlaceMeeple(sp.Coord, sp.ZoneIndex, pid))
			} else {
				scored, _, err := b.EndTurn()
				require.NoError(t, err)
				st.zeroed += zeroEvents(scored)
			}
		case PhaseScore:
			scored, _, err := b.EndTurn()
			require.NoError(t, err)
			st.zeroed += zeroEvents(scored)
		default:
			t.Fatalf("unexpected phase %s", b.Turn.Phase)
		}
		checkSwampMan(t, b)
	}
	s, err := b.SwampMan()
	require.NoError(t, err)
	if s.In {
		st.entered = 1
	}
	return st
}

func zeroEvents(events []ScoringEvent) int {
	n := 0
	for _, e := range events {
		if e.GetPoints() == 0 && (e.GetFeatureType() == "completed_city" || e.GetFeatureType() == "completed_road") {
			n++
		}
	}
	return n
}

// checkSwampMan checks the Swamp Man's standing rules.
func checkSwampMan(t *testing.T, b *GameBoard) {
	t.Helper()
	s, err := b.SwampMan()
	require.NoError(t, err)
	if s.At != nil {
		placed, ok := b.TileAt(s.At.Coord)
		require.True(t, ok, "he stands on a placed tile")
		typ := placed.Tile.Zones[s.At.ZoneIndex].Type
		require.True(t, typ == FeatureCity || typ == FeatureRoad, "he only stands in cities and roads, not %s", typ)
		require.Empty(t, s.WaitsFor, "he can't be on the board and waiting")
		require.True(t, s.In)
	}
	for _, m := range b.Meeples {
		require.NotEqual(t, "swampman", m.Type, "he is never one of the players' meeples")
	}
	for _, sp := range b.ValidSwampManSpots() {
		g := b.featureAtSpot(sp)
		require.NotNil(t, g)
		require.False(t, b.isFeatureFinished(g))
	}
}

// Random games with the fog tiles and the Swamp Man end cleanly.
func TestSmellySwampManGamesEnd(t *testing.T) {
	var total ssmStats
	for seed := int64(0); seed < 60; seed++ {
		b := ssmGame(t, seed)
		require.NoError(t, b.StartGame())
		st := ssmPlay(t, b, seed)
		total.games += st.games
		total.entered += st.entered
		total.placedSwampMan += st.placedSwampMan
		total.movedSwampMan += st.movedSwampMan
		total.zeroed += st.zeroed
	}
	assert.Equal(t, total.games, total.entered, "both fog tiles come out in every game")
	assert.Positive(t, total.placedSwampMan)
	assert.Positive(t, total.movedSwampMan)
	// A city or road zeroed by him with a meeple in it is rare in random
	// games, so the scripted tests check that rule instead.
}

// Every mix of the built-in expansions plays to the end with every meeple,
// the big ones included, accounted for and no score below zero.
func TestEveryExpansionMix(t *testing.T) {
	all := []string{RiverExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID, InnsCathedralsExpansionID}
	big := 0
	for mask := 1; mask < 1<<len(all); mask++ {
		var ids []string
		for i, id := range all {
			if mask&(1<<i) != 0 {
				ids = append(ids, id)
			}
		}
		for seed := int64(0); seed < 15; seed++ {
			b := gameWith(t, seed, ids...)
			require.NoError(t, b.StartGame())
			st := ssmPlay(t, b, seed)
			checkPieces(t, b)
			for _, p := range b.Players {
				assert.GreaterOrEqual(t, p.TotalScore, 0)
			}
			if slices.Contains(ids, InnsCathedralsExpansionID) {
				big += st.pieces
			} else {
				assert.Zero(t, st.pieces, "%v seed %d", ids, seed)
			}
		}
	}
	assert.Positive(t, big, "big meeples go down")
}

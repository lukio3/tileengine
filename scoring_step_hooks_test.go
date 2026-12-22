package tileengine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	// Doubles what cities score, during play and at the end.
	RegisterExpansion(&Expansion{ID: "test-double-city", Version: 1,
		Tiles: map[string]Tile{"double-city": testExtraTile("double-city")},
		Rules: ExpansionRules{FeaturePoints: func(gb *GameBoard, g *FeatureGroup, final bool, points int) int {
			if g.Type == FeatureCity {
				return points * 2
			}
			return points
		}},
	})
	// Takes away all the points of cities, during play and at the end.
	RegisterExpansion(&Expansion{ID: "test-zero-city", Version: 1,
		Tiles: map[string]Tile{"zero-city": testExtraTile("zero-city")},
		Rules: ExpansionRules{FeaturePoints: func(gb *GameBoard, g *FeatureGroup, final bool, points int) int {
			if g.Type == FeatureCity {
				return 0
			}
			return points
		}},
	})
	// Counts each meeple step it is told about.
	RegisterExpansion(&Expansion{ID: "test-meeple-step", Version: 1,
		Tiles: map[string]Tile{"meeple-step": testExtraTile("meeple-step")},
		Rules: ExpansionRules{MeepleStep: func(gb *GameBoard) {
			hookLog(gb, "test-meeple-step", string(gb.Turn.Phase))
		}},
	})
	// Gives every turn a step of its own before the meeple step.
	RegisterExpansion(&Expansion{ID: "test-meeple-step-detour", Version: 1,
		Tiles: map[string]Tile{"detour": testExtraTile("detour")},
		Rules: ExpansionRules{MeepleStep: func(gb *GameBoard) {
			gb.Turn.Phase = "test-detour"
		}},
	})
}

// fogBoardWith is fogBoard with expansions switched on, for their rules only.
func fogBoardWith(t *testing.T, ids ...string) *GameBoard {
	t.Helper()
	b := fogBoard(t)
	for _, id := range ids {
		e, err := GetExpansion(id)
		require.NoError(t, err)
		b.Config.Expansions = append(b.Config.Expansions, e.Ref())
	}
	return b
}

func TestFeaturePointsChangesCompletedScore(t *testing.T) {
	b := fogBoardWith(t, "test-double-city")
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, 1}, testCityCap.Rotated(180), "")
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, 8, events[0].GetPoints(), "4 points doubled")
	assert.Equal(t, 8, b.Players["p1"].InGameScore)
}

func TestFeaturePointsChangesFinalScore(t *testing.T) {
	b := fogBoardWith(t, "test-double-city")
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{1, 0}, testRoadStraight.Rotated(90), "")
	b.Meeples = append(b.Meeples,
		&Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true},
		&Meeple{PlayerID: "p2", Coord: Coord{1, 0}, ZoneIndex: 0, Active: true})
	b.ScoreIncompleteFeatures()
	assert.Equal(t, 2, b.Players["p1"].TotalScore, "open city: 1 point doubled")
	assert.Equal(t, 1, b.Players["p2"].TotalScore, "roads are left alone")
}

// A feature an expansion cuts to 0 is still listed in the final scoring, with
// 0 points for each player who would have scored; one worth nothing anyway
// (a field with no finished city) is still left out.
func TestFeaturePointsZeroIsListedInFinalScore(t *testing.T) {
	b := fogBoardWith(t, "test-zero-city")
	putTile(b, Coord{0, 0}, testCityTube, "")
	putTile(b, Coord{0, 1}, testCityTube, "")
	b.Meeples = append(b.Meeples,
		&Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true},
		&Meeple{PlayerID: "p2", Coord: Coord{0, 1}, ZoneIndex: 0, Active: true},
		&Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 1, Active: true})
	events := b.ScoreIncompleteFeatures()
	require.Len(t, events, 2, "one for each owner of the city, none for the field")
	for i, id := range []string{"p1", "p2"} {
		assert.Equal(t, "incomplete_city", events[i].GetFeatureType())
		assert.Equal(t, id, events[i].GetPlayerID())
		assert.Equal(t, 0, events[i].GetPoints())
		assert.Equal(t, 0, b.Players[id].TotalScore)
	}
}

func TestFeaturePointsIsAskedTheSameTwice(t *testing.T) {
	b := fogBoardWith(t, "test-double-city")
	putTile(b, Coord{0, 0}, testCityCap, "")
	g := groupAt(t, b, Coord{0, 0}, 0)
	assert.Equal(t, b.featurePoints(g, false, 3), b.featurePoints(g, false, 3))
}

func TestNoHooksScoreAsBefore(t *testing.T) {
	b := fogBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, 1}, testCityCap.Rotated(180), "")
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p1", Coord: Coord{0, 0}, ZoneIndex: 0, Active: true})
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, 4, events[0].GetPoints())
}

// MeepleStep runs once for every tile placed, in the meeple phase.
func TestMeepleStepRunsOncePerPlacement(t *testing.T) {
	b := gameWith(t, 11, "test-meeple-step")
	require.NoError(t, b.StartGame())
	placed := 0
	playMeepleGame(t, b, 11, func() { placed++ })
	lines := hookLines(t, b, "test-meeple-step")
	assert.Len(t, lines, placed)
	for _, l := range lines {
		assert.Equal(t, string(PhaseMeeple), l)
	}
}

// A MeepleStep rule may give the turn a step of its own; EndTurn then waits.
func TestMeepleStepCanAddAStep(t *testing.T) {
	b := gameWith(t, 5, "test-meeple-step-detour")
	require.NoError(t, b.StartGame())
	held := heldTile(b)
	o := b.GetValidPlacementsForPlayer()[held.ID][0]
	require.NoError(t, b.PlaceTileByID(b.Turn.PlayerID, o.Coord, held.ID, o.Rotations[0]))
	assert.Equal(t, TurnPhase("test-detour"), b.Turn.Phase)
	assert.Empty(t, b.ValidMeeplePlacements)
	_, _, err := b.EndTurn()
	assert.Error(t, err)

	b.Turn.Phase = PhaseMeeple
	b.refreshMeepleMoves()
	_, _, err = b.EndTurn()
	assert.NoError(t, err)
}

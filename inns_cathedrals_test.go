package tileengine

import (
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func icBoard(t *testing.T, more ...string) *GameBoard {
	t.Helper()
	return fogBoardWith(t, append([]string{InnsCathedralsExpansionID}, more...)...)
}

// put puts an expansion tile on the board, turned by rot.
func put(b *GameBoard, x, y int, id string, rot int) {
	putTile(b, Coord{x, y}, icTiles[id].Rotated(rot), "")
}

func stand(b *GameBoard, id string, x, y, zone int, kind string) {
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: id, Coord: Coord{x, y}, ZoneIndex: zone, Type: kind, Active: true})
}

// describeTile writes a tile out as one line: its sides (north, east,
// south, west), then each zone with its sides, and for a field the cities
// on the tile it touches, by zone number.
func describeTile(t *testing.T, tile Tile) string {
	t.Helper()
	b := fogBoard(t)
	putTile(b, Coord{0, 0}, tile, "")
	groups := b.featuresInBoardOrder()
	require.Len(t, groups, len(tile.Zones), "no zone joins another across the tile")
	var cities []*FeatureGroup
	for _, g := range groups {
		if g.Type == FeatureCity {
			cities = append(cities, g)
		}
	}
	middle := map[Direction]Feature{}
	for _, z := range tile.Zones {
		for _, e := range z.Edges {
			if e != NorthWest && e != NorthEast && e != EastNorth && e != EastSouth &&
				e != SouthWest && e != SouthEast && e != WestNorth && e != WestSouth {
				middle[e.BaseDirection()] = z.Type
			}
		}
	}
	out := ""
	for _, d := range sides {
		out += strings.ToUpper(string(middle[d][0]))
	}
	for i, z := range tile.Zones {
		on := ""
		for _, d := range sides {
			if slices.ContainsFunc(z.Edges, func(e EdgeSegment) bool { return e.BaseDirection() == d }) {
				on += string(d)
			}
		}
		out += fmt.Sprintf(" %s:%s", z.Type, on)
		if z.Bonus != nil {
			out += "+" + string(z.Bonus.Type)
		}
		if z.Type == FeatureField {
			for _, c := range b.getTouchedCompletedCitiesFrom(groups[i], cities) {
				out += fmt.Sprintf(">%d", c.Zones[0].ZoneIndex)
			}
		}
	}
	return out
}

// Every tile, as it is in the box: a slip in the data shows up here.
func TestInnsCathedralsTiles(t *testing.T) {
	want := map[string]string{
		"ic-cathedral-1": "CCCC city:NESW+cathedral",
		"ic-cathedral-2": "CCCC city:NESW+cathedral",
		"ic-inn-1":       "FFRR road:SW+inn field:NESW field:SW",
		"ic-inn-2":       "FRFR road:EW+inn field:NEW field:ESW",
		"ic-inn-3":       "FRRC city:W road:ES+inn field:NES>0 field:ES",
		"ic-inn-4":       "CCFR city:NE road:W+inn field:W>0 field:SW>0",
		"ic-inn-5":       "RCCR city:ES+shield road:NW+inn field:NW field:NW>0",
		"ic-inn-6":       "FRRR road:W+inn road:E+inn road:S field:NEW field:SW field:ES",
		"ic-plain-1":     "FCCC city:SW+shield city:E field:N>0>1",
		"ic-plain-2":     "RRRR road:NW road:ES field:NW field:NESW field:ES",
		"ic-plain-3":     "RCRC city:EW+shield road:N road:S field:N>0 field:N>0 field:S>0 field:S>0",
		"ic-plain-4":     "CCFC city:N city:E city:W field:S>0>1>2",
		"ic-plain-5":     "CCCC city:N city:E city:S city:W field:>0>1>2>3",
		"ic-plain-6":     "CRFC city:NW road:E field:E>0 field:ES>0",
		"ic-plain-7":     "FFCF city:S field:W>0 field:NE>0",
		"ic-plain-8":     "RFCF city:S road:N field:NW>0 field:NE>0",
		"ic-plain-9":     "RCRC city:E city:W road:N road:S field:N>1 field:N>0 field:S>1 field:S>0",
		"ic-plain-10":    "FRFR monastery: road:W road:E field:NEW field:ESW",
	}
	require.NoError(t, ValidateExpansion(InnsCathedralsExpansion()))
	require.Len(t, icTiles, 18)
	kinds := map[BonusType]int{}
	for id, tile := range icTiles {
		assert.Equal(t, id, tile.ID)
		assert.Equal(t, 1, tile.Count, id)
		assert.Equal(t, want[id], describeTile(t, tile), id)
		for _, bonus := range []BonusType{BonusInn, BonusCathedral} {
			if slices.ContainsFunc(tile.Zones, func(z FeatureZone) bool { return z.Bonus != nil && z.Bonus.Type == bonus }) {
				kinds[bonus]++
			}
		}
		// Every zone has a place of its own for its meeple.
		for i, a := range tile.Zones {
			for _, b := range tile.Zones[i+1:] {
				dx, dy := a.X-b.X, a.Y-b.Y
				assert.Greater(t, dx*dx+dy*dy, 100.0, "%s: meeples would overlap", id)
			}
		}
	}
	assert.Equal(t, map[BonusType]int{BonusInn: 6, BonusCathedral: 2}, kinds)

	cfg := DefaultGameConfig()
	cfg.Expansions = []ExpansionRef{InnsCathedralsExpansion().Ref()}
	b, err := NewGame("a", cfg)
	require.NoError(t, err)
	assert.Len(t, b.DrawPile, 72+18)
}

// The inn on the junction tile is on its west and east roads and not on the
// south one, however the tile is turned.
func TestTheJunctionsInn(t *testing.T) {
	for _, rot := range []int{0, 90, 180, 270} {
		b := icBoard(t)
		put(b, 0, 0, "ic-inn-6", rot)
		for zone, inn := range []bool{true, true, false} {
			assert.Equal(t, inn, b.FeatureHasInn(groupAt(t, b, Coord{0, 0}, zone)), "turned %d, road %d", rot, zone)
		}
		assert.False(t, b.FeatureHasInn(groupAt(t, b, Coord{0, 0}, 3)), "a field never has one")
	}
}

// The closed-in field scores for each of its four cities that is finished.
func TestTheClosedInField(t *testing.T) {
	b := icBoard(t)
	put(b, 0, 0, "ic-plain-5", 0)
	stand(b, "p1", 0, 0, 4, OrdinaryMeeple)
	putTile(b, Coord{0, 1}, testCityCap.Rotated(180), "")
	putTile(b, Coord{-1, 0}, testCityCap.Rotated(90), "")
	b.ScoreIncompleteFeatures()
	assert.Equal(t, 6, b.Players["p1"].TotalScore)
}

// roadEnd is a road from the north side that ends at a monastery.
func roadEnd(b *GameBoard) Tile { return b.TileCatalog["tile-A"] }

// innRoad builds a finished road, west to east, of these tiles between two
// ends, and gives p1 a meeple on it.
func innRoad(b *GameBoard, ids ...string) {
	putTile(b, Coord{0, 0}, roadEnd(b).Rotated(270), "") // its road leaves on the east side
	for i, id := range ids {
		tile, ok := icTiles[id]
		if !ok {
			tile = testRoadStraight
		}
		putTile(b, Coord{i + 1, 0}, tile, "")
	}
	putTile(b, Coord{len(ids) + 1, 0}, roadEnd(b).Rotated(90), "")
	stand(b, "p1", 1, 0, 0, OrdinaryMeeple)
}

func TestInnsOnFinishedRoads(t *testing.T) {
	for _, c := range []struct {
		name  string
		tiles []string
		want  int
	}{
		{"no inn", []string{"", ""}, 4},
		{"one inn", []string{"ic-inn-2", ""}, 8},
		{"two inns count once", []string{"ic-inn-2", "ic-inn-2"}, 8},
	} {
		b := icBoard(t)
		innRoad(b, c.tiles...)
		events := b.ScoreCompletedFeatures()
		require.Len(t, events, 1, c.name)
		assert.Equal(t, "completed_road", events[0].GetFeatureType())
		assert.Equal(t, c.want, events[0].GetPoints(), c.name)
		assert.Equal(t, c.want, b.Players["p1"].InGameScore, c.name)
	}
}

// A road that runs over the same tile twice counts it once, the extra point
// included.
func TestInnRoadCrossingATileTwice(t *testing.T) {
	bend := Tile{ID: "bend", Zones: []FeatureZone{ // west to south
		{Type: FeatureRoad, Edges: []EdgeSegment{WestMid, SouthMid}, X: 50, Y: 50},
		{Type: FeatureField, Edges: []EdgeSegment{WestSouth, SouthWest}, X: 10, Y: 10},
		{Type: FeatureField, Edges: []EdgeSegment{WestNorth, NorthFull, EastFull, SouthEast}, X: 80, Y: 80},
	}}
	b := icBoard(t)
	put(b, 0, 0, "ic-plain-2", 0) // north to west, and east to south
	putTile(b, Coord{1, 0}, bend.Rotated(90), "")
	putTile(b, Coord{1, 1}, bend, "")
	put(b, 0, 1, "ic-inn-1", 270) // south to east
	putTile(b, Coord{-1, 0}, roadEnd(b).Rotated(270), "")
	putTile(b, Coord{0, -1}, roadEnd(b).Rotated(180), "")
	stand(b, "p1", 0, 0, 0, OrdinaryMeeple)
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Len(t, events[0].GetFeatureZones(), 7)
	assert.Equal(t, 12, events[0].GetPoints(), "6 tiles at 2 each")
}

// cathedralCity builds a finished city of 7 tiles round (0,0), with two
// shields, and gives p1 a meeple in it.
func cathedralCity(b *GameBoard, middle Tile) {
	putTile(b, Coord{0, 0}, middle, "")
	putTile(b, Coord{0, 1}, testCityTube, "")
	putTile(b, Coord{0, 2}, testCityCapShield.Rotated(180), "")
	putTile(b, Coord{0, -1}, testCityTube, "")
	putTile(b, Coord{0, -2}, testCityCapShield, "")
	putTile(b, Coord{1, 0}, testCityCap.Rotated(270), "")
	putTile(b, Coord{-1, 0}, testCityCap.Rotated(90), "")
	stand(b, "p1", 0, 0, 0, OrdinaryMeeple)
}

func TestCathedralsInFinishedCities(t *testing.T) {
	plain := icTiles["ic-cathedral-1"]
	plain.ID, plain.Zones = "test-city", []FeatureZone{{Type: FeatureCity, Edges: plain.Zones[0].Edges, X: 50, Y: 50}}

	b := icBoard(t)
	cathedralCity(b, plain)
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, 18, events[0].GetPoints(), "7 tiles and 2 shields at 2 each")

	b = icBoard(t)
	cathedralCity(b, icTiles["ic-cathedral-1"])
	assert.True(t, b.FeatureHasCathedral(groupAt(t, b, Coord{0, 0}, 0)))
	assert.False(t, b.FeatureHasInn(groupAt(t, b, Coord{0, 0}, 0)))
	events = b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, 27, events[0].GetPoints(), "at 3 each")
	assert.Equal(t, 27, b.Players["p1"].InGameScore)

	// A field beside it still gets 3 points for it.
	stand(b, "p2", 0, 2, 1, OrdinaryMeeple)
	b.Players["p2"].TotalScore = 0
	b.ScoreIncompleteFeatures()
	assert.Equal(t, 3, b.Players["p2"].TotalScore)

	// Two cathedrals side by side, closed by caps: 8 tiles at 3 each.
	b = icBoard(t)
	put(b, 0, 0, "ic-cathedral-1", 0)
	put(b, 1, 0, "ic-cathedral-2", 90)
	for x := 0; x < 2; x++ {
		putTile(b, Coord{x, 1}, testCityCap.Rotated(180), "")
		putTile(b, Coord{x, -1}, testCityCap, "")
	}
	putTile(b, Coord{-1, 0}, testCityCap.Rotated(90), "")
	putTile(b, Coord{2, 0}, testCityCap.Rotated(270), "")
	stand(b, "p1", 0, 0, 0, OrdinaryMeeple)
	events = b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, 24, events[0].GetPoints())
}

// Unfinished at the end, a road with an inn and a city with a cathedral
// score nothing, and the final scoring says so.
func TestUnfinishedInnsAndCathedrals(t *testing.T) {
	b := icBoard(t)
	put(b, 0, 0, "ic-inn-2", 0)
	putTile(b, Coord{1, 0}, testRoadStraight, "")
	put(b, 5, 0, "ic-cathedral-1", 0)
	putTile(b, Coord{9, 0}, testRoadStraight, "")
	stand(b, "p1", 1, 0, 0, OrdinaryMeeple)
	stand(b, "p2", 5, 0, 0, OrdinaryMeeple)
	stand(b, "p2", 9, 0, 0, OrdinaryMeeple)
	events := b.ScoreIncompleteFeatures()
	require.Len(t, events, 3)
	for i, want := range []struct {
		kind, player string
		points       int
	}{{"incomplete_road", "p1", 0}, {"incomplete_city", "p2", 0}, {"incomplete_road", "p2", 1}} {
		assert.Equal(t, want.kind, events[i].GetFeatureType())
		assert.Equal(t, want.player, events[i].GetPlayerID())
		assert.Equal(t, want.points, events[i].GetPoints())
	}
	assert.Equal(t, 0, b.Players["p1"].TotalScore)
	assert.Equal(t, 1, b.Players["p2"].TotalScore)
}

// The extra points come on top of whatever the game's own rules give.
func TestInnsWithCustomScoring(t *testing.T) {
	rules := DefaultScoringRules()
	rules.RoadTile, rules.CityTile, rules.CityShield = 5, 4, 10
	b := icBoard(t)
	b.Config.Scoring = &rules
	innRoad(b, "ic-inn-2")
	assert.Equal(t, 3*5+3, b.ScoreCompletedFeatures()[0].GetPoints())
	b = icBoard(t)
	b.Config.Scoring = &rules
	cathedralCity(b, icTiles["ic-cathedral-1"])
	assert.Equal(t, 7*4+2*10+7+2, b.ScoreCompletedFeatures()[0].GetPoints())
}

// Each player has one big meeple in a game with the expansion, and none
// without it.
func TestBigMeepleIsDealt(t *testing.T) {
	b := gameWith(t, 1, InnsCathedralsExpansionID)
	require.NoError(t, b.StartGame())
	for _, p := range b.Players {
		assert.Equal(t, map[string]int{BigMeeple: 1}, p.Supply)
		assert.Equal(t, 7, p.Meeples)
	}
	b = gameWith(t, 1, RiverExpansionID)
	require.NoError(t, b.StartGame())
	for _, p := range b.Players {
		assert.Nil(t, p.Supply)
	}
}

// On a finished inn road and in a finished cathedral city, one big meeple
// beats one ordinary one and ties with two, and each owner gets the raised
// score once.
func TestBigMeepleSharesInnsAndCathedrals(t *testing.T) {
	for _, f := range []struct {
		name  string
		build func(b *GameBoard)
		want  int
	}{
		{"inn road", func(b *GameBoard) { innRoad(b, "ic-inn-2", "") }, 8},
		{"cathedral city", func(b *GameBoard) { cathedralCity(b, icTiles["ic-cathedral-1"]) }, 27},
	} {
		at := Coord{1, 0}
		if f.name == "cathedral city" {
			at = Coord{0, 0}
		}
		b := icBoard(t)
		f.build(b) // p1's ordinary meeple is on it
		stand(b, "p2", at.X, at.Y, 0, BigMeeple)
		events := b.ScoreCompletedFeatures()
		require.Len(t, events, 1, f.name)
		assert.Equal(t, "p2", events[0].GetPlayerID(), f.name)
		assert.Equal(t, f.want, events[0].GetPoints(), f.name)

		b = icBoard(t)
		f.build(b)
		stand(b, "p1", at.X, at.Y, 0, OrdinaryMeeple)
		stand(b, "p2", at.X, at.Y, 0, BigMeeple)
		events = b.ScoreCompletedFeatures()
		require.Len(t, events, 2, f.name)
		assert.Equal(t, f.want, b.Players["p1"].InGameScore, f.name)
		assert.Equal(t, f.want, b.Players["p2"].InGameScore, f.name)
	}
}

// The big meeple goes down with no ordinary meeples left, through a magic
// portal too, and not on a volcano; a replay step names it.
func TestBigMeepleThroughAPortal(t *testing.T) {
	b := pdGame(t, 1, 1, PrincessDragonExpansionID, InnsCathedralsExpansionID)
	pid := b.Turn.PlayerID
	pdPutTile(b, Coord{0, 0}, "pd-dragon-9", 0)  // straight road, north to south
	pdPutTile(b, Coord{1, 0}, "pd-volcano-4", 0) // all field
	pdPutTile(b, Coord{0, 1}, "pd-dragon-9", 0)
	b.Players[pid].Meeples = 0
	rackOf(b, "pd-portal-6")
	require.NoError(t, b.PlaceTileByID(pid, Coord{0, 2}, "pd-portal-6", 180))

	assert.Empty(t, b.ValidMeepleSpots, "no ordinary meeple to place")
	spots := b.GameStateResponse().PiecePlacements[BigMeeple]
	assert.Contains(t, spots, spot(0, 0, 1))
	assert.ErrorContains(t, b.PlacePiece(pid, BigMeeple, Coord{1, 0}, 0), "volcano")
	require.NoError(t, b.PlacePiece(pid, BigMeeple, Coord{0, 0}, 1))
	assert.Error(t, b.PlacePiece(pid, BigMeeple, Coord{0, 2}, 0), "one piece a turn")
	assert.Equal(t, 0, b.Players[pid].Supply[BigMeeple])
	placed := b.NewGameStateDelta("PlacePiece").PlacedMeeple
	require.NotNil(t, placed)
	assert.Equal(t, BigMeeple, placed.Type)
	assert.Equal(t, Coord{0, 0}, placed.Coord)
}

// In a field it counts as two farmers, and stays there to the end.
func TestBigMeepleInAField(t *testing.T) {
	b := icBoard(t)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{0, 1}, testCityCap.Rotated(180), "")
	stand(b, "p1", 0, 0, 1, BigMeeple)
	stand(b, "p2", 0, 0, 1, OrdinaryMeeple)
	b.ScoreCompletedFeatures()
	assert.True(t, b.Meeples[0].Active, "no one goes home from a field during play")
	b.ScoreIncompleteFeatures()
	assert.Equal(t, 3, b.Players["p1"].TotalScore)
	assert.Equal(t, 0, b.Players["p2"].TotalScore)
}

// A city or road the Swamp Man is in scores 0 with an inn or a cathedral
// too, whichever expansion the game lists first.
func TestSwampManBeatsInnsAndCathedrals(t *testing.T) {
	for _, ids := range [][]string{
		{InnsCathedralsExpansionID, SmellySwampManExpansionID},
		{SmellySwampManExpansionID, InnsCathedralsExpansionID},
	} {
		b := fogBoardWith(t, ids...)
		innRoad(b, "ic-inn-2")
		setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{1, 0}, 0}})
		assert.Equal(t, 0, b.ScoreCompletedFeatures()[0].GetPoints(), "%v", ids)

		b = fogBoardWith(t, ids...)
		cathedralCity(b, icTiles["ic-cathedral-1"])
		setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})
		assert.Equal(t, 0, b.ScoreCompletedFeatures()[0].GetPoints(), "%v", ids)
	}
}

// A big meeple in his city lets its owner move the Swamp Man, like any
// other.
func TestBigMeepleMovesTheSwampMan(t *testing.T) {
	b := icBoard(t, SmellySwampManExpansionID)
	putTile(b, Coord{0, 0}, testCityCap, "")
	putTile(b, Coord{5, 5}, testRoadStraight, "")
	setSwamp(t, b, SwampManState{In: true, At: &MeepleSpot{Coord{0, 0}, 0}})
	b.Turn.Phase = PhaseMeeple
	assert.Empty(t, b.ValidSwampManMoves())
	stand(b, "p1", 0, 0, 0, BigMeeple)
	assert.Equal(t, []MeepleSpot{spot(5, 5, 0)}, b.ValidSwampManMoves())
}

// The fairy's 3 points are paid on an unfinished inn road, which itself
// scores nothing, and don't double for a big meeple.
func TestFairyOnAnUnfinishedInnRoad(t *testing.T) {
	b := icBoard(t, PrincessDragonExpansionID)
	put(b, 0, 0, "ic-inn-2", 0)
	stand(b, "p1", 0, 0, 0, BigMeeple)
	at, i := Coord{0, 0}, 0
	require.NoError(t, b.savePrincessDragon(PrincessDragonState{Fairy: &at, FairyMeeple: &i}))
	events := b.ScoreIncompleteFeatures()
	require.Len(t, events, 2)
	assert.Equal(t, 0, events[0].GetPoints())
	assert.Equal(t, "fairy_feature", events[1].GetFeatureType())
	assert.Equal(t, 3, b.Players["p1"].TotalScore)
}

// Fog can finish a road with an inn, and scores nothing itself.
func TestFogFinishesAnInnRoad(t *testing.T) {
	b := icBoard(t, SmellySwampManExpansionID)
	put(b, 0, 0, "ic-inn-2", 0)
	putTile(b, Coord{1, 0}, testFog, "")
	putTile(b, Coord{-1, 0}, testFog, "")
	stand(b, "p1", 0, 0, 0, OrdinaryMeeple)
	events := b.ScoreCompletedFeatures()
	require.Len(t, events, 1)
	assert.Equal(t, 2, events[0].GetPoints(), "one road tile")
}

// icStats counts what the random games did, so the test can check that each
// rule was reached.
type icStats struct{ big, bigHome, inns, cathedrals, zeroed int }

// icPlay plays a game to the end with random choices, saving and loading it
// part-way if reload is set, and returns every scoring event as a line. It
// checks every finished and unfinished road and city's points against the
// rules, worked out here from the tiles alone.
func icPlay(t *testing.T, b *GameBoard, seed int64, reload bool, st *icStats) []string {
	t.Helper()
	var log []string
	mv := rand.New(rand.NewSource(seed))
	note := func(events []ScoringEvent, final bool) {
		for _, e := range events {
			log = append(log, replayEventLine(len(b.Tiles), fmt.Sprint(final), e))
			icCheckPoints(t, b, e, final, st)
		}
	}
	for steps := 0; b.State == GameStatePlaying; steps++ {
		require.Less(t, steps, 3000, "the game must end")
		if reload && steps%50 == 49 {
			b = reloadBoard(t, b, true)
		}
		pid := b.Turn.PlayerID
		switch b.Turn.Phase {
		case PhaseDragon:
			moves := b.ValidDragonMoves()
			_, err := b.MoveDragon(pdState(t, b).Journey.Mover, moves[mv.Intn(len(moves))])
			require.NoError(t, err)
			continue
		case PhaseSwampMan:
			spots := b.ValidSwampManSpots()
			require.NoError(t, b.PlaceSwampMan(pid, spots[mv.Intn(len(spots))]))
			continue
		case PhasePlace:
			rack := b.Players[pid].TileRack
			valid := b.GetValidPlacementsForPlayer()
			at := slices.IndexFunc(rack, func(tile Tile) bool { return len(valid[tile.ID]) > 0 })
			if at < 0 {
				scored, final, err := b.DiscardUnplayableTile(pid, rack[0].ID)
				require.NoError(t, err)
				note(scored, false)
				note(final, true)
				continue
			}
			o := valid[rack[at].ID][mv.Intn(len(valid[rack[at].ID]))]
			require.NoError(t, b.PlaceTileByID(pid, o.Coord, rack[at].ID, o.Rotations[mv.Intn(len(o.Rotations))]))
			continue
		}
		knights, fairy, swamp := b.ValidPrincessRemovals(), b.ValidFairyMoves(), b.ValidSwampManMoves()
		big, spots := b.ValidPiecePlacements()[BigMeeple], b.GetValidMeepleSpotsForPlayer()
		switch n := mv.Intn(8); {
		case n == 0 && len(knights) > 0:
			require.NoError(t, b.PrincessRemoveKnight(pid, knights[mv.Intn(len(knights))]))
		case n == 1 && len(fairy) > 0:
			require.NoError(t, b.MoveFairy(pid, fairy[mv.Intn(len(fairy))]))
		case n == 2 && len(swamp) > 0:
			require.NoError(t, b.MoveSwampMan(pid, swamp[mv.Intn(len(swamp))]))
		case n <= 4 && len(big) > 0:
			s := big[mv.Intn(len(big))]
			require.NoError(t, b.PlacePiece(pid, BigMeeple, s.Coord, s.ZoneIndex))
			st.big++
		case n <= 6 && len(spots) > 0:
			s := spots[mv.Intn(len(spots))]
			require.NoError(t, b.PlaceMeeple(s.Coord, s.ZoneIndex, pid))
		}
		checkPieces(t, b)
		scored, final, err := b.EndTurn()
		require.NoError(t, err)
		note(scored, false)
		note(final, true)
		checkPieces(t, b)
	}
	for _, m := range b.Meeples {
		if m.Type == BigMeeple && !m.Active {
			st.bigHome++
		}
	}
	return log
}

// icCheckPoints works out a road's or city's points from its tiles and
// compares them with what was given. A 0 the Swamp Man could have caused is
// let through; his own tests check those.
func icCheckPoints(t *testing.T, b *GameBoard, e ScoringEvent, final bool, st *icStats) {
	t.Helper()
	kind := e.GetFeatureType()
	if !strings.HasSuffix(kind, "_road") && !strings.HasSuffix(kind, "_city") {
		return
	}
	tiles, shields, marked := map[Coord]bool{}, 0, false
	for _, z := range e.GetFeatureZones() {
		tiles[z.Coord] = true
		switch bonus := b.tileMap[z.Coord].Tile.Zones[z.ZoneIndex].Bonus; {
		case bonus == nil:
		case bonus.Type == BonusShield:
			shields++
		default:
			marked = true
		}
	}
	each := map[string]int{"completed_road": 1, "completed_city": 2, "incomplete_road": 1, "incomplete_city": 1}[kind]
	if marked && final {
		each = 0
	} else if marked {
		each++
	}
	if e.GetPoints() == 0 && (each == 0 || b.usesSmellySwampMan()) {
		st.zeroed++
		return
	}
	require.Equal(t, each*(len(tiles)+shields), e.GetPoints(), "%s, %d tiles, %d shields, marked %v", kind, len(tiles), shields, marked)
	if marked && strings.HasSuffix(kind, "road") {
		st.inns++
	} else if marked {
		st.cathedrals++
	}
}

// Whole games, alone and with every other expansion, end with every piece
// accounted for and every road and city scored by the rules. The same seed
// and moves give the same scoring in the same order, saved and loaded
// part-way or not.
func TestInnsCathedralsWholeGames(t *testing.T) {
	n := int64(12)
	if os.Getenv("TILEENGINE_SOAK") != "" {
		n = 200 // a longer run, by hand: TILEENGINE_SOAK=1 go test -run WholeGames
	}
	everything := []string{RiverExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID, InnsCathedralsExpansionID}
	var st icStats
	for _, su := range []struct {
		lookahead int
		ids       []string
	}{
		{1, []string{InnsCathedralsExpansionID}},
		{3, []string{InnsCathedralsExpansionID}}, // relies on skipping players with no tiles
		{1, everything},
		{2, everything[1:]}, // the river plays with one tile in hand only
	} {
		for seed := int64(1); seed <= n; seed++ {
			log := icPlay(t, pdGame(t, seed, su.lookahead, su.ids...), seed, false, &st)
			if seed%4 == 0 {
				assert.Equal(t, log, icPlay(t, pdGame(t, seed, su.lookahead, su.ids...), seed, true, &st), "%v seed %d", su.ids, seed)
			}
		}
	}
	t.Logf("%+v", st)
	assert.Positive(t, st.big)
	assert.Positive(t, st.bigHome)
	assert.Positive(t, st.inns)
	assert.Positive(t, st.zeroed)
}

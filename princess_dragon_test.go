package tileengine

import (
	"encoding/json"
	"math/rand"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrincessDragonTiles(t *testing.T) {
	require.NoError(t, ValidateExpansion(PrincessDragonExpansion()))
	assert.Len(t, pdTiles, 30)
	counts := map[TileSymbol]int{}
	for key, tile := range pdTiles {
		assert.Equal(t, key, tile.ID)
		assert.Equal(t, 1, tile.Count, key)
		symbol := PrincessDragonSymbol(key)
		require.NotEqual(t, SymbolNone, symbol, key)
		counts[symbol]++
		if symbol == SymbolPrincess {
			assert.Equal(t, Feature(FeatureCity), tile.Zones[0].Type, "%s: the princess stands in the first zone, a city", key)
		}
	}
	assert.Equal(t, map[TileSymbol]int{SymbolVolcano: 6, SymbolDragon: 12, SymbolPrincess: 6, SymbolPortal: 6}, counts)
	assert.Equal(t, SymbolNone, PrincessDragonSymbol("tile-A"))

	// A game with the expansion plays its tiles along with the base set.
	cfg := DefaultGameConfig()
	cfg.Expansions = []ExpansionRef{PrincessDragonExpansion().Ref()}
	catalog, err := CatalogFor(cfg)
	require.NoError(t, err)
	assert.Len(t, catalog, len(MustGetTileCatalog(cfg.TileCatalogID).Tiles)+30)
}

// pdFeatures puts tile id on an empty board and lists its features' types
// and how many zones each has.
func pdFeatures(t *testing.T, id string) map[Feature][]int {
	t.Helper()
	b := gameWith(t, 1, PrincessDragonExpansionID)
	require.NoError(t, b.PlaceStartTile(Coord{0, 0}, id, 0))
	out := map[Feature][]int{}
	for _, g := range b.featuresInBoardOrder() {
		out[g.Type] = append(out[g.Type], len(g.Zones))
	}
	return out
}

// The tunnel: one road under the city, and four fields that stay apart.
func TestPrincessDragonTunnel(t *testing.T) {
	assert.Equal(t, map[Feature][]int{
		FeatureCity:  {1},
		FeatureRoad:  {1},
		FeatureField: {1, 1, 1, 1},
	}, pdFeatures(t, "pd-dragon-8"))
	road := pdTiles["pd-dragon-8"].Zones[1]
	assert.ElementsMatch(t, []EdgeSegment{WestMid, EastMid}, road.Edges)
}

// pd-princess-2: two cities, and the field between them that runs out to the
// west side, all one field.
func TestPrincessDragonTwoCitiesOneField(t *testing.T) {
	assert.Equal(t, map[Feature][]int{
		FeatureCity:  {1, 1},
		FeatureField: {1},
	}, pdFeatures(t, "pd-princess-2"))
}

// The monastery inside a city is a feature of its own.
func TestPrincessDragonMonasteryInCity(t *testing.T) {
	assert.Equal(t, map[Feature][]int{
		FeatureCity:      {1},
		FeatureMonastery: {1},
		FeatureField:     {1},
	}, pdFeatures(t, "pd-dragon-3"))
}

// pdGame starts a two-player game with the expansion (and any others).
func pdGame(t *testing.T, seed int64, lookahead int, ids ...string) *GameBoard {
	t.Helper()
	cfg := DefaultGameConfig()
	cfg.TileLookahead = lookahead
	for _, id := range ids {
		e, err := GetExpansion(id)
		require.NoError(t, err)
		cfg.Expansions = append(cfg.Expansions, e.Ref())
	}
	b, err := NewGame("p1", cfg)
	require.NoError(t, err)
	require.NoError(t, b.AddPlayer("p1", "Alice"))
	require.NoError(t, b.AddPlayer("p2", "Bob"))
	b.SetRNG(rand.New(rand.NewSource(seed)))
	require.NoError(t, b.StartGame())
	return b
}

func pdState(t *testing.T, b *GameBoard) PrincessDragonState {
	t.Helper()
	s, err := b.PrincessDragon()
	require.NoError(t, err)
	return s
}

// pdTurn plays one turn with choices from mv: a tile, the dragon's steps
// if it moves, maybe a meeple. It checks the dragon's moves as it goes.
func pdTurn(t *testing.T, b *GameBoard, mv *rand.Rand) (scored, final []ScoringEvent) {
	t.Helper()
	pid := b.Turn.PlayerID
	valid := b.GetValidPlacementsForPlayer()
	var tile Tile
	for _, r := range b.Players[pid].TileRack {
		if len(valid[r.ID]) > 0 {
			tile = r
			break
		}
	}
	if tile.ID == "" {
		_, f, err := b.DiscardUnplayableTile(pid, b.Players[pid].TileRack[0].ID)
		require.NoError(t, err)
		return nil, f
	}
	opts := valid[tile.ID]
	o := opts[mv.Intn(len(opts))]
	require.NoError(t, b.PlaceTileByID(pid, o.Coord, tile.ID, o.Rotations[mv.Intn(len(o.Rotations))]))

	for b.Turn.Phase == PhaseDragon {
		moveDragonChecked(t, b, mv)
	}
	if knights := b.ValidPrincessRemovals(); len(knights) > 0 && mv.Intn(2) == 0 {
		require.NoError(t, b.PrincessRemoveKnight(pid, knights[mv.Intn(len(knights))]))
		pdKnightsRemoved++
	} else if fairy := b.ValidFairyMoves(); len(fairy) > 0 && mv.Intn(4) == 0 {
		require.NoError(t, b.MoveFairy(pid, fairy[mv.Intn(len(fairy))]))
	} else if spots := b.GetValidMeepleSpotsForPlayer(); len(spots) > 0 && mv.Intn(2) == 0 {
		s := spots[mv.Intn(len(spots))]
		require.NoError(t, b.PlaceMeeple(s.Coord, s.ZoneIndex, pid))
		if s.Coord != o.Coord {
			pdPortalMeeples++
		}
	}
	scoresBefore := map[string]int{}
	for id, p := range b.Players {
		scoresBefore[id] = p.InGameScore
	}
	scored, final, err := b.EndTurn()
	require.NoError(t, err)
	// Every point given during play is in the scored list.
	got := map[string]int{}
	for _, e := range scored {
		got[e.GetPlayerID()] += e.GetPoints()
	}
	for id, p := range b.Players {
		if b.State == GameStatePlaying {
			assert.Equal(t, p.InGameScore-scoresBefore[id], got[id], "player %s", id)
		}
	}
	return scored, final
}

// moveDragonChecked makes one dragon step, first checking that every move
// ValidDragonMoves leaves out is refused without changing anything, and
// that no one but the mover may move it.
func moveDragonChecked(t *testing.T, b *GameBoard, mv *rand.Rand) {
	t.Helper()
	pdDragonSteps++
	s := pdState(t, b)
	require.NotNil(t, s.Journey)
	moves := b.ValidDragonMoves()
	require.NotEmpty(t, moves, "a journey under way always has a move")
	// Checking that refused moves change nothing is slow, so it is done on
	// one step in four.
	full := mv.Intn(4) == 0
	var before []byte
	var err error
	if full {
		before, err = json.Marshal(b)
		require.NoError(t, err)
	}
	for _, d := range dragonDirections {
		if !slices.Contains(moves, d) {
			_, err := b.MoveDragon(s.Journey.Mover, d)
			assert.Error(t, err, "move %s", d)
		}
	}
	for _, id := range b.Order {
		if id != s.Journey.Mover {
			_, err := b.MoveDragon(id, moves[0])
			assert.ErrorContains(t, err, "not your go")
		}
	}
	_, _, err = b.EndTurn()
	assert.ErrorContains(t, err, "dragon is moving")
	if full {
		after, err := json.Marshal(b)
		require.NoError(t, err)
		require.Equal(t, string(before), string(after), "refused moves change nothing")
	}

	d := moves[mv.Intn(len(moves))]
	to := s.Dragon.neighbor(d)
	var onTarget []int
	for i, m := range b.Meeples {
		if m.Active && m.Coord == to {
			onTarget = append(onTarget, i)
		}
	}
	eaten, err := b.MoveDragon(s.Journey.Mover, d)
	require.NoError(t, err)
	assert.Equal(t, onTarget, eaten)
	for _, i := range eaten {
		assert.False(t, b.Meeples[i].Active)
	}
	after2 := pdState(t, b)
	assert.Equal(t, to, *after2.Dragon)
	if after2.Fairy != nil {
		assert.NotEqual(t, *after2.Fairy, to, "the dragon never enters the fairy's tile")
	}
	if after2.Journey != nil {
		assert.Equal(t, b.nextInOrder(s.Journey.Mover), after2.Journey.Mover)
		assert.Equal(t, s.Journey.Steps+1, after2.Journey.Steps)
	}
}

// pdDragonSteps counts the dragon steps the random games take, so a test
// can check that its games moved the dragon at all.
var pdDragonSteps int

// checkMeeples checks every player's meeples are all accounted for.
func checkMeeples(t *testing.T, b *GameBoard) {
	t.Helper()
	for id, p := range b.Players {
		onBoard := 0
		for _, m := range b.Meeples {
			if m.Active && m.PlayerID == id {
				onBoard++
			}
		}
		require.Equal(t, b.Config.MeeplesPerPlayer, p.Meeples+onBoard, id)
	}
}

// playPD plays a whole game, calling each after every turn.
func playPD(t *testing.T, b *GameBoard, seed int64, each func()) {
	t.Helper()
	mv := rand.New(rand.NewSource(seed))
	finalPoints := map[string]int{}
	for turns := 0; b.State == GameStatePlaying; turns++ {
		require.Less(t, turns, 500)
		scored, final := pdTurn(t, b, mv)
		for _, e := range append(scored, final...) {
			switch e.(type) {
			case *FairyTurnScoringEvent, *FairyFeatureScoringEvent:
				pdFairyEvents++
			}
		}
		for _, e := range final {
			finalPoints[e.GetPlayerID()] += e.GetPoints()
		}
		if each != nil {
			each()
		}
	}
	// Every end-of-game point is in the final list.
	for id, p := range b.Players {
		assert.Equal(t, p.TotalScore-p.InGameScore, finalPoints[id], "player %s", id)
	}
}

// pdFairyEvents, pdKnightsRemoved and pdPortalMeeples count what the
// random games did, so a test can check they used every rule.
var pdFairyEvents, pdKnightsRemoved, pdPortalMeeples int

// Before the first volcano, no dragon tile is dealt; once it is down,
// every set-aside tile is back in the pile.
func TestDragonTilesWaitForTheVolcano(t *testing.T) {
	setAsideSeen := false
	for seed := int64(1); seed <= 12; seed++ {
		b := pdGame(t, seed, 1+int(seed%3), PrincessDragonExpansionID)
		volcanoDown := false
		playPD(t, b, seed, func() {
			s := pdState(t, b)
			if s.Dragon == nil {
				for _, p := range b.Players {
					for _, tile := range p.TileRack {
						assert.NotEqual(t, SymbolDragon, PrincessDragonSymbol(tile.ID))
					}
				}
				for _, placed := range b.Tiles {
					assert.NotEqual(t, SymbolDragon, PrincessDragonSymbol(placed.Tile.ID))
				}
				for _, key := range s.SetAside {
					assert.NotContains(t, b.DrawPile, key)
				}
				if len(s.SetAside) > 0 {
					setAsideSeen = true
				}
			} else {
				volcanoDown = true
				assert.Empty(t, s.SetAside)
			}
			checkMeeples(t, b)
		})
		assert.True(t, volcanoDown, "seed %d", seed)
		dragons := 0
		for _, placed := range b.Tiles {
			if PrincessDragonSymbol(placed.Tile.ID) == SymbolDragon {
				dragons++
			}
		}
		assert.Positive(t, dragons, "seed %d: dragon tiles come back after the volcano", seed)
	}
	assert.True(t, setAsideSeen, "some game sets a dragon tile aside")
}

// The same seed and moves give the same game, and a save and reload in
// the middle, with dragon tiles set aside, changes nothing.
func TestPrincessDragonRepeatsAcrossReload(t *testing.T) {
	for seed := int64(1); seed <= 30; seed++ {
		a := pdGame(t, seed, 1, PrincessDragonExpansionID)
		mvA := rand.New(rand.NewSource(seed))
		for a.State == GameStatePlaying && len(pdState(t, a).SetAside) == 0 && pdState(t, a).Dragon == nil {
			pdTurn(t, a, mvA)
		}
		if len(pdState(t, a).SetAside) == 0 {
			continue // this seed drew a volcano before any dragon tile
		}
		b := reloadBoard(t, a, true)
		mvB := rand.New(rand.NewSource(seed + 1000))
		mvA = rand.New(rand.NewSource(seed + 1000))
		for a.State == GameStatePlaying {
			pdTurn(t, a, mvA)
			pdTurn(t, b, mvB)
			ja, err := json.Marshal(a)
			require.NoError(t, err)
			jb, err := json.Marshal(b)
			require.NoError(t, err)
			require.Equal(t, string(ja), string(jb))
		}
		require.Equal(t, GameStateFinished, b.State)
		return
	}
	t.Fatal("no seed set a dragon tile aside")
}

func TestReshuffledPileRepeats(t *testing.T) {
	pile := []string{"a", "b", "c", "d", "e"}
	aside := []string{"x", "y"}
	one := reshuffledPile(pile, aside, 4)
	two := reshuffledPile(pile, aside, 4)
	assert.Equal(t, one, two)
	assert.ElementsMatch(t, append(slices.Clone(pile), aside...), one)
	assert.Equal(t, []string{"a", "b", "c", "d", "e"}, pile, "the old pile is left alone")
}

// pdBoard is a started game whose board is set out by hand: filler tiles
// (all field) at each coord, the dragon on dragon, and nothing in the pile
// that could get in the way.
func pdBoard(t *testing.T, dragon Coord, fill ...Coord) *GameBoard {
	t.Helper()
	b := pdGame(t, 1, 1, PrincessDragonExpansionID)
	for _, c := range fill {
		placed := PlacedTile{Coord: c, Tile: pdTiles["pd-volcano-4"]}
		b.Tiles = append(b.Tiles, placed)
		b.tileMap[c] = placed
	}
	require.NoError(t, b.savePrincessDragon(PrincessDragonState{Dragon: &dragon}))
	return b
}

func grid(minX, maxX, minY, maxY int) []Coord {
	var out []Coord
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			out = append(out, Coord{x, y})
		}
	}
	return out
}

// placeDragonTile gives the current player a dragon tile and places it at
// c, its city side facing east.
func placeDragonTile(t *testing.T, b *GameBoard, c Coord) {
	t.Helper()
	rackOf(b, "pd-dragon-1")
	require.NoError(t, b.PlaceTileByID(b.Turn.PlayerID, c, "pd-dragon-1", 180))
}

func addMeeple(b *GameBoard, playerID string, c Coord) {
	b.Meeples = append(b.Meeples, &Meeple{PlayerID: playerID, Coord: c, Type: "default", Active: true})
	b.Players[playerID].Meeples--
}

func TestDragonJourney(t *testing.T) {
	b := pdBoard(t, Coord{0, 0}, grid(-1, 1, -1, 1)...)
	first, second := b.Turn.PlayerID, otherPlayer(b)
	addMeeple(b, second, Coord{1, 0})
	addMeeple(b, first, Coord{1, 0})
	addMeeple(b, first, Coord{-1, 1})
	addMeeple(b, second, Coord{0, 0}) // on the start tile: never eaten
	placeDragonTile(t, b, Coord{2, 0})

	assert.Equal(t, PhaseDragon, b.Turn.Phase)
	assert.Nil(t, b.ValidMeeplePlacements)
	assert.Empty(t, b.GetValidMeepleSpotsForPlayer())
	s := pdState(t, b)
	require.NotNil(t, s.Journey)
	assert.Equal(t, first, s.Journey.Mover, "the player who placed the tile moves first")
	assert.Equal(t, []Direction{North, East, South, West}, b.ValidDragonMoves())

	// Back onto the start tile, or onto an empty square: refused.
	eaten, err := b.MoveDragon(first, East)
	require.NoError(t, err)
	assert.Equal(t, []int{0, 1}, eaten, "both meeples on (1,0) are eaten")
	assert.Equal(t, 6, b.Players[first].Meeples)
	assert.Equal(t, 6, b.Players[second].Meeples)
	assert.Equal(t, second, pdState(t, b).Journey.Mover)
	_, err = b.MoveDragon(second, West)
	assert.ErrorContains(t, err, "already been")
	_, err = b.MoveDragon(second, East) // (2,0), the dragon tile just placed
	require.NoError(t, err)
	// From (2,0) the dragon has nowhere to go, so the journey ended early.
	s = pdState(t, b)
	assert.Nil(t, s.Journey)
	assert.Equal(t, Coord{2, 0}, *s.Dragon)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.NotEmpty(t, b.ValidMeeplePlacements, "a meeple may go on the dragon's tile")
	assert.True(t, b.Meeples[3].Active, "nothing is eaten on the start tile")
	_, err = b.MoveDragon(first, North)
	assert.ErrorContains(t, err, "isn't moving")
	checkMeeples(t, b)
}

// Six steps, then the meeple step. With two players the movers lap the
// table: first, second, first, second, first, second.
func TestDragonJourneyStopsAfterSixSteps(t *testing.T) {
	b := pdBoard(t, Coord{0, 0}, grid(-2, 2, -2, 2)...)
	first, second := b.Turn.PlayerID, otherPlayer(b)
	addMeeple(b, second, Coord{-2, 0})
	placeDragonTile(t, b, Coord{3, 0})
	steps := []Direction{North, North, West, West, South, South}
	for i, d := range steps {
		s := pdState(t, b)
		require.NotNil(t, s.Journey, "step %d", i)
		want := first
		if i%2 == 1 {
			want = second
		}
		assert.Equal(t, want, s.Journey.Mover, "step %d", i)
		if i == 2 {
			_, err := b.MoveDragon(want, North) // (0,3) is an empty square
			assert.ErrorContains(t, err, "only move onto a tile")
		}
		if i == 3 {
			// Save and reload mid-journey: the reloaded game goes on the same.
			b = reloadBoard(t, b, true)
		}
		_, err := b.MoveDragon(want, d)
		require.NoError(t, err)
	}
	s := pdState(t, b)
	assert.Nil(t, s.Journey)
	assert.Equal(t, Coord{-2, 0}, *s.Dragon)
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Equal(t, 7, b.Players[second].Meeples, "the meeple on the last tile was eaten")
	_, _, err := b.EndTurn()
	require.NoError(t, err)
	assert.Equal(t, second, b.Turn.PlayerID)
}

// With nowhere to go, a dragon tile starts no journey.
func TestDragonWithNowhereToGo(t *testing.T) {
	b := pdBoard(t, Coord{9, 9}, Coord{0, 0}, Coord{9, 9})
	placeDragonTile(t, b, Coord{1, 0})
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.Nil(t, pdState(t, b).Journey)
	assert.Nil(t, b.ValidDragonMoves())
}

// The dragon is off the board until a volcano: a dragon tile then starts
// no journey.
func TestDragonTileBeforeTheDragon(t *testing.T) {
	b := pdGame(t, 1, 1, PrincessDragonExpansionID)
	placed := PlacedTile{Coord: Coord{0, 0}, Tile: pdTiles["pd-volcano-4"]}
	b.Tiles = append(b.Tiles, placed)
	b.tileMap[placed.Coord] = placed
	placeDragonTile(t, b, Coord{1, 0})
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	assert.True(t, pdState(t, b).empty())
}

// A volcano pulls the dragon onto it, starts no journey, and takes no
// meeple.
func TestVolcano(t *testing.T) {
	b := pdBoard(t, Coord{0, 0}, grid(-1, 1, -1, 1)...)
	pid := b.Turn.PlayerID
	rackOf(b, "pd-volcano-1")
	require.NoError(t, b.PlaceTileByID(pid, Coord{2, 0}, "pd-volcano-1", 180))
	assert.Equal(t, PhaseMeeple, b.Turn.Phase)
	s := pdState(t, b)
	assert.Equal(t, Coord{2, 0}, *s.Dragon)
	assert.Nil(t, s.Journey)
	assert.Empty(t, b.ValidMeeplePlacements)
	assert.Empty(t, b.GetValidMeepleSpotsForPlayer())
	assert.ErrorContains(t, b.PlaceMeeple(Coord{2, 0}, 0, pid), "volcano")
	_, _, err := b.EndTurn()
	require.NoError(t, err)
}

// The expansion saves nothing until something happens, and a game without
// it never runs its rules.
func TestPrincessDragonStateOnlyWhenNeeded(t *testing.T) {
	plain := startedBoard(t, 2)
	assert.Nil(t, plain.ExpansionState)
	_, err := plain.MoveDragon(plain.Turn.PlayerID, North)
	assert.Error(t, err)
	assert.Nil(t, plain.ValidDragonMoves())

	// With the expansion, nothing is saved until a dragon tile is set
	// aside or a volcano is placed.
	b := pdBoard(t, Coord{0, 0}, Coord{0, 0})
	require.NoError(t, b.savePrincessDragon(PrincessDragonState{}))
	assert.Nil(t, b.ExpansionState)
}

// Whole games, alone and with the River, at lookaheads 1 and 3.
func TestPrincessDragonWholeGames(t *testing.T) {
	type setup struct {
		lookahead int
		ids       []string
	}
	setups := []setup{
		{1, []string{PrincessDragonExpansionID}},
		{3, []string{PrincessDragonExpansionID}},
		{1, []string{RiverExpansionID, PrincessDragonExpansionID}},
		{1, []string{PrincessDragonExpansionID, RiverExpansionID}},
	}
	n := 15
	if testing.Short() {
		n = 5
	}
	if os.Getenv("TILEENGINE_SOAK") != "" {
		n = 200 // a longer run, by hand: TILEENGINE_SOAK=1 go test -run WholeGames
	}
	pdDragonSteps, pdFairyEvents, pdKnightsRemoved, pdPortalMeeples = 0, 0, 0, 0
	for _, su := range setups {
		for seed := int64(1); seed <= int64(n); seed++ {
			b := pdGame(t, seed, su.lookahead, su.ids...)
			playPD(t, b, seed, func() { checkMeeples(t, b) })
			assert.Equal(t, GameStateFinished, b.State)
			assert.Nil(t, pdState(t, b).Journey)
			assert.Empty(t, pdState(t, b).SetAside, "seed %d", seed)
		}
	}
	assert.Positive(t, pdDragonSteps)
	assert.Positive(t, pdFairyEvents)
	assert.Positive(t, pdKnightsRemoved)
	assert.Positive(t, pdPortalMeeples)
}

package tileengine

import (
	"encoding/json"
	"maps"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A made-up expansion with two kinds of piece: one that counts as two
// meeples, and two that count as three.
var testPieces = []PieceKind{
	{ID: "test-two", PerPlayer: 1, Weight: 2},
	{ID: "test-three", PerPlayer: 2, Weight: 3},
}

func init() {
	RegisterExpansion(&Expansion{ID: "test-pieces", Version: 1,
		Tiles:  map[string]Tile{"pieces": testExtraTile("pieces")},
		Pieces: testPieces,
	})
	RegisterExpansion(&Expansion{ID: "test-pieces-clash", Version: 1,
		Tiles:  map[string]Tile{"pieces-clash": testExtraTile("pieces-clash")},
		Pieces: []PieceKind{{ID: "test-two", PerPlayer: 1, Weight: 1}},
	})
}

func TestPieceKindValidation(t *testing.T) {
	with := func(kinds ...PieceKind) error {
		return ValidateExpansion(&Expansion{ID: "e", Version: 1, Tiles: map[string]Tile{"x": testExtraTile("x")}, Pieces: kinds})
	}
	assert.NoError(t, with())
	assert.NoError(t, with(testPieces...))
	assert.ErrorContains(t, with(PieceKind{PerPlayer: 1, Weight: 2}), "no ID")
	assert.ErrorContains(t, with(PieceKind{ID: "default", PerPlayer: 1, Weight: 2}), "ordinary meeples")
	assert.ErrorContains(t, with(PieceKind{ID: "a", Weight: 2}), "PerPlayer")
	assert.ErrorContains(t, with(PieceKind{ID: "a", PerPlayer: 1, Weight: -1}), "Weight")
	assert.ErrorContains(t, with(testPieces[0], testPieces[0]), "more than once")

	cfg := extraConfig(ExpansionRef{"test-pieces", 1}, ExpansionRef{"test-pieces-clash", 1})
	_, err := NewGame("p1", cfg)
	assert.ErrorContains(t, err, "'test-two' is in both")
}

// A game deals the pieces its expansions add; a game without any has no
// trace of them, in play or in its saves.
func TestPiecesAreDealt(t *testing.T) {
	b := gameWith(t, 1, "test-pieces")
	for _, p := range b.Players {
		assert.Nil(t, p.Supply, "not before the game starts")
	}
	require.NoError(t, b.StartGame())
	for _, p := range b.Players {
		assert.Equal(t, map[string]int{"test-two": 1, "test-three": 2}, p.Supply)
		assert.Equal(t, 7, p.Meeples)
	}

	for _, ids := range [][]string{nil, {"test-extra"}, {RiverExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID}} {
		b := gameWith(t, 1, ids...)
		require.NoError(t, b.StartGame())
		o := b.GetValidPlacementsForPlayer()[heldTile(b).ID][0]
		require.NoError(t, b.PlaceTileByID(b.Turn.PlayerID, o.Coord, heldTile(b).ID, o.Rotations[0]))
		for _, v := range []any{b, b.GameStateResponse(), b.NewGameStateDelta("PlaceTile")} {
			raw, err := json.Marshal(v)
			require.NoError(t, err)
			assert.NotContains(t, string(raw), `"supply"`)
			assert.NotContains(t, string(raw), "validPiecePlacements")
		}
	}
}

// Each kind counts by its weight when players share a feature, in a city, a
// road and a field, during play and at the end. The points stay the same.
func TestPiecesCountByWeight(t *testing.T) {
	const two, three = "test-two", "test-three"
	one := OrdinaryMeeple
	cases := []struct {
		name     string
		p1, p2   []string
		p1s, p2s bool // who scores
	}{
		{"two beats one", []string{two}, []string{one}, true, false},
		{"two ties with two ordinary", []string{two}, []string{one, one}, true, true},
		{"two loses to three ordinary", []string{two}, []string{one, one, one}, false, true},
		{"three loses to two and two ordinary", []string{three}, []string{two, one, one}, false, true},
		{"three ties with two and one", []string{two, one}, []string{three}, true, true},
		{"alone", []string{two}, nil, true, false},
		{"a kind the game doesn't know counts as one", []string{"unknown"}, []string{one}, true, true},
	}
	features := []struct {
		name  string
		build func(b *GameBoard) // a feature through zone at (0,0)
		zone  int
		want  int
		final bool
	}{
		{"finished city", func(b *GameBoard) {
			putTile(b, Coord{0, 0}, testCityCap, "")
			putTile(b, Coord{0, 1}, testCityCap.Rotated(180), "")
		}, 0, 4, false},
		{"finished road", func(b *GameBoard) {
			putTile(b, Coord{0, 0}, testRoadStraight, "")
			putTile(b, Coord{1, 0}, testFog, "")
			putTile(b, Coord{-1, 0}, testFog, "")
		}, 0, 1, false},
		{"open city", func(b *GameBoard) { putTile(b, Coord{0, 0}, testCityCap, "") }, 0, 1, true},
		{"open road", func(b *GameBoard) { putTile(b, Coord{0, 0}, testRoadStraight, "") }, 0, 1, true},
		{"field", func(b *GameBoard) {
			putTile(b, Coord{0, 0}, testCityCap, "")
			putTile(b, Coord{0, 1}, testCityCap.Rotated(180), "")
		}, 1, 3, true},
	}
	for _, f := range features {
		for _, c := range cases {
			t.Run(f.name+"/"+c.name, func(t *testing.T) {
				b := fogBoardWith(t, "test-pieces")
				f.build(b)
				for id, types := range map[string][]string{"p1": c.p1, "p2": c.p2} {
					for _, typ := range types {
						b.Meeples = append(b.Meeples, &Meeple{PlayerID: id, Coord: Coord{0, 0}, ZoneIndex: f.zone, Type: typ, Active: true})
					}
				}
				var events []ScoringEvent
				if f.final {
					events = b.ScoreIncompleteFeatures()
				} else {
					events = b.ScoreCompletedFeatures()
				}
				got := map[string]int{}
				for _, e := range events {
					got[e.GetPlayerID()] += e.GetPoints()
				}
				want := map[string]int{}
				if c.p1s {
					want["p1"] = f.want
				}
				if c.p2s {
					want["p2"] = f.want
				}
				assert.Equal(t, want, got)
			})
		}
	}
}

// pieceTurn is a started game with test-pieces on, and any other
// expansions, whose current player has just placed a field tile.
func pieceTurn(t *testing.T, ids ...string) (b *GameBoard, pid string) {
	t.Helper()
	b = gameWith(t, 1, append([]string{"test-pieces"}, ids...)...)
	require.NoError(t, b.StartGame())
	pid = b.Turn.PlayerID
	rackOf(b, "tile-B") // a monastery (zone 0) in a field (zone 1)
	require.NoError(t, b.PlaceTileByID(pid, Coord{0, 0}, "tile-B", 0))
	return b, pid
}

func TestPlacePiece(t *testing.T) {
	b, pid := pieceTurn(t)
	other := otherPlayer(b)
	assert.ErrorContains(t, b.PlacePiece(other, "test-two", Coord{0, 0}, 0), "not your turn")
	assert.ErrorContains(t, b.PlacePiece(pid, "nothing", Coord{0, 0}, 0), "no piece of kind 'nothing'")
	assert.ErrorContains(t, b.PlacePiece(pid, "", Coord{0, 0}, 0), "no piece of kind")
	assert.Error(t, b.PlacePiece(pid, "test-two", Coord{0, 0}, 9))
	assert.Error(t, b.PlacePiece(pid, "test-two", Coord{5, 5}, 0))

	require.NoError(t, b.CanPlacePieceAt(pid, "test-two", Coord{0, 0}, 0))
	require.NoError(t, b.PlacePiece(pid, "test-two", Coord{0, 0}, 0))
	assert.Equal(t, &Meeple{PlayerID: pid, Coord: Coord{0, 0}, ZoneIndex: 0, Type: "test-two", Active: true}, b.Meeples[0])
	assert.Equal(t, map[string]int{"test-two": 0, "test-three": 2}, b.Players[pid].Supply)
	assert.Equal(t, 7, b.Players[pid].Meeples, "no ordinary meeple used")
	assert.Equal(t, 1, b.Players[other].Supply["test-two"], "each player has their own")
	assert.Equal(t, PhaseScore, b.Turn.Phase)
	assert.Error(t, b.PlaceMeeple(Coord{0, 0}, 1, pid), "one piece a turn")

	// The kind OrdinaryMeeple is PlaceMeeple.
	b, pid = pieceTurn(t)
	require.NoError(t, b.PlacePiece(pid, OrdinaryMeeple, Coord{0, 0}, 0))
	assert.Equal(t, OrdinaryMeeple, b.Meeples[0].Type)
	assert.Equal(t, 6, b.Players[pid].Meeples)
}

// Each list follows its own supply: special pieces are offered to a player
// with no ordinary meeples left, and the other way round.
func TestValidPiecePlacements(t *testing.T) {
	b, pid := pieceTurn(t)
	here := []MeepleSpot{spot(0, 0, 0), spot(0, 0, 1)}
	assert.Equal(t, map[string][]MeepleSpot{"test-two": here, "test-three": here}, b.ValidPiecePlacements())
	r := b.GameStateResponse()
	assert.Equal(t, b.ValidPiecePlacements(), r.PiecePlacements)
	assert.Equal(t, r.PiecePlacements, r.GameStateResponse().PiecePlacements, "kept by a response of a response")
	assert.Nil(t, b.PiecePlacements, "kept off the board itself")

	b.Players[pid].Meeples = 0
	b.Players[pid].Supply["test-three"] = 0
	assert.Empty(t, b.GetValidMeeplePlacementsForPlayer())
	assert.Empty(t, b.GetValidMeepleSpotsForPlayer())
	assert.Equal(t, map[string][]MeepleSpot{"test-two": here}, b.ValidPiecePlacements())
	assert.ErrorContains(t, b.PlaceMeeple(Coord{0, 0}, 0, pid), "no meeples left")
	assert.ErrorContains(t, b.PlacePiece(pid, "test-three", Coord{0, 0}, 0), "no piece of kind 'test-three' left")

	b.Players[pid].Meeples = 1
	b.Players[pid].Supply["test-two"] = 0
	assert.Nil(t, b.ValidPiecePlacements())
	assert.Equal(t, []int{0, 1}, b.GetValidMeeplePlacementsForPlayer())

	b.Players[pid].Supply["test-two"] = 1
	require.NoError(t, b.PlacePiece(pid, "test-two", Coord{0, 0}, 0))
	assert.Nil(t, b.ValidPiecePlacements(), "the meeple step is over")
}

// However a piece leaves the board, it goes back to its own supply.
func TestPiecesGoHomeToTheirOwnSupply(t *testing.T) {
	setUp := func(b *GameBoard, id string) {
		b.Config.Expansions = append(b.Config.Expansions, ExpansionRef{"test-pieces", 1})
		for _, p := range b.Players {
			p.Supply = map[string]int{"test-two": 1, "test-three": 2}
		}
		b.Players[id].Supply["test-two"] = 0
	}
	check := func(t *testing.T, b *GameBoard, id string, meeples int) {
		t.Helper()
		assert.Equal(t, 1, b.Players[id].Supply["test-two"])
		assert.Equal(t, meeples, b.Players[id].Meeples)
	}

	t.Run("scoring", func(t *testing.T) {
		b := fogBoard(t)
		setUp(b, "p1")
		putTile(b, Coord{0, 0}, testCityCap, "")
		putTile(b, Coord{0, 1}, testCityCap.Rotated(180), "")
		b.Meeples = append(b.Meeples, &Meeple{PlayerID: "p1", Coord: Coord{0, 0}, Type: "test-two", Active: true})
		meeples := b.Players["p1"].Meeples
		require.Len(t, b.ScoreCompletedFeatures(), 1)
		check(t, b, "p1", meeples)
	})
	t.Run("dragon", func(t *testing.T) {
		b := pdBoard(t, Coord{0, 0}, grid(-1, 1, -1, 1)...)
		first := b.Turn.PlayerID
		setUp(b, first)
		b.Meeples = append(b.Meeples, &Meeple{PlayerID: first, Coord: Coord{1, 0}, Type: "test-two", Active: true})
		placeDragonTile(t, b, Coord{2, 0})
		eaten, err := b.MoveDragon(first, East)
		require.NoError(t, err)
		assert.Equal(t, []int{0}, eaten)
		check(t, b, first, 7)
	})
	t.Run("princess", func(t *testing.T) {
		b, first, second := princessBoard(t)
		setUp(b, second)
		b.Meeples[0].Type = "test-two"
		b.Players[second].Meeples = 7
		rackOf(b, "pd-princess-3")
		require.NoError(t, b.PlaceTileByID(first, Coord{-1, 0}, "pd-princess-3", 0))
		require.NoError(t, b.PrincessRemoveKnight(first, 0))
		check(t, b, second, 7)
	})
}

// A replay step made after PlacePiece names the new piece, wherever it
// went, as one made after PlaceMeeple does.
func TestReplayStepNamesThePiece(t *testing.T) {
	b, pid := pieceTurn(t, "test-anywhere")
	require.NoError(t, b.PlacePiece(pid, "test-two", Coord{0, 0}, 0))
	d := b.NewGameStateDelta("PlacePiece")
	require.NotNil(t, d.PlacedMeeple)
	assert.Equal(t, "test-two", d.PlacedMeeple.Type)
	assert.Nil(t, d.PlacedTile)
	assert.Equal(t, 0, d.Players[pid].Supply["test-two"])
	_, _, err := b.EndTurn()
	require.NoError(t, err)

	// On a tile placed earlier, as through a magic portal.
	pid = b.Turn.PlayerID
	rackOf(b, "tile-B")
	require.NoError(t, b.PlaceTileByID(pid, Coord{1, 0}, "tile-B", 0))
	require.Contains(t, b.ValidPiecePlacements()["test-three"], spot(0, 0, 1), "the first tile's field is free")
	require.NoError(t, b.PlacePiece(pid, "test-three", Coord{0, 0}, 1))
	d = b.NewGameStateDelta("PlacePiece")
	require.NotNil(t, d.PlacedMeeple)
	assert.Equal(t, Meeple{PlayerID: pid, Coord: Coord{0, 0}, ZoneIndex: 1, Type: "test-three", Active: true}, *d.PlacedMeeple)
}

// checkPieces checks that every player's pieces, in hand and on the board,
// add up to what they started with, kind by kind.
func checkPieces(t *testing.T, b *GameBoard) {
	t.Helper()
	want := map[string]int{OrdinaryMeeple: b.Config.MeeplesPerPlayer + b.extraMeeples()}
	for _, k := range b.pieceKinds() {
		want[k.ID] = k.PerPlayer
	}
	for id, p := range b.Players {
		got := map[string]int{OrdinaryMeeple: p.Meeples}
		maps.Copy(got, p.Supply)
		for _, m := range b.Meeples {
			if m.Active && m.PlayerID == id {
				got[m.Type]++
			}
		}
		require.Equal(t, want, got, "%s's pieces", id)
	}
}

// Over whole games with every mix of the built-in expansions, saved and
// loaded part-way, ValidPiecePlacements lists exactly what PlacePiece
// accepts, and no piece is ever lost or gained.
func TestPiecesOverWholeGames(t *testing.T) {
	builtIn := []string{RiverExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID}
	placed := map[string]int{}
	for mask := 0; mask < 1<<len(builtIn); mask++ {
		ids := []string{"test-pieces"}
		for i, id := range builtIn {
			if mask&(1<<i) != 0 {
				ids = append(ids, id)
			}
		}
		for seed := int64(0); seed < 3; seed++ {
			b := gameWith(t, seed, ids...)
			require.NoError(t, b.StartGame())
			mv := rand.New(rand.NewSource(seed))
			for steps := 0; b.State == GameStatePlaying; steps++ {
				require.Less(t, steps, 2000)
				if steps%40 == 39 {
					b = reloadBoard(t, b, true)
				}
				pid := b.Turn.PlayerID
				switch b.Turn.Phase {
				case PhaseDragon:
					moves := b.ValidDragonMoves()
					_, err := b.MoveDragon(pdState(t, b).Journey.Mover, moves[mv.Intn(len(moves))])
					require.NoError(t, err)
				case PhaseSwampMan:
					_, err := b.AutoPlaceSwampMan()
					require.NoError(t, err)
				case PhasePlace:
					held := heldTile(b)
					opts := b.GetValidPlacementsForPlayer()[held.ID]
					if len(opts) == 0 {
						_, _, err := b.DiscardUnplayableTile(pid, held.ID)
						require.NoError(t, err)
						continue
					}
					o := opts[mv.Intn(len(opts))]
					require.NoError(t, b.PlaceTileByID(pid, o.Coord, held.ID, o.Rotations[mv.Intn(len(o.Rotations))]))
				case PhaseMeeple:
					valid := b.ValidPiecePlacements()
					for _, k := range testPieces {
						want := acceptedFor(b, k.ID)
						require.Equal(t, want, valid[k.ID], "%v seed %d: %s", ids, seed, k.ID)
					}
					var kinds []string
					for _, k := range testPieces {
						if len(valid[k.ID]) > 0 {
							kinds = append(kinds, k.ID)
						}
					}
					if len(kinds) > 0 && mv.Intn(2) == 0 {
						kind := kinds[mv.Intn(len(kinds))]
						s := valid[kind][mv.Intn(len(valid[kind]))]
						require.NoError(t, b.PlacePiece(pid, kind, s.Coord, s.ZoneIndex))
						placed[kind]++
					} else if spots := b.GetValidMeepleSpotsForPlayer(); len(spots) > 0 && mv.Intn(2) == 0 {
						s := spots[mv.Intn(len(spots))]
						require.NoError(t, b.PlaceMeeple(s.Coord, s.ZoneIndex, pid))
					}
					checkPieces(t, b)
					_, _, err := b.EndTurn()
					require.NoError(t, err)
				}
				checkPieces(t, b)
			}
		}
	}
	for _, k := range testPieces {
		assert.Greater(t, placed[k.ID], 30, k.ID)
	}
}

// acceptedFor lists the spots CanPlacePieceAt accepts for one of the
// current player's pieces, in the order ValidPiecePlacements gives them.
func acceptedFor(b *GameBoard, kind string) []MeepleSpot {
	if b.LastPlacedTile == nil {
		return nil
	}
	last := *b.LastPlacedTile
	tiles := []Coord{last}
	for _, p := range b.Tiles {
		if p.Coord != last {
			tiles = append(tiles, p.Coord)
		}
	}
	var out []MeepleSpot
	for _, c := range tiles {
		for zi := range b.tileMap[c].Tile.Zones {
			if b.CanPlacePieceAt(b.Turn.PlayerID, kind, c, zi) == nil {
				out = append(out, MeepleSpot{Coord: c, ZoneIndex: zi})
			}
		}
	}
	return out
}

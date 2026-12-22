// Command random plays a whole game of random legal moves on the starter
// tiles and prints the finished board and the scores.
//
//	go run ./examples/random -players 3 -seed 7
//	go run ./examples/random -players 3 -seed 7 -expansions river
//	go run ./examples/random -players 3 -seed 7 -expansions princess-dragon
//	go run ./examples/random -players 3 -seed 7 -expansions smelly-swamp-man
//	go run ./examples/random -players 3 -seed 7 -expansions inns-cathedrals
//	go run ./examples/random -players 3 -seed 7 -expansions traders-builders
//	go run ./examples/random -players 3 -seed 7 -expansions hills-sheep
//	go run ./examples/random -players 3 -seed 7 -expansions big-top
//	go run ./examples/random -players 3 -seed 7 -expansions abbey-mayor
//	go run ./examples/random -players 3 -seed 7 -expansions bridges-castles-bazaars
//	go run ./examples/random -players 3 -seed 7 -expansions count-king-robber
//	go run ./examples/random -players 3 -seed 7 -expansions river-two
//	go run ./examples/random -players 3 -seed 7 -expansions tower
//	go run ./examples/random -players 3 -seed 7 -expansions siege-defense
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"

	"github.com/lukio3/tileengine"
)

func main() {
	players := flag.Int("players", 2, "number of players (2-5)")
	seed := flag.Int64("seed", 1, "random seed")
	expansions := flag.String("expansions", "", "comma-separated expansions to switch on, from: "+strings.Join(tileengine.GetAllExpansionIDs(), ", "))
	flag.Parse()

	names := []string{"Ada", "Grace", "Alan", "Hedy", "Katherine"}
	if *players < 2 || *players > len(names) {
		fmt.Fprintln(os.Stderr, "players must be 2-5")
		os.Exit(2)
	}

	rng := rand.New(rand.NewSource(*seed))
	cfg := tileengine.DefaultGameConfig()
	if *expansions != "" {
		for _, id := range strings.Split(*expansions, ",") {
			e, err := tileengine.GetExpansion(strings.TrimSpace(id))
			must(err)
			cfg.Expansions = append(cfg.Expansions, e.Ref())
		}
	}
	b, err := tileengine.NewGame("p0", cfg)
	must(err)
	b.SetRNG(rand.New(rand.NewSource(*seed)))
	for i := 0; i < *players; i++ {
		must(b.AddPlayer(fmt.Sprintf("p%d", i), names[i]))
	}
	must(b.StartGame())

	for b.State == tileengine.GameStatePlaying {
		// An expansion may be waiting for someone's choice.
		if b.Turn.Phase == tileengine.PhaseStep {
			moves := b.ValidMoves()
			_, _, err := b.DoMove(moves[rng.Intn(len(moves))])
			must(err)
			continue
		}
		// Or a turn went on from one to its meeple step.
		if b.Turn.Phase == tileengine.PhaseMeeple {
			finishTurn(b, rng)
			continue
		}
		pid := b.Turn.PlayerID
		// An expansion may have something else to do with the turn. With no
		// tile left in the rack, that is all there is.
		rack := b.Players[pid].TileRack
		if moves := b.ValidMoves(); len(moves) > 0 && (len(rack) == 0 || rng.Intn(20) == 0) {
			_, _, err := b.DoMove(moves[rng.Intn(len(moves))])
			must(err)
			continue
		}
		held := rack[0].ID
		options := b.GetValidPlacementsForPlayer()[held]
		if len(options) == 0 {
			_, _, err := b.DiscardUnplayableTile(pid, held) // fits nowhere: swap it, or pass if the bag is empty
			must(err)
			continue
		}
		spot := options[rng.Intn(len(options))]
		must(b.PlaceTileByID(pid, spot.Coord, held, spot.Rotations[rng.Intn(len(spot.Rotations))]))

		// The princess and dragon expansion: whoever's go it is moves the
		// dragon one step at a time, until its journey is over.
		for b.Turn.Phase == tileengine.PhaseDragon {
			state, err := b.PrincessDragon()
			must(err)
			moves := b.ValidDragonMoves()
			_, err = b.MoveDragon(state.Journey.Mover, moves[rng.Intn(len(moves))])
			must(err)
		}

		// The Smelly Swamp Man: after a fog tile (or when he is waiting for
		// this player), he must be put on an open city or road first.
		if b.Turn.Phase == tileengine.PhaseSwampMan {
			spots := b.ValidSwampManSpots()
			must(b.PlaceSwampMan(pid, spots[rng.Intn(len(spots))]))
		}

		if b.Turn.Phase == tileengine.PhaseMeeple {
			finishTurn(b, rng)
		}
	}

	printBoard(b)
	printScores(b)
}

// finishTurn takes a random meeple step, or none, and ends the turn.
func finishTurn(b *tileengine.GameBoard, rng *rand.Rand) {
	pid := b.Turn.PlayerID
	knights, fairy, swamp := b.ValidPrincessRemovals(), b.ValidFairyMoves(), b.ValidSwampManMoves()
	// Another piece of an expansion's, such as a big meeple or a shepherd,
	// may go down instead of an ordinary one.
	pieces := b.ValidPiecePlacements()
	var kinds []string
	for id := range pieces {
		kinds = append(kinds, id)
	}
	sort.Strings(kinds) // so the same seed plays the same game
	switch {
	case len(swamp) > 0 && rng.Float64() < 0.5:
		must(b.MoveSwampMan(pid, swamp[rng.Intn(len(swamp))]))
	case len(knights) > 0 && rng.Float64() < 0.5:
		must(b.PrincessRemoveKnight(pid, knights[rng.Intn(len(knights))]))
	case len(fairy) > 0 && rng.Float64() < 0.1:
		must(b.MoveFairy(pid, fairy[rng.Intn(len(fairy))]))
	case len(kinds) > 0 && rng.Float64() < 0.1:
		kind := kinds[rng.Intn(len(kinds))]
		s := pieces[kind][rng.Intn(len(pieces[kind]))]
		must(b.PlacePiece(pid, kind, s.Coord, s.ZoneIndex))
	default:
		// With a magic portal, a meeple may go on any tile in play.
		if spots := b.ValidMeepleSpots; len(spots) > 0 {
			if rng.Float64() < 0.35 {
				s := spots[rng.Intn(len(spots))]
				must(b.PlaceMeeple(s.Coord, s.ZoneIndex, pid))
			}
		} else if zones := b.GetValidMeeplePlacementsForPlayer(); len(zones) > 0 && rng.Float64() < 0.35 {
			must(b.PlaceMeeple(*b.LastPlacedTile, zones[rng.Intn(len(zones))], pid))
		}
	}
	// Whatever else an expansion offers instead of a meeple, or along with
	// the one just placed.
	for moves := b.ValidMoves(); len(moves) > 0 && rng.Float64() < 0.5; moves = b.ValidMoves() {
		_, _, err := b.DoMove(moves[rng.Intn(len(moves))])
		must(err)
	}
	_, _, err := b.EndTurn()
	must(err)
}

// printBoard draws one character per tile: M monastery, C city, ~ river,
// + road, . field. With the princess and dragon expansion, D marks the
// dragon, F the fairy and V a volcano. With the Smelly Swamp Man, S marks his
// tile and # a fog tile. With inns and cathedrals, I marks a tile with an inn
// and K one with a cathedral. T is a town hall.
func printBoard(b *tileengine.GameBoard) {
	state, err := b.PrincessDragon()
	must(err)
	swampMan, err := b.SwampMan()
	must(err)
	minX, maxX, minY, maxY := 0, 0, 0, 0
	at := map[tileengine.Coord]tileengine.Tile{}
	for _, p := range b.Tiles {
		at[p.Coord] = p.Tile
		minX, maxX = min(minX, p.Coord.X), max(maxX, p.Coord.X)
		minY, maxY = min(minY, p.Coord.Y), max(maxY, p.Coord.Y)
	}
	for y := maxY; y >= minY; y-- { // north at the top
		var row strings.Builder
		for x := minX; x <= maxX; x++ {
			c := tileengine.Coord{X: x, Y: y}
			t, ok := at[c]
			switch {
			case swampMan.At != nil && swampMan.At.Coord == c:
				row.WriteString("S")
			case ok && t.ID == tileengine.SmellySwampManFogTileID:
				row.WriteString("#")
			case state.Dragon != nil && *state.Dragon == c:
				row.WriteString("D")
			case state.Fairy != nil && *state.Fairy == c:
				row.WriteString("F")
			case ok && tileengine.PrincessDragonSymbol(t.ID) == tileengine.SymbolVolcano:
				row.WriteString("V")
			default:
				row.WriteString(symbol(t, ok))
			}
		}
		fmt.Println(row.String())
	}
	fmt.Println()
}

func symbol(t tileengine.Tile, ok bool) string {
	if !ok {
		return " "
	}
	has := map[tileengine.Feature]bool{}
	marked := map[tileengine.BonusType]bool{}
	for _, z := range t.Zones {
		has[z.Type] = true
		if z.Bonus != nil {
			marked[z.Bonus.Type] = true
		}
	}
	switch {
	case has[tileengine.FeatureTownHall]:
		return "T"
	case marked[tileengine.BonusCathedral]:
		return "K"
	case marked[tileengine.BonusInn]:
		return "I"
	case has[tileengine.FeatureMonastery]:
		return "M"
	case has[tileengine.FeatureCity]:
		return "C"
	case has[tileengine.FeatureRiver]:
		return "~"
	case has[tileengine.FeatureRoad]:
		return "+"
	}
	return "."
}

func printScores(b *tileengine.GameBoard) {
	ids := append([]string(nil), b.Order...)
	sort.Slice(ids, func(i, j int) bool { return b.Players[ids[i]].TotalScore > b.Players[ids[j]].TotalScore })
	for _, id := range ids {
		p := b.Players[id]
		fmt.Printf("%-10s %3d  (%d during play)\n", p.Name, p.TotalScore, p.InGameScore)
	}
	var winners []string
	for _, id := range b.Winners {
		winners = append(winners, b.Players[id].Name)
	}
	fmt.Println("\nWinner:", strings.Join(winners, " & "))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

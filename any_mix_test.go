package tileengine

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/require"
)

// everyExpansion lists the package's own expansions.
var everyExpansion = []string{
	RiverExpansionID, RiverTwoExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID,
	InnsCathedralsExpansionID, TradersBuildersExpansionID, HillsSheepExpansionID, BigTopExpansionID,
	AbbeyMayorExpansionID, BridgesCastlesExpansionID, CountKingExpansionID, TowerExpansionID, SiegeExpansionID,
}

// Whole random games with any mix of the expansions, in any order and with any
// number of players: every one ends, saves and loads on the way, and loses no
// piece.
func TestAnyMixOfExpansions(t *testing.T) {
	for seed := int64(0); seed < soak(16, 600); seed++ {
		mv := rand.New(rand.NewSource(seed))
		ids := append([]string(nil), everyExpansion...)
		mv.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
		if seed%4 > 0 { // every fourth has them all
			ids = ids[:2+mv.Intn(len(ids)-2)]
		}
		players := 2 + int(seed/4)%4
		t.Run(fmt.Sprintf("%d players %v", players, ids), func(t *testing.T) {
			t.Parallel()
			b := gameWith(t, seed, ids...)
			for i := 3; i <= players; i++ {
				require.NoError(t, b.AddPlayer(fmt.Sprintf("p%d", i), "Player"))
			}
			require.NoError(t, b.StartGame())
			playOut(t, b, mv, nil)
		})
	}
}

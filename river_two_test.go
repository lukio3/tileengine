package tileengine

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRiverTwoTiles(t *testing.T) {
	checkTiles(t, RiverTwoExpansion(), map[string]string{
		riverTwoSpringID: "FFRF river:S field:NESW",
		riverForkID:      "RRRF river:NES field:NSW field:NE field:ES",
		"river-two-01":   "FFRR river:SW field:NESW field:SW",
		"river-two-02":   "CRRC city:NW+shield river:ES field:ES>0 field:ES",
		"river-two-03":   "RRRR river:NS road:EW field:NW field:NE field:ES field:SW",
		"river-two-04":   "RCRC river:NS city:EW field:NS>1 field:NS>1",
		"river-two-05":   "RFFR river:NW field:NW field:NESW",
		"river-two-06":   "RRRR river:SW road:NE field:NE field:NESW field:SW",
		"river-two-07":   "CRRR city:N river:EW road:S field:W>0 field:E>0 field:SW field:ES",
		"river-two-08":   "FRFR monastery: river:EW field:NEW field:ESW",
		"river-two-09":   "CFRF city:N river:S field:SW>0 field:ES>0",
		riverTwoLakeID:   "RFFF river:N field:NESW",
	})
}

func TestTheForkIsDealtFirst(t *testing.T) {
	b := gameWith(t, 1, RiverTwoExpansionID)
	b.State = GameStateWaiting
	require.NoError(t, riverDeal(b))
	assert.Equal(t, riverForkID, b.DrawPile[0])
	assert.Equal(t, riverTwoLakeID, b.DrawPile[10])
	spring, _ := b.TileAt(Coord{0, 0})
	assert.Equal(t, riverTwoSpringID, spring.Tile.ID)
	assert.Equal(t, []riverEnd{{at: Coord{1, 0}, heading: East}}, openRiverEnds(b))

	// Both rivers make one, whichever comes first.
	for _, ids := range [][]string{{RiverExpansionID, RiverTwoExpansionID}, {RiverTwoExpansionID, RiverExpansionID}} {
		b := gameWith(t, 1, ids...)
		before := len(b.DrawPile)
		require.NoError(t, riverDeal(b))
		pile := slices.Clone(b.DrawPile)
		require.NoError(t, riverDeal(b))
		assert.Equal(t, pile, b.DrawPile, "dealing it again changes nothing")
		assert.Len(t, b.Tiles, 1)
		assert.Len(t, pile, before-3, "the spring laid, and a spring and a lake left out")
		assert.Equal(t, riverForkID, pile[0])
		assert.Equal(t, riverTwoLakeID, pile[20])
		assert.NotContains(t, pile, riverLakeID)
		assert.NotContains(t, pile, riverTwoSpringID)
	}
}

func TestTheRiverForks(t *testing.T) {
	b := gameWith(t, 1, RiverTwoExpansionID)
	require.NoError(t, riverDeal(b))
	tile := func(id string, r int) Tile { return riverTwoTiles[id].Rotated(r) }
	assert.True(t, canGo(b, 1, 0, tile(riverForkID, 0)) == false, "it must take the river in")
	fork := tile(riverForkID, 90) // in from the west, out to the east and south
	require.True(t, canGo(b, 1, 0, fork))
	putTile(b, Coord{1, 0}, fork, "")
	assert.ElementsMatch(t, []riverEnd{{Coord{2, 0}, East, straight}, {Coord{1, -1}, South, turnRight}}, openRiverEnds(b))

	assert.True(t, canGo(b, 2, 0, tile("river-two-01", 0)), "that arm may bend right")
	assert.False(t, canGo(b, 1, -1, tile("river-two-05", 0)), "but this one has: it can't go west")
	assert.True(t, canGo(b, 1, -1, tile("river-two-05", 90)), "nor may it do anything but bend left")
	putTile(b, Coord{1, -1}, tile("river-two-05", 90), "")
	assert.False(t, canGo(b, 2, 0, tile("river-two-01", 0)), "into the other arm")
	assert.True(t, canGo(b, 2, 0, tile("river-two-01", 90)))
	putTile(b, Coord{2, 0}, tile(riverTwoLakeID, 270), "")
	assert.Len(t, openRiverEnds(b), 1)
	putTile(b, Coord{2, -1}, tile(riverTwoLakeID, 270), "")
	assert.Empty(t, openRiverEnds(b))
}

func TestRiverTwoWholeGames(t *testing.T) {
	closed := 0
	for _, ids := range [][]string{
		{RiverTwoExpansionID},
		{RiverExpansionID, RiverTwoExpansionID, CountKingExpansionID},
		{RiverTwoExpansionID, PrincessDragonExpansionID, SmellySwampManExpansionID, AbbeyMayorExpansionID, BridgesCastlesExpansionID, CountKingExpansionID},
	} {
		for seed := int64(1); seed <= soak(10, 100); seed++ {
			b := pdGame(t, seed, 1, ids...)
			playOut(t, b, rand.New(rand.NewSource(seed)), nil)
			land := false
			for _, placed := range b.Tiles {
				if placed.PlacedBy == "" {
					continue
				}
				if riverZone(placed.Tile) < 0 {
					land = true
				} else {
					require.False(t, land, "no land before the river is done")
				}
			}
			if len(openRiverEnds(b)) == 0 {
				closed++
			}
		}
	}
	assert.Positive(t, closed)
}

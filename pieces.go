package tileengine

import (
	"fmt"
	"slices"
)

// OrdinaryMeeple is the Meeple.Type of the meeples every player has
// (GameConfig.MeeplesPerPlayer of them, counted in Player.Meeples). The
// other types are the IDs of the PieceKinds a game's expansions add.
const OrdinaryMeeple = "default"

// PieceKind is a kind of meeple an expansion gives each player, beside
// their ordinary ones, such as a big meeple that counts as two. Unless the
// kind says otherwise it follows every rule an ordinary meeple does: it
// claims the same features, is sent home by the same things, and earns the
// same points. Only its strength when players share a feature differs.
//
// Each player's pieces in hand are in Player.Supply, by kind. PlacePiece
// puts one on the board as a Meeple with the kind's ID as its Type, and
// when it comes home it goes back to Supply, not to Player.Meeples.
type PieceKind struct {
	// ID names the kind, for example "big". It is saved with each piece, so
	// it must not change once games have been played with it.
	ID string
	// PerPlayer is how many each player starts with, from 1.
	PerPlayer int
	// Weight is how many ordinary meeples one counts as when working out
	// who has the most in a feature. It doesn't change the points. With 0 its
	// owner scores only when nobody there has more.
	Weight int
	// Bystander makes a kind take no part in scoring the feature it stands
	// on, though the feature counts as occupied all the same.
	Bystander bool
	// Strength, if set, gives the strength of one piece in place of Weight,
	// for a kind whose strength can change.
	Strength func(gb *GameBoard, m *Meeple) int
	// Features are the features it may go on, or nil for all that an
	// ordinary meeple may.
	Features []Feature
	// Joins lets it go on a feature that other meeples already stand on.
	Joins bool
	// Check, if set, has the last word on whether playerID may put one on
	// group, for a kind with rules of its own. Return an error to refuse. It
	// must not change the board.
	Check func(gb *GameBoard, playerID string, group *FeatureGroup) error
}

// ordinaryRules reports whether k may go exactly where an ordinary meeple
// may.
func (k PieceKind) ordinaryRules() bool {
	return k.Features == nil && !k.Joins && k.Check == nil
}

// validatePieceKinds checks the pieces an expansion declares.
func validatePieceKinds(kinds []PieceKind) error {
	seen := make(map[string]bool, len(kinds))
	for _, k := range kinds {
		switch {
		case k.ID == "":
			return fmt.Errorf("a piece kind has no ID")
		case k.ID == OrdinaryMeeple:
			return fmt.Errorf("piece kind '%s': the name is taken by ordinary meeples", k.ID)
		case seen[k.ID]:
			return fmt.Errorf("piece kind '%s' is listed more than once", k.ID)
		case k.PerPlayer < 1:
			return fmt.Errorf("piece kind '%s': PerPlayer must be 1 or more, not %d", k.ID, k.PerPlayer)
		case k.Weight < 0:
			return fmt.Errorf("piece kind '%s': Weight must be 0 or more, not %d", k.ID, k.Weight)
		}
		seen[k.ID] = true
	}
	return nil
}

// pieceKinds lists the kinds the game's expansions add, in the order the
// game lists its expansions. Like actingRules, it is empty for a game whose
// expansions can't be found.
func (gb *GameBoard) pieceKinds() []PieceKind {
	expansions, err := gameExpansions(gb.Config)
	if err != nil {
		return nil
	}
	var kinds []PieceKind
	for _, e := range expansions {
		kinds = append(kinds, e.Pieces...)
	}
	return kinds
}

// dealPieces gives every player the pieces and extra meeples the game's
// expansions add.
func (gb *GameBoard) dealPieces() {
	for _, p := range gb.Players {
		p.Meeples += gb.extraMeeples()
	}
	kinds := gb.pieceKinds()
	if len(kinds) == 0 {
		return
	}
	for _, p := range gb.Players {
		p.Supply = make(map[string]int, len(kinds))
		for _, k := range kinds {
			p.Supply[k.ID] = k.PerPlayer
		}
	}
}

// extraMeeples is how many ordinary meeples the game's expansions add to
// each player's.
func (gb *GameBoard) extraMeeples() int {
	expansions, err := gameExpansions(gb.Config)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range expansions {
		n += e.ExtraMeeples
	}
	return n
}

// meepleStrength adds up each player's active meeples in group for the
// majority: an ordinary meeple, or one of a kind the game doesn't know,
// counts 1, and any other counts its kind's Weight.
func (gb *GameBoard) meepleStrength(group *FeatureGroup) map[string]int {
	strength := map[string]int{}
	for _, m := range group.Meeples {
		if !m.Active {
			continue
		}
		if k, ok := gb.pieceKind(m.Type); ok && k.Bystander {
			continue
		}
		strength[m.PlayerID] += gb.strengthOf(m)
	}
	return strength
}

// strengthOf is how many ordinary meeples m counts as.
func (gb *GameBoard) strengthOf(m *Meeple) int {
	if m.Type == OrdinaryMeeple {
		return 1
	}
	if k, ok := gb.pieceKind(m.Type); ok {
		if k.Strength != nil {
			return k.Strength(gb, m)
		}
		return k.Weight
	}
	return 1
}

// pieceKind finds the kind with this ID among those the game's expansions
// add.
func (gb *GameBoard) pieceKind(id string) (PieceKind, bool) {
	for _, k := range gb.pieceKinds() {
		if k.ID == id {
			return k, true
		}
	}
	return PieceKind{}, false
}

// inHand is how many pieces of this kind the player has left to place.
func (p *Player) inHand(kind string) int {
	if kind == OrdinaryMeeple {
		return p.Meeples
	}
	return p.Supply[kind]
}

// sendHome takes m off the board and gives it back to its owner, to
// whichever supply it came from.
func (gb *GameBoard) sendHome(m *Meeple) {
	m.Active = false
	if owner, ok := gb.Players[m.PlayerID]; ok {
		if _, special := owner.Supply[m.Type]; special {
			owner.Supply[m.Type]++
		} else {
			owner.Meeples++
		}
	}
	for _, r := range gb.actingRules() {
		if r.PieceHome != nil {
			r.PieceHome(gb, m)
		}
	}
}

// CanPlacePieceAt is CanPlaceMeepleAt for a piece of any kind: the ID of a
// PieceKind one of the game's expansions adds, or OrdinaryMeeple. Each needs
// one of its own kind in hand, and a kind may have rules of its own.
func (gb *GameBoard) CanPlacePieceAt(playerID, kind string, coord Coord, zoneIndex int) error {
	if !gb.IsPlayersTurn(playerID) {
		return fmt.Errorf("not your turn")
	}
	if gb.Turn.Phase != PhaseMeeple {
		return fmt.Errorf("not in meeple phase")
	}

	player, ok := gb.Players[playerID]
	if !ok {
		return fmt.Errorf("invalid player ID")
	}
	if player.inHand(kind) <= 0 {
		if kind == OrdinaryMeeple {
			return fmt.Errorf("no meeples left")
		}
		if _, known := player.Supply[kind]; !known {
			return fmt.Errorf("this game has no piece of kind '%s'", kind)
		}
		return fmt.Errorf("no piece of kind '%s' left", kind)
	}
	k := PieceKind{ID: kind}
	if kind != OrdinaryMeeple {
		k, _ = gb.pieceKind(kind)
	}
	return gb.canClaim(playerID, k, coord, zoneIndex)
}

// PlacePiece is PlaceMeeple for a piece of any kind: the ID of a PieceKind
// one of the game's expansions adds, or OrdinaryMeeple. Like PlaceMeeple it
// ends the turn's meeple step, so only one piece goes down each turn.
func (gb *GameBoard) PlacePiece(playerID, kind string, coord Coord, zoneIndex int) error {
	if err := gb.CanPlacePieceAt(playerID, kind, coord, zoneIndex); err != nil {
		return err
	}
	gb.putPiece(playerID, kind, coord, zoneIndex)

	// Clear the last placed tile since meeple phase is complete
	gb.LastPlacedTile = nil

	// Move to score phase - turn advancement will be handled by AutoAdvanceTurn()
	gb.Turn.Phase = PhaseScore
	return nil
}

// putPiece takes a piece of this kind from playerID's hand and puts it on
// the board, without checking anything.
func (gb *GameBoard) putPiece(playerID, kind string, coord Coord, zoneIndex int) *Meeple {
	m := &Meeple{
		PlayerID:  playerID,
		ZoneIndex: zoneIndex,
		Coord:     coord,
		Type:      kind,
		Active:    true,
	}
	gb.Meeples = append(gb.Meeples, m)
	if player := gb.Players[playerID]; kind == OrdinaryMeeple {
		player.Meeples--
	} else {
		player.Supply[kind]--
	}
	for _, r := range gb.actingRules() {
		if r.PiecePlaced != nil {
			r.PiecePlaced(gb, m)
		}
	}
	return m
}

// ValidPiecePlacements lists, for each kind of piece an expansion adds that
// the current player has in hand, every spot where they may put one now, on
// the tile just placed first and then on any other tile an expansion opens
// up. PlacePiece accepts exactly these for each kind. Ordinary meeples
// aren't in it: GetValidMeeplePlacementsForPlayer lists theirs, and is empty
// when the player has only special pieces left. It is nil when there is
// nowhere to put a piece, or none to put.
func (gb *GameBoard) ValidPiecePlacements() map[string][]MeepleSpot {
	if gb.State != GameStatePlaying || gb.Turn.Phase != PhaseMeeple {
		return nil
	}
	player, ok := gb.Players[gb.Turn.PlayerID]
	if !ok {
		return nil
	}
	var out map[string][]MeepleSpot
	var shared []MeepleSpot // for every kind that follows the ordinary rules
	for _, k := range gb.pieceKinds() {
		if player.Supply[k.ID] <= 0 {
			continue
		}
		var spots []MeepleSpot
		if k.ordinaryRules() {
			if shared == nil {
				shared = append([]MeepleSpot{}, gb.openMeepleSpots()...)
			}
			spots = slices.Clone(shared)
		} else {
			spots = gb.spotsFor(k)
		}
		if len(spots) == 0 {
			continue
		}
		if out == nil {
			out = make(map[string][]MeepleSpot, len(player.Supply))
		}
		out[k.ID] = spots
	}
	return out
}

// spotsFor lists where the current player may put a piece of a kind with
// rules of its own, in the meeple phase.
func (gb *GameBoard) spotsFor(k PieceKind) []MeepleSpot {
	if gb.LastPlacedTile == nil {
		return nil
	}
	var spots []MeepleSpot
	for _, c := range append([]Coord{*gb.LastPlacedTile}, gb.extraMeepleTiles()...) {
		for zi := range gb.tileMap[c].Tile.Zones {
			if gb.canClaim(gb.Turn.PlayerID, k, c, zi) == nil {
				spots = append(spots, MeepleSpot{Coord: c, ZoneIndex: zi})
			}
		}
	}
	return spots
}

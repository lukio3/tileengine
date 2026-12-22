package tileengine

import (
	"fmt"
	"slices"
)

// PhaseStep is a turn waiting for a choice an expansion's rules put to a
// player, who isn't always the one whose turn it is. ValidMoves lists the
// choices, DoMove makes one, and the turn then goes on by itself. Turn.Stage
// says how far the turn had got.
const PhaseStep TurnPhase = "step"

// Stage is a fixed point in a turn at which an expansion's Step rule is
// asked whether it has something to do, or to put to a player, first.
type Stage string

const (
	// StageStart is as a player with a tile to play is about to place it: as
	// their turn begins, and again whenever a tile that fits nowhere has been
	// swapped for another.
	StageStart Stage = "start"
	// StagePlaced is once the tile is down and anything it set off at once
	// (such as the dragon's journey) is over, before the meeple step.
	StagePlaced Stage = "placed"
	// StageScoring is once the player is done, before the features their
	// turn finished are scored.
	StageScoring Stage = "scoring"
	// StageScored is after those features are scored, before play passes.
	StageScored Stage = "scored"
)

// Move is something a player may do that belongs to an expansion's rules,
// beside placing a tile and a meeple. The moves open now come from
// ValidMoves; hand one of them to DoMove, unchanged, to make it. Kind, and
// which of the other fields mean something for it, is up to the expansion,
// which lists its kinds in its own comment. Moves can be compared with ==.
type Move struct {
	PlayerID  string `json:"playerId"`           // who may make it
	Expansion string `json:"expansion"`          // the ID of the expansion it belongs to
	Kind      string `json:"kind"`               // what it does
	Coord     Coord  `json:"coord"`              // a tile, or an empty space
	ZoneIndex int    `json:"zoneIndex"`          // a zone of that tile
	Rotation  int    `json:"rotation,omitempty"` // how a tile it puts down is turned
	Meeple    int    `json:"meeple"`             // an index in GameBoard.Meeples
	Choice    string `json:"choice,omitempty"`   // anything else there is to choose
}

// ValidMoves lists the expansions' moves open now, in the order the game
// lists its expansions. In PhaseStep someone has to make one of them before
// the turn goes on, and the first in the list is always a safe one that does
// as little as possible. In any other phase they are offered beside what the
// phase itself allows, and may be ignored. DoMove accepts exactly these.
func (gb *GameBoard) ValidMoves() []Move {
	if gb.State != GameStatePlaying || len(gb.Config.Expansions) == 0 {
		return nil
	}
	var out []Move
	for i, r := range gb.actingRules() {
		if gb.Turn.Phase == PhaseStep && i != gb.Turn.StageAt {
			continue
		}
		out = append(out, gb.movesOf(i, r)...)
	}
	return out
}

// movesOf is one expansion's moves: the i-th the game lists.
func (gb *GameBoard) movesOf(i int, r ExpansionRules) []Move {
	if r.Moves == nil {
		return nil
	}
	moves := r.Moves(gb)
	for j := range moves {
		moves[j].Expansion = gb.Config.Expansions[i].ID
	}
	return moves
}

// DoMove makes one of ValidMoves' moves. If the turn was waiting for it, in
// PhaseStep, the turn then goes on: to placing the tile, to the meeple step,
// or to scoring and the next player's turn, unless another choice comes
// first. Like EndTurn it returns the scoring that led to, if any, and, if
// the game ended, the end-of-game scoring.
//
// Check on a server that m.PlayerID is the player who is asking.
func (gb *GameBoard) DoMove(m Move) (scored, final []ScoringEvent, err error) {
	if gb.State != GameStatePlaying {
		return nil, nil, fmt.Errorf("game is not in progress")
	}
	if !slices.Contains(gb.ValidMoves(), m) {
		return nil, nil, fmt.Errorf("move '%s' isn't open to player '%s' now", m.Kind, m.PlayerID)
	}
	at := slices.IndexFunc(gb.Config.Expansions, func(ref ExpansionRef) bool { return ref.ID == m.Expansion })
	waiting := gb.Turn.Phase == PhaseStep
	stage := gb.Turn.Stage
	scored, err = gb.actingRules()[at].Do(gb, m)
	if err != nil || !waiting {
		return scored, nil, err
	}
	more, final := gb.goOn(stage, at)
	return append(scored, more...), final, nil
}

// AutoMove makes the first of ValidMoves for a server passing the turn of a
// player who is away, when the turn can't go on without one: in PhaseStep,
// and in PhasePlace once their rack is empty. The engine never calls it
// itself.
func (gb *GameBoard) AutoMove() (m Move, scored, final []ScoringEvent, err error) {
	moves := gb.ValidMoves()
	p := gb.Players[gb.Turn.PlayerID]
	emptyRack := gb.Turn.Phase == PhasePlace && p != nil && len(p.TileRack) == 0
	if gb.Turn.Phase != PhaseStep && !emptyRack || len(moves) == 0 {
		return Move{}, nil, nil, fmt.Errorf("the turn isn't waiting for a choice")
	}
	scored, final, err = gb.DoMove(moves[0])
	return moves[0], scored, final, err
}

// hasStep reports whether any of the game's expansions has a Step rule.
func (gb *GameBoard) hasStep() bool {
	return slices.ContainsFunc(gb.actingRules(), func(r ExpansionRules) bool { return r.Step != nil })
}

// step asks each expansion's Step rule at this stage, from the at-th
// expansion on, and reports whether the turn now waits for a choice.
func (gb *GameBoard) step(stage Stage, at int) (events []ScoringEvent, waits bool) {
	for i, r := range gb.actingRules() {
		if i < at || r.Step == nil {
			continue
		}
		before := gb.Turn.Phase
		gb.Turn.Phase, gb.Turn.Stage, gb.Turn.StageAt = PhaseStep, stage, i
		wait, more := r.Step(gb, stage)
		events = append(events, more...)
		// A rule that waits without a move to make would hang the game.
		if wait && len(gb.movesOf(i, r)) > 0 {
			return events, true
		}
		gb.Turn.Phase, gb.Turn.Stage, gb.Turn.StageAt = before, "", 0
	}
	gb.Turn.Stage, gb.Turn.StageAt = "", 0
	return events, false
}

// goOn carries a turn on from a stage, starting with the at-th expansion's
// Step rule, as far as it goes without anyone's choice.
func (gb *GameBoard) goOn(stage Stage, at int) (scored, final []ScoringEvent) {
	switch stage {
	case StageStart:
		return gb.startPlacing(at), nil
	case StagePlaced:
		gb.Turn.Phase = PhaseMeeple
		scored, _ = gb.step(StagePlaced, at)
		gb.refreshMeepleMoves()
		return scored, nil
	case StageScoring:
		gb.Turn.Phase = PhaseScore
		more, waits := gb.step(StageScoring, at)
		scored = more
		if waits {
			return scored, nil
		}
		scored = append(scored, gb.ScoreCompletedFeatures()...)
		at = 0
	}
	gb.Turn.Phase = PhaseScore
	more, waits := gb.step(StageScored, at)
	scored = append(scored, more...)
	if waits {
		return scored, nil
	}
	more, final = gb.passTurn()
	return append(scored, more...), final
}

// passTurn passes play on, or ends the game, and starts the next turn. If an
// expansion gives the same player another turn, it starts that instead.
func (gb *GameBoard) passTurn() (scored, final []ScoringEvent) {
	if gb.extraTurn() {
		gb.Turn.Extra = true
		return gb.startPlacing(0), nil
	}
	gb.Turn.Extra = false
	gb.Turn.Phase = PhaseEnd
	gb.turnStartEvents = nil
	final = gb.AdvanceTurn()
	scored, gb.turnStartEvents = gb.turnStartEvents, nil
	if gb.State == GameStatePlaying {
		scored = append(scored, gb.startPlacing(0)...)
	}
	return scored, final
}

// extraTurn asks every expansion whether the player who has just finished a
// turn gets another.
func (gb *GameBoard) extraTurn() bool {
	if gb.Turn.Extra {
		return false
	}
	again := false
	for _, r := range gb.actingRules() {
		if r.ExtraTurn != nil && r.ExtraTurn(gb) {
			again = true
		}
	}
	return again && gb.hasTile(gb.Turn.PlayerID)
}

// startPlacing moves a turn on from the draw phase to the place phase, once
// every expansion's Step rule from the at-th on is done.
func (gb *GameBoard) startPlacing(at int) []ScoringEvent {
	gb.Turn.Phase = PhaseDraw
	events, waits := gb.step(StageStart, at)
	if !waits {
		gb.AdvanceTurn() // draw -> place
	}
	return events
}

// endMeepleStep ends the turn's meeple step after a move that is made
// instead of placing a meeple.
func (gb *GameBoard) endMeepleStep() {
	gb.LastPlacedTile = nil
	gb.Turn.Phase = PhaseScore
	gb.ValidMeeplePlacements = nil
	gb.ValidMeepleSpots = nil
}

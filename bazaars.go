package tileengine

import (
	"slices"
	"strconv"
)

// The bazaars of the bridges, castles and bazaars expansion: once a turn that
// placed a tile with a bazaar has scored, the tile each player holds for
// their next turn is put up for auction. In short:
//
//   - Starting on the current player's left, whoever has no tile from the
//     auction yet picks one of those left (MoveOffer). In turn, everyone else
//     without a tile bids once, more than the last bid, or passes (MoveBid,
//     MovePass). They bid points they have.
//   - The seller then sells it for the highest bid (MoveSell), or keeps it and
//     pays that much to the highest bidder instead (MoveBuy). With no bids they
//     get it for nothing. So does the last player without one, for the last
//     tile.
//   - Everyone then plays their next turn with the tile they got. No bazaar
//     placed until they all have starts another auction.
//   - Without a tile in every rack, as the game runs out, there is none.
const (
	// The kinds of Move of an auction. The turn waits for each. Choice is the
	// ID of the tile for MoveOffer, and the points for MoveBid, MoveSell and
	// MoveBuy.
	MoveOffer = "offer"
	MovePass  = "pass"
	MoveBid   = "bid"
	MoveSell  = "sell"
	MoveBuy   = "buy"

	// highestRaise is how much a bid may go over the last one.
	highestRaise = 10
)

// Auction is an auction under way.
type Auction struct {
	// Tiles are those nobody has yet.
	Tiles []Tile `json:"tiles"`
	// Got is what each player has, by player ID.
	Got map[string]Tile `json:"got,omitempty"`
	// Order is the turn order from the current player's left.
	Order []string `json:"order"`
	// Seller has put OnOffer up, once it is set. Bidders are those still to
	// bid for it, in order, and Bid is the highest so far, HighBidder's.
	Seller     string   `json:"seller"`
	OnOffer    *Tile    `json:"onOffer,omitempty"`
	Bidders    []string `json:"bidders,omitempty"`
	Bid        int      `json:"bid,omitempty"`
	HighBidder string   `json:"highBidder,omitempty"`
}

// startAuction puts every player's next tile up for auction, if the tile just
// placed has a bazaar.
func (gb *GameBoard) startAuction() *Auction {
	if len(gb.Tiles) == 0 || !bridgesCastlesExpansion.hasMark(gb.Tiles[len(gb.Tiles)-1].Tile.ID, SymbolBazaar) {
		return nil
	}
	order := gb.orderFrom(gb.Turn.PlayerID)
	a := &Auction{Order: append(order[1:], order[0])}
	for _, pid := range a.Order {
		p := gb.Players[pid]
		if p == nil || len(p.TileRack) == 0 {
			return nil
		}
		a.Tiles = append(a.Tiles, p.TileRack[0])
	}
	a.Seller = a.Order[0]
	return a
}

// auctionMoves lists what there is to choose in an auction now.
func (gb *GameBoard) auctionMoves(a *Auction) []Move {
	move := func(pid, kind, choice string) Move { return Move{PlayerID: pid, Kind: kind, Choice: choice} }
	var moves []Move
	switch {
	case a.OnOffer == nil:
		for _, t := range a.Tiles {
			if m := move(a.Seller, MoveOffer, t.ID); !slices.Contains(moves, m) {
				moves = append(moves, m)
			}
		}
	case len(a.Bidders) > 0:
		pid := a.Bidders[0]
		moves = append(moves, move(pid, MovePass, ""))
		for bid := a.Bid + 1; bid <= min(a.Bid+highestRaise, gb.Players[pid].InGameScore); bid++ {
			moves = append(moves, move(pid, MoveBid, strconv.Itoa(bid)))
		}
	default:
		moves = append(moves, move(a.Seller, MoveSell, strconv.Itoa(a.Bid)))
		if gb.Players[a.Seller].InGameScore >= a.Bid {
			moves = append(moves, move(a.Seller, MoveBuy, strconv.Itoa(a.Bid)))
		}
	}
	return moves
}

// auctionMove makes a move in an auction, and reports whether it is over.
func (gb *GameBoard) auctionMove(a *Auction, m Move) (events []ScoringEvent, over bool) {
	switch m.Kind {
	case MoveOffer:
		i := slices.IndexFunc(a.Tiles, func(t Tile) bool { return t.ID == m.Choice })
		t := a.Tiles[i]
		a.OnOffer, a.Tiles = &t, slices.Delete(a.Tiles, i, i+1)
		at := slices.Index(a.Order, a.Seller)
		for i := 1; i < len(a.Order); i++ {
			pid := a.Order[(at+i)%len(a.Order)]
			if _, has := a.Got[pid]; !has {
				a.Bidders = append(a.Bidders, pid)
			}
		}
	case MovePass:
		a.Bidders = a.Bidders[1:]
	case MoveBid:
		a.Bid, _ = strconv.Atoi(m.Choice)
		a.HighBidder, a.Bidders = m.PlayerID, a.Bidders[1:]
	case MoveSell, MoveBuy:
		winner, loser := a.HighBidder, a.Seller
		if m.Kind == MoveBuy {
			winner, loser = loser, winner
		}
		events = append(events, gb.award(winner, "auction", -a.Bid, false), gb.award(loser, "auction", a.Bid, false))
		a.handTo(winner)
	}
	if a.OnOffer != nil && len(a.Bidders) == 0 && a.HighBidder == "" {
		a.handTo(a.Seller) // nobody wanted it
	}
	if len(a.Tiles) == 1 && a.OnOffer == nil {
		a.OnOffer, a.Tiles = &a.Tiles[0], nil
		a.handTo(a.Seller)
	}
	if len(a.Got) < len(a.Order) {
		return events, false
	}
	for pid, t := range a.Got {
		if p := gb.Players[pid]; p != nil && len(p.TileRack) > 0 {
			p.TileRack[0] = t
		}
	}
	return events, true
}

// handTo gives the tile on offer to playerID and moves on to the next seller.
func (a *Auction) handTo(playerID string) {
	if a.Got == nil {
		a.Got = map[string]Tile{}
	}
	a.Got[playerID] = *a.OnOffer
	a.OnOffer, a.Bidders, a.Bid, a.HighBidder = nil, nil, 0, ""
	for _, pid := range a.Order {
		if _, has := a.Got[pid]; !has {
			a.Seller = pid
			break
		}
	}
}

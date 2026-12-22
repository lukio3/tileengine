# tileengine

A rules engine, in Go, for tile-laying games: players take turns adding a
square tile to a shared map so its edges match its neighbours, put meeples on
the features the tiles build, and score those features when they're finished.

tileengine is only the rules and the board. It has no server, storage or
graphics, and its whole state serialises to JSON, so you can put any game on
top of it: a web app, a bot, a terminal game, a simulator for testing a new
tile set.

```sh
go get github.com/lukio3/tileengine
```

## What it handles

- **Placement:** edge matching on four sides of three segments each, all four
  rotations, every legal spot for the tile in hand, and swapping a tile that
  fits nowhere.
- **Features:** cities, roads, monasteries and fields, traced across any number
  of tiles. A field can be split by a road, and a city can carry shields. A
  river can run across tiles too: it splits fields the way a road does, never
  scores and can't be claimed.
- **Meeples:** one per feature (you can't claim a feature someone already
  holds), majority wins when features merge, and they come back when a feature
  is scored. An expansion can give players other pieces that count as more than
  one.
- **Scoring:** finished features during play, unfinished ones and fields at the
  end, winners and ties. Every point value is a setting.
- **Turns:** turn order, tile racks with optional lookahead (see more than one
  tile ahead), draw pile, end of game.
- **Expansions:** extra tiles and rules a game can switch on, including the
  river, a princess and a dragon, inns and cathedrals, traders and builders,
  sheep, and more. See [Expansions](#expansions).

The feature names are only names. Call them whatever your game is about, and
draw them however you like. Moon Tiles, a game built on tileengine, calls them
settlements, tracks, historic sites and regolith, and its meeples are crew.

## A turn

```go
b := tileengine.NewGameBoard("ada")
b.AddPlayer("ada", "Ada")
b.AddPlayer("grace", "Grace")
b.StartGame()

pid := b.Turn.PlayerID
held := b.Players[pid].TileRack[0].ID
spot := b.GetValidPlacementsForPlayer()[held][0] // where it fits, and which rotations

b.PlaceTileByID(pid, spot.Coord, held, spot.Rotations[0])
// Optional: claim a feature on the tile just placed.
// zones := b.GetValidMeeplePlacementsForPlayer()
// b.PlaceMeeple(spot.Coord, zones[0], pid)
scored, final, err := b.EndTurn() // scores finished features, passes the turn on
```

`EndTurn` returns the scoring for that turn and, on the last turn, the
end-of-game scoring. `b.State` becomes `finished` and `b.Winners` is set.

Read `b.Turn` for whose turn it is next: an expansion can give the same player a
second turn in a row (`b.Turn.Extra` is then set). It can also hold up a turn for
a player's choice; `b.Turn.Phase` is then `PhaseStep`, and `ValidMoves` and
`DoMove` see to it. See [Expansions](#expansions).

`PlaceTileByID` takes the tile's ID and rotation and looks its shape up in the
catalog, and it fails unless it's that player's turn. On a server, pass the ID
of the signed-in player, never one sent by the client. (The older
`PlaceTile(coord, tile)` still works but is deprecated: it can't tell who is
calling.)

If the tile in hand fits nowhere, `DiscardUnplayableTile(pid, held)` swaps it
for the next one in the bag. When the bag is empty and that was the player's
last tile, the turn passes instead, and if it was the last tile in play the game
ends and the end-of-game scoring is returned. A player with no tiles left is
skipped while others still hold some. Like `EndTurn` it returns
`scored, final, err`: `scored` holds any points an expansion gives as the next
player's turn begins.

Send players `GameStateResponse()`, not the board itself: it leaves out the
draw pile, so no one can read the order the tiles will come in, and gives
`tilesLeft` instead. (The older `DiscardTile` still works the way it always has, but is
deprecated: with the bag empty it leaves the player with no tile and the game
doesn't move on.)

For a repeatable game, set the random generator before `StartGame`: the same
seed then gives the same draw pile and turn order. `SetRNG` only reshuffles a
pile that is still exactly as `NewGameBoard` dealt it; a pile you have stacked
or changed yourself is left as it is.

```go
b.SetRNG(rand.New(rand.NewSource(seed)))
```

To see a whole game, run the example. It plays random legal moves and prints
the map:

```sh
go run ./examples/random -players 3 -seed 7
```

## Tiles

A tile is a list of **zones**. Each zone is one feature and the edge segments
it touches. Every side has three segments, so a road can leave through the
middle of a side with field on either side of it:

```
        NorthWest  NorthMid  NorthEast
WestNorth                           EastNorth
WestMid                               EastMid
WestSouth                           EastSouth
        SouthWest  SouthMid  SouthEast
```

A city or field that covers a whole side uses `NorthFull`, `EastFull` and so
on. When two separate zones of the same feature share a side, each takes half of
it (`NorthHalfWest` and `NorthHalfEast`): the side still matches a full one, which
then joins the two. A zone's `X`, `Y` (0-100, from the bottom left) is where its meeple stands,
for drawing.

```go
// A straight road, west to east, with a field on each side.
straight := tileengine.Tile{
	ID: "straight",
	Zones: []tileengine.FeatureZone{
		{Type: tileengine.FeatureRoad, Edges: []tileengine.EdgeSegment{tileengine.WestMid, tileengine.EastMid}, X: 50, Y: 50},
		{Type: tileengine.FeatureField, Edges: []tileengine.EdgeSegment{tileengine.NorthFull, tileengine.WestNorth, tileengine.EastNorth}, X: 50, Y: 80},
		{Type: tileengine.FeatureField, Edges: []tileengine.EdgeSegment{tileengine.SouthFull, tileengine.WestSouth, tileengine.EastSouth}, X: 50, Y: 20},
	},
	Count: 8, // copies in the bag
}
```

A zone can also carry a `Bonus`, with a position of its own to draw it at: a
shield on a city, which scores extra, or a marker an expansion's rules use: an
inn on a road (`BonusInn`), or a cathedral (`BonusCathedral`) or goods
(`BonusWine`, `BonusGrain`, `BonusCloth`) in a city. Check its `Type` before you
draw it. A zone's `Center` flag says it sits in the middle of the tile: a field
with it touches every city on the tile.

Tiles live in a **catalog**. The built-in `starter` catalog is a complete set
of 72 tiles of 24 types, and `StarterCatalog()` gives you a copy to change.
Register your own. `RegisterTileCatalog` panics if a tile doesn't cover all
four sides or doesn't make sense, so call `ValidateTileCatalog` first if you
would rather get an error:

```go
tileengine.RegisterTileCatalog(&tileengine.TileCatalogInfo{ID: "my-set", Tiles: myTiles})

cfg := tileengine.DefaultGameConfig()
cfg.TileCatalogID = "my-set"
b, err := tileengine.NewGame("ada", cfg) // error if the catalog isn't registered
```

## Settings

`GameConfig` holds the seats, meeples each, tile lookahead and catalog.
`Scoring` holds the points:

| Setting | Default | |
|---|---|---|
| `CityTile`, `CityShield` | 2, 2 | finished city, per tile and per shield |
| `OpenCityTile`, `OpenCityShield` | 1, 1 | unfinished city at the end |
| `RoadTile`, `OpenRoadTile` | 1, 1 | road, per tile |
| `Monastery` | 9 | finished monastery |
| `OpenMonasteryTile` | 1 | unfinished monastery, per tile in its 3×3 square |
| `FieldCity` | 3 | field, per finished city it touches |

```go
rules := tileengine.DefaultScoringRules()
rules.RoadTile = 2
cfg.Scoring = &rules
```

## Expansions

An expansion adds tiles, and sometimes rules, to a game that switches it on.
A game that names no expansions plays exactly as before.

```go
cfg := tileengine.DefaultGameConfig()
cfg.Expansions = []tileengine.ExpansionRef{tileengine.RiverExpansion().Ref()}
b, err := tileengine.NewGame("ada", cfg) // error if an expansion isn't registered
```

These expansions come built in.

**The river expansion** (`"river"`) is 12 tiles that are laid before any
other.

- `StartGame` puts the spring at (0,0) and the other river tiles on top of the
  draw pile, in shuffled order, with the lake last.
- A river tile must carry the river on from its open end, and the river can't
  bend the same way twice in a row, even with straight tiles between the
  bends. No other tile can be placed until the river is finished.
- Meeples can go on a river tile's roads, cities, monastery and fields, but
  not on the river, which never scores.
- It works with a tile lookahead of 1 only, so `NewGame` refuses it with a
  higher `TileLookahead`.

**The princess and dragon expansion** (`"princess-dragon"`) is 30 tiles, each
with a symbol (`PrincessDragonSymbol`): 6 volcanoes, 12 dragons, 6 princesses
and 6 magic portals. It adds a dragon that eats meeples and a fairy that
guards them.

- **Volcano:** the dragon is off the board until the first volcano. A dragon
  tile drawn before then is set aside and the player draws again; when the
  first volcano goes down, those tiles are shuffled back into the pile, in an
  order worked out from the pile so a game always repeats. The dragon flies to
  each new volcano. No meeple can go on a volcano tile, then or later through
  a magic portal; any other tile is fine, the dragon's included.
- **Dragon:** placing a dragon tile sends the dragon on a journey of up to six
  steps, before the meeple step. The turn is in `PhaseDragon`, and each player
  in turn order, starting with the one who placed the tile, moves it one step
  onto a tile beside it with `MoveDragon` (`ValidDragonMoves` lists the
  choices). It can't go back to a tile it has been on during the journey and
  stops early if it is stuck. Every meeple on a tile it enters goes home
  unscored. `EndTurn` waits until the journey is over.
- **Fairy:** instead of placing a meeple, a player may move the fairy beside
  one of their own meeples (`MoveFairy`, `ValidFairyMoves`). The dragon can't
  enter the fairy's tile. The meeple's owner scores 1 point as each of their
  turns begins, and 3 more when that meeple's feature is scored, during play
  or at the end, even if the feature scores nothing. The fairy then stays put,
  beside no one.
- **Princess:** after placing a princess tile whose princess's city joins a
  city with knights in it, the player may send one of those knights home,
  anyone's, instead of placing a meeple or moving the fairy
  (`PrincessRemoveKnight`, `ValidPrincessRemovals`).
- **Magic portal:** after placing a portal tile, a meeple may go on any tile
  in play, on a feature with no meeple that isn't finished
  (`GetValidMeepleSpotsForPlayer`).
- It works with any tile lookahead, and alongside the river expansion.

`PrincessDragon` returns the expansion's saved state: the dragon's tile, the
journey under way (whose go it is to move the dragon, as `mover`) and the
fairy. The fairy's points come as `FairyTurnScoringEvent` and
`FairyFeatureScoringEvent`. `GameStateResponse`, what clients get, carries the
moves open now as `validDragonMoves`, `validFairyMoves` and
`validPrincessRemovals` (the board's `DragonMoves`, `FairyMoves` and
`PrincessRemovals`), so a client needn't work them out.

**The Smelly Swamp Man** (`"smelly-swamp-man"`) is 2 fog tiles and the Swamp Man, a
figure that belongs to nobody.

- **Fog tiles:** a fog tile's sides match anything, so it fits in any empty
  space beside the board (its legal moves list rotation 0 only). A city or
  road side that touches fog is closed, so fog can finish a city or road,
  which scores for its other tiles only. Fog never joins a feature, no meeple
  can go on it, and beside a monastery it fills the gap but scores nothing
  (`FogMonasteryPoints`). Fog is a core feature type, `FeatureFog`.
- **Bringing him in:** the first fog tile played brings the Swamp Man in. The
  turn goes to `PhaseSwampMan`, and the player who played it puts him on any
  open city or road with `PlaceSwampMan` (`ValidSwampManSpots` lists the
  choices); then the meeple step follows as usual. With no open city or road,
  he waits, and comes in the next time that player reaches a meeple step. The
  second fog tile does nothing extra.
- **Away players:** `EndTurn` waits until he is placed. A server passing the
  turn of a player who is away calls `AutoPlaceSwampMan` first, which puts him
  on the first valid spot.
- **Zero:** a city or road with him in it scores 0 for everyone, when it is
  finished and at the end of the game (`SwampManInFeature` says why). He never
  counts as anyone's meeple, and players may still put meeples where he is.
- **Moving him:** a player with a meeple in his open city or road may move
  him to another open city or road instead of placing a meeple
  (`MoveSwampMan`, `ValidSwampManMoves`), but never straight back to the one
  he was just moved out of. A city or road finished this turn can't be
  escaped.
- **Staying:** when his city or road is finished, he leaves the board and the
  player who finished it puts him back in at their next meeple step.
- It works with any tile lookahead, alongside the river and the princess and
  dragon. A front end that checks placements itself must treat a fog side as
  matching anything; `SegmentsOnDirection` doesn't.

`SwampMan` returns the expansion's saved state: whether he is in, his zone,
who he is waiting for and where he was just moved from. `GameStateResponse`
carries his choices open now as `validSwampManSpots` and `validSwampManMoves`
(the board's `SwampManSpots` and `SwampManMoves`).

**The inns and cathedrals expansion** (`"inns-cathedrals"`) is 18 tiles, 6 with
an inn beside a road and 2 with a cathedral in a city, and a big meeple for each
player.

| Per tile (and per shield, in a city) | Finished | Unfinished at the end |
|---|---|---|
| Road | 1 | 1 |
| Road with an inn | 2 | 0 |
| City | 2 | 1 |
| City with a cathedral | 3 | 0 |

- **Inns and cathedrals:** these are the default points; with your own
  `Scoring`, an inn or a cathedral adds 1 to the finished ones. A second inn on
  the same road, or cathedral in the same city, adds nothing. Fields and
  monasteries score as usual.
- **Markers:** an inn is a `BonusInn` on each road zone it counts for, and a
  cathedral a `BonusCathedral` on the city's zone, each with a position to draw
  it at. One tile has three roads and an inn that counts for two of them.
- **Big meeple:** each player has one, `BigMeeple` in their `Supply`. It goes
  down instead of an ordinary meeple with `PlacePiece`, by the same rules, and
  counts as two when players share a feature. The points are the same.
- It works with any tile lookahead and alongside the other expansions. A road
  or city with the Swamp Man in it still scores 0.

`FeatureHasInn` and `FeatureHasCathedral` say why a road or city scored what it
did.

**The traders and builders expansion** (`"traders-builders"`) is 24 tiles, 20 of
them with goods in a city: 9 wine, 6 grain and 5 cloth.

- **Goods:** whoever finishes a city takes a token for each of the goods in it,
  as soon as their tile is down. It doesn't matter who has meeples there, or
  what the city scores.
- **At the end:** the player with the most tokens of a kind scores 10 points for
  it, and so does each player who ties for the most.
- **Builder:** each player has one. Right after putting a meeple on a road or in
  a city, they may put her beside it (`MoveBuilder`). When a later tile of theirs
  carries that road or city on, she comes off and they take a second turn as soon
  as this one is done, with `Turn.Extra` set. There is never a third.
- **Pig:** each player has one, which may go down beside a farmer as it is placed
  (`MovePig`). When anyone finishes a city with a shield, each pig scores 3 points
  for every finished city its field touches, whoever has the most farmers there.
  The pigs go home, and each owner in turn may take the farmer back too
  (`MoveKeepFarmer`, `MoveTakeFarmer`). A pig scores nothing at the end.
- The builder and the pig count for nothing when players share a feature, and go
  home whenever the meeple beside them does.
- It works with any tile lookahead and alongside the other expansions. With the
  river, a builder who would bring the lake out before other players' river tiles
  waits instead.

`TradersBuilders` returns the expansion's saved state: the tokens each player
holds, and which meeple each builder and pig stands beside. The points come as
`BonusScoringEvent`s, of kind `pig`, `goods_wine`, `goods_grain` and
`goods_cloth`.

**The hills and sheep expansion** (`"hills-sheep"`) is 18 tiles, 8 with a hill
where geese graze and 8 with a vineyard, and a shepherd for each player.

- **Shepherd:** `Shepherd` in each player's `Supply` goes in a field with
  `PlacePiece`, instead of a meeple. Farmers may be there already, but no other
  shepherd, and no farmer can join him later. He counts for nothing when players
  share the field.
- **Growing the flock:** as he goes down he draws a token from a bag of 18: 16
  with 1 to 4 sheep, and 2 wolves. When his owner's tile carries his field on, the
  turn waits in `PhaseStep` and they choose to draw again (`MoveGrow`) or to bring
  the flock in (`MoveHerd`). A wolf sends every shepherd in the field home with
  nothing.
- **Bringing it in:** after the meeple step, every shepherd in the field scores a
  point for each sheep of all the flocks there, and goes home. The player who
  brought it in also scores a point for each tile with geese in the 3×3 square
  round their shepherd. In an enclosed field there is no choice.
- **Vineyards:** a finished monastery scores 3 more for each one in its 3×3
  square.
- **Hills:** a tile from the bag goes under each hill, unseen, and is out of the
  game. When players tie for the most meeples in a feature, those with one on a
  hill tile there win the tie.
- Draws are worked out from the board and the hidden draw pile, so a game always
  repeats. It works with any tile lookahead and alongside the other expansions.

`HillsSheep` returns the expansion's saved state: the flocks, and the last token
drawn. The points come as `BonusScoringEvent`s, of kind `sheep` and `geese`.

**The big top expansion** (`"big-top"`) is 20 tiles, 12 with a circus and 8 with
a site for acrobats. Each player also gets a ringmistress and two more ordinary
meeples.

- **Shows:** the first circus placed brings the big top to it. Each later one
  first scores a show for the old one, once the turn's own features have scored:
  every player scores the show's points for each piece of theirs that counts as a
  meeple in the 3×3 square round the big top. Then the big top moves to the new
  circus. A show is worth 1 to 7 points; nobody knows how many until it scores. No
  piece goes home. The last show scores when the game ends, before anything else.
- **Acrobats:** `Move`s of kind `MoveAcrobat` put a meeple on a site on the tile
  just placed or any tile round it, instead of placing a meeple. Three fill it.
  Then anyone with an acrobat there may score it, again instead of a meeple, with
  `MovePyramid`: 5 points an acrobat, and they all go home. Acrobats still up
  score 5 each at the end.
- **Ringmistress:** `Ringmistress` in each player's `Supply` is placed like a
  meeple and shares features like one. When her feature scores she also earns 2
  points for each circus and acrobat site in the 3×3 square round her, even if her
  owner lost the feature.
- No meeple goes on a circus.

`BigTop` returns the expansion's saved state: where the big top is, and the shows
so far. The points come as `BonusScoringEvent`s, of kind `show`, `acrobats` and
`ringmistress`.

**The abbey and mayor expansion** (`"abbey-mayor"`) is 12 land tiles, and a
mayor, a messenger, a scarecrow and a town hall tile for each player. The three
pieces are in `Player.Supply` and go down with `PlacePiece`, instead of a meeple.

- **Mayor:** goes in any city, even one that is taken. He has a strength of 0, so
  he scores only where nobody has a meeple. When a tile surrounds his tile on all
  four sides, his owner may swap one opponent's ordinary meeple in the city for one
  of their own (`MoveFavor`). He goes home either way.
- **Scarecrow:** goes in any field in the same way, with a strength of 0 while he
  stands. When a tile surrounds his on all four sides his owner may lay him down,
  which makes him a farmer (`MoveLieDown`), swap him for an ordinary meeple
  (`MoveFarmer`) or take him back (`MoveScarecrowHome`).
- **Messenger:** a meeple for roads. When his road has scored he may ride on
  (`MoveRide`) to an unfinished road that ends at the same junction, or into the
  unfinished city at the road's end, taken or not.
- **Town hall:** `MoveTownHall` puts it down as the turn's tile, instead of one
  from the rack, next to any tile and whatever that shows. It closes the roads and
  cities it touches, as fog does, and takes no meeple. It fills a monastery's
  square but earns nothing there, and sends the mayors on the four tiles beside it
  home at once. The game goes on until every player has placed theirs, so a turn
  can start with an empty rack: then make this move.
- The choices come as `Move`s in `PhaseStep`, and may be another player's than the
  one whose turn it is: `Move.PlayerID` says whose. It works with any tile
  lookahead and alongside the other expansions.

`AbbeyMayor` returns the expansion's saved state: who has placed their town hall,
which scarecrows lie down, and the messengers about to ride.

**The bridges, castles and bazaars expansion** (`"bridges-castles-bazaars"`) is
12 tiles, and 12 bridges, 6 castles and 6 barns that anyone may build with while
they last, one thing in a turn at most.

- **Bridges:** a tile with only field on two opposite sides also fits with one of
  them against an open road. The legal-move lists include these places, and the
  tile goes on the board with a bridge that carries the road straight across: one
  more road zone, its last, marked `BonusBridge`. Fields pass under it, and a
  meeple may go on it or on anything below. No two bridges may touch. Each scores
  3 points when its road is finished, and 1 at the end if it isn't.
- **Castles:** when a tile finishes a city of exactly two segments, with nobody in
  it but at most an ordinary meeple, its player may build a castle there
  (`MoveCastle`). The city doesn't score, and the meeple stays as a maiden. An
  empty castle takes a meeple the turn it is built. In a later turn a player may
  take a maiden home instead of placing a meeple (`MoveRecall`), for 1 point for
  each meeple in any city or castle, hers included.
- **Barns:** when a tile completes a corner of four with only field round it, where
  its player has a farmer, they may build a barn there (`MoveBarn`) and move the
  farmer onto it. After the meeple step they score 1 point for each farmer on the
  board. He is still a farmer, but moves to no other barn.
- When there is a castle or barn to build the turn waits in `PhaseStep`, with
  `MoveNoBuilding` first.
- **Bazaars:** 8 of the tiles have one (`TileMarks` gives them). Once the turn that
  places one has scored, the tiles everyone holds for their next turn are put up
  for auction. Each player in turn offers one (`MoveOffer`), the others without a
  tile bid once each or pass (`MoveBid`, `MovePass`), and the seller takes the
  highest bid (`MoveSell`) or pays it to keep the tile (`MoveBuy`). No bazaar
  starts another auction until all of those tiles are played.
- It works with any tile lookahead and alongside the other expansions.

`BridgesCastles` returns the expansion's saved state: the castles and barns,
and the auction under way.
`BridgesLeft` counts the bridges still to be built. The points come as
`BonusScoringEvent`s, of kind `maiden`, `barn` and `auction` (which can
be below 0).

**The count, king and robber expansion** (`"count-king-robber"`) is 10 land tiles,
5 of them with a shrine, and a great city of 12 tiles that stands to the left of
(0,0) from the start.

- **King and robber:** whoever's tile finishes a city on more tiles than any
  before gets the king, whoever's city it is, and the same for a road and the
  robber. At the end they give their holders 1 point for each finished city, or
  road, on the board.
- **Shrines:** a shrine is a monastery zone with `BonusShrine`, and plays the
  same. When a shrine and a monastery with a meeple each lie in each other's 3×3
  square, the first to be finished scores, and the other's meeple goes home with
  nothing. Neither may ever have two rivals.
- **Going into the great city:** a player whose turn scores a feature for somebody
  else, and none for themselves, may put a meeple in one of its four quarters
  (`MoveQuarter`) and then move the count to any of them (`MoveCount`).
- **Coming out:** when a city, road or monastery is finished, players may first
  move meeples onto it from its quarter, the castle, smithy or cathedral
  (`MoveJoin`), unless the count is there. Those in the market go out to the fields
  as the game ends, each to where it earns its owner most.
- The great city is no city to any other rule: its inside is `FeatureGreatCity`,
  and the dragon and the fairy can't enter. A river starts beside it.
- It works with any tile lookahead and alongside the other expansions.

`CountKing` returns the expansion's saved state: who holds the king and the
robber, and where the count is. `CountIsIn` gives the tile he stands on.

**The second river** (`"river-two"`) is 12 more river tiles, laid by the same rules
as the river expansion, but it forks.

- The spring lies at (0,0) and the fork is the first tile drawn. The other tiles
  go on at either arm, one lake among them and one last. Each arm keeps the rule on
  bends by itself, and may not run into the other.
- Play it by itself or together with the river. The two then make one long river,
  with one spring and two lakes.
- It works with a `TileLookahead` of 1 only.

**The tower expansion** (`"tower"`) is 18 tiles, 12 with a thief and 6 with the
foundation of a tower, and 20 tower floors.

- **Towers:** a foundation (a `FeatureTower` zone) goes down with one floor on it. A
  tower reaches as many tiles as it has floors in each of the four directions, over
  gaps too, and its own tile.
- **Watchmen:** a player who places a tile within a tower's reach may put a meeple on
  the tower instead of on the tile (`MoveWatchman`). An opponent's watchman there
  goes home, for 2 points.
- **Thieves:** as the turn of a player holding a thief's tile begins, every tower
  without a watchman gets one more floor, up to 5, while they last. Then every
  watchman scores what the thief is worth, 1 to 6 (`TileMarks` gives it), and goes
  home, and the tile is played as usual.
- **Stolen tiles:** if there is no watchman anywhere, the tile is stolen instead.
  The player gets one of the 5 tower tiles kept beside the pile, or the next tile
  once they are gone. The next watchmen to score also get the stolen tile's points.
- A watchman still on a tower at the end scores 5, and the stolen tile's points.
- It works with a `TileLookahead` of 1 only, and alongside the other expansions.

`Towers` returns the expansion's saved state: the towers and their floors, and the
stolen tile. The points come as `BonusScoringEvent`s, of kind `thieves`, `ousted`
and `watchmen`.

**The siege and defense expansion** (`"siege-defense"`) is 18 tiles with siege
symbols, 3 catapults, 2 more ordinary meeples for each player, and a fortress of 12
tiles that stands on the board from the start.

- **Defenders:** the fortress has a post for knights, one for travelers and one for
  monks, each with a row of spaces and a space beside it with no limit. Placing a
  meeple in a city, on a road or in a monastery lets you put an ordinary one in the
  matching row too. With a farmer, it may go beside any row (`MoveDefend`).
- **Counter-attack:** filling a row makes the post strike back. Before the turn's
  scoring, each meeple there scores 3 points and goes home, and the catapult at that
  post is gone.
- **Siege:** as the turn of a player holding a tile with siege symbols begins, each
  symbol brings a catapult to its post. With a question mark they choose which
  (`MoveBesiege`). A post that has a catapult already is attacked: each meeple there
  scores 3 points and goes home, and each player with none there takes one of their
  knights, travelers or monks off the board (`MoveRetreat`).
- At the end every post strikes back once more. The fortress then counts as a finished
  city for the fields against its wall, and for nothing else.
- A river runs under the fortress. A river expansion goes on from its far side.
- It needs a `TileLookahead` of 1.

`Siege` returns the expansion's saved state: the catapults and what the drawn tile
still has to do. `DefenceRow` gives the length of a post's row and how many stand in it.

To write your own, fill in an `Expansion` with its tiles and any
`ExpansionRules`, and call `RegisterExpansion` at init time. The rules are
optional hooks, run in the order the game lists its expansions:

| Hook | Runs | May change the board |
|---|---|---|
| `Deal` | once, in `StartGame`, before racks are dealt | yes |
| `CanPlace` | for every tile placement and legal-move list | no |
| `Adapt` | for a tile that doesn't fit; can return it changed so that it does | no |
| `CanPlaceMeeple` | for every meeple placement and legal-move list | no |
| `MeepleTiles` | in the meeple phase: other tiles a meeple may go on this turn | no |
| `Draw` | each time a tile is drawn for a rack; can set it aside | yes |
| `AfterPlace` | once a placed tile is down, in the meeple phase | yes |
| `TurnStart` | as play passes to the next player | yes |
| `FeatureScored` | for each scored feature, before its meeples go home | yes |
| `FeaturePoints` | just before a city, road or monastery's points are given; returns the points | no |
| `Spares` | for each feature about to be scored; can leave it unscored, with its meeples in place | no |
| `TieBreak` | when players tie for the most meeples in a scored feature; returns who still scores | no |
| `MeepleStep` | each time a turn reaches its meeple step; can add a step first | yes |
| `Step` | at each stage of a turn; can wait for a player's choice first | yes |
| `Moves` | to list the expansion's own moves open now | no |
| `Do` | when a player makes one of those moves | yes |
| `Holds` | whether a player still has a tile of the expansion's own to place, so the game waits for it | no |
| `ExtraTurn` | after a turn's scoring; can give the same player a second turn | its own state |
| `PiecePlaced`, `PieceHome` | once a meeple has gone down, or gone back to its owner | its own state |
| `BeforeFinal` | once, as the game ends, before the final scoring | yes |
| `GameEnd` | once, after the final scoring and before the winners are worked out | yes |

When `MeepleTiles` opens up other tiles, `GetValidMeepleSpotsForPlayer` (and
the board's `validMeepleSpots`) lists every legal spot as a coordinate and
zone; a meeple there may not go on a finished feature.
`GetValidMeeplePlacementsForPlayer` still lists the zones on the tile just
placed, as before.

An expansion that gives a turn a step of its own before the meeple step
calls `ReachMeepleStep` when it hands the turn back, so other expansions'
`MeepleStep` rules run then.

**Moves of an expansion's own.** `Moves` lists what else a player may do now, as
`Move` values, and `Do` carries one out. A client needs no code for each
expansion to stay legal: `ValidMoves` lists them all (clients get them as
`validMoves`), each naming the player who may make it, and `DoMove` accepts
exactly those.

Some are only offered, beside placing a tile or a meeple. Others hold up the
turn: a `Step` rule is asked at each stage of a turn (`StageStart`, before the
tile is placed; `StagePlaced`, before the meeple step; `StageScoring` and
`StageScored`, before and after finished features are scored), and while it
returns true the turn is in `PhaseStep` and waits for one of the expansion's
moves, not always from the player whose turn it is. So after any call:

```go
for b.Turn.Phase == tileengine.PhaseStep {
	moves := b.ValidMoves() // ask moves[0].PlayerID to choose
	more, final, err := b.DoMove(moves[choice])
	// the turn has gone on: more is the scoring that led to
}
```

`AutoMove` makes the first, most harmless choice for a player who is away.

An expansion can have tiles that never go in the draw pile (`Count: -1`) and are
placed by a move of its own instead. Its `Holds` rule keeps such a player in the
game once the pile and their rack are empty: the turn then waits in the place
phase with an empty rack, for one of `ValidMoves`.

An expansion can also give each player pieces of their own, beside their
ordinary meeples, by listing them in `Pieces`:

```go
Pieces: []tileengine.PieceKind{{ID: "big", PerPlayer: 1, Weight: 2}},
```

`Weight` is how many ordinary meeples one counts as when players share a
feature; the points stay the same. With 0 its owner scores only when nobody
there has more, and a `Bystander` never does. In every other way such a piece is a meeple:
it follows the same rules, `CanPlaceMeeple` is asked about it too, and it stands
on the board as a `Meeple` with the kind's ID as its `Type`. A kind can have rules
of its own, though: `Features` limits where it goes, `Joins` lets it into a
feature that is taken, `Check` has the last word on a spot, and `Strength` works
its weight out as the game goes. What differs for them all is how they are held
and placed:

- Each player's pieces in hand are in `Player.Supply`, by kind, and go back
  there when they come home. `Player.Meeples` counts ordinary meeples only.
- `PlacePiece(pid, "big", coord, zone)` puts one down instead of a meeple.
  `ValidPiecePlacements` lists where each kind in hand may go, and
  `GameStateResponse` carries it as `validPiecePlacements`.
- `validMeeplePlacements` and `validMeepleSpots` still list ordinary meeples'
  spots only. A player with none of those left may have a piece to place, so
  don't skip the meeple step on those lists alone.

`ExtraMeeples` gives each player more ordinary meeples to start with.

A `FeaturePoints` rule that adds points should leave a 0 at 0, so a feature that
another expansion has made worthless stays worthless whichever is listed first.

Symbols on its tiles that its rules go by belong in `Marks`, by tile ID, with a
position for each; `TileMarks` gives a front end what to draw on a tile.

Points that `TurnStart` gives come back at the end of `EndTurn`'s scored
list; `FeatureScored`'s follow the feature they belong to, and `GameEnd`'s come
last of all.

## Saving and loading

`GameBoard` marshals to JSON. The tiles aren't saved with it, only the
catalog's ID and any expansions the game uses, so after loading a game:

```go
var b tileengine.GameBoard
if err := json.Unmarshal(data, &b); err != nil {
	return err
}
catalog, err := tileengine.CatalogFor(b.Config) // the catalog plus the game's expansions
if err != nil {
	return err
}
b.TileCatalog = catalog
b.RebuildTileMap()
```

An expansion that keeps track of something beyond tiles and meeples saves it
in `expansionState`, keyed by the expansion's ID; it is there only when an
expansion has saved something, so other games save exactly as before.
`GameStateResponse` and `NewGameStateDelta` carry it too. Expansions read and
write it with `LoadExpansionState` and `SaveExpansionState`. In the same way,
each player's `supply` is there only in a game whose expansions add pieces.

Saves made before expansions existed load the same way. The older line,
`b.TileCatalog = tileengine.MustGetTileCatalog(b.Config.TileCatalogID).Tiles`,
still works for games without expansions.

## Status

tileengine is young and its API may still change before v1. It came out of a
real game, and that game runs on it. Issues and pull requests are welcome.

## Licence

MIT

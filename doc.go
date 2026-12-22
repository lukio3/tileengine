// Package tileengine is a rules engine for tile-laying games: players take turns
// placing square tiles so their edges match, claim the features the tiles
// build (cities, roads, monasteries, fields) with meeples, and score them.
// A river (FeatureRiver) can also run across tiles; it splits fields and is
// never claimed or scored.
//
// The engine holds the rules and the board and nothing else: no network, no
// storage, no graphics. Everything in a GameBoard serialises to JSON, so you
// can keep games anywhere and drive them from any interface.
//
// A turn is:
//
//	b.PlaceTileByID(playerID, coord, tileID, degrees) // a tile from the player's rack
//	b.PlaceMeeple(coord, zoneIndex, playerID)         // optional
//	scored, final, err := b.EndTurn()                  // score, then next player
//
// GetValidPlacementsForPlayer and GetValidMeeplePlacementsForPlayer list the
// legal moves, and DiscardUnplayableTile swaps out a tile that fits nowhere.
// SetRNG before StartGame makes a game repeatable from its seed.
//
// Tiles come from a catalog: a map of tile definitions with how many of each
// are in the bag. The built-in "starter" catalog is a complete 72-tile set;
// register your own with RegisterTileCatalog and name it in GameConfig.
// Point values live in GameConfig.Scoring.
//
// An expansion is a registered set of extra tiles, and optionally rules,
// that a game switches on in GameConfig.Expansions. Its rules are hooks
// (ExpansionRules): Deal sets up the board; CanPlace and CanPlaceMeeple
// limit where tiles and meeples may go; MeepleTiles opens up other tiles
// for a meeple (see GetValidMeepleSpotsForPlayer); Draw, AfterPlace, TurnStart,
// FeatureScored and MeepleStep act during play, GameEnd acts once after it, and
// FeaturePoints can change what a feature scores. Moves, Do and Step give
// players moves and choices of the expansion's own (ValidMoves, DoMove). An expansion can save state of its own
// with the board (SaveExpansionState), and give each player pieces beside
// their meeples that count as more than one (PieceKind, PlacePiece).
//
// These expansions are built in:
//
//   - RiverExpansion: 12 river tiles laid from a spring before any other
//     tile.
//   - PrincessDragonExpansion: a dragon that eats meeples (MoveDragon), a
//     fairy that guards them (MoveFairy), princesses that send knights home
//     (PrincessRemoveKnight) and magic portals.
//   - SmellySwampManExpansion: fog tiles that fit anywhere (FeatureFog) and a
//     figure who makes any city or road he is in score nothing
//     (PlaceSwampMan, MoveSwampMan).
//   - InnsCathedralsExpansion: inns and cathedrals, which make a finished
//     road or city score more and an unfinished one nothing, and a big
//     meeple for each player that counts as two.
//   - TradersBuildersExpansion: goods for whoever finishes a city, worth
//     points at the end to the player with the most of each kind, a builder
//     who earns second turns and a pig that scores fields during play.
//   - HillsSheepExpansion: a shepherd who gathers a flock in a field until a
//     wolf comes, hills that break ties and vineyards for monasteries.
//   - BigTopExpansion: a big top that scores the meeples round it whenever it
//     moves on, pyramids of acrobats and a ringmistress for each player.
//   - AbbeyMayorExpansion: a mayor, a messenger and a scarecrow for each player,
//     each with a trick of his own, and a town hall that fits anywhere.
//   - BridgesCastlesExpansion: bridges that carry a road across a tile, castles
//     on small cities, barns where four fields meet and auctions for tiles.
//   - CountKingExpansion: a great city where meeples wait for the right moment,
//     shrines that contend with monasteries, and rewards for the largest city
//     and the longest road.
//   - RiverTwoExpansion: a second river, which forks, to lay by itself or
//     together with the first.
//   - TowerExpansion: towers that grow as thieves come by, and watchmen on them
//     who score when they do.
//   - SiegeExpansion: a fortress to defend, and catapults that come for it.
//
// CatalogFor returns the tiles a game is played with, the catalog plus its
// expansions; set GameBoard.TileCatalog from it after loading a saved game,
// then call RebuildTileMap.
package tileengine

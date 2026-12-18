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
// for a meeple (see GetValidMeepleSpotsForPlayer); Draw, AfterPlace, TurnStart and
// FeatureScored act during play. An expansion can save state of its own
// with the board (SaveExpansionState). The
// river expansion (RiverExpansion) is built in: 12 river tiles laid from a
// spring before any other tile. CatalogFor returns the tiles a game is
// played with, the catalog plus its expansions; set GameBoard.TileCatalog
// from it after loading a saved game, then call RebuildTileMap.
package tileengine

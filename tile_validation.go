package tileengine

import (
	"fmt"
	"slices"
)

// ValidateTileCatalog validates an entire tile catalog and returns an error if invalid.
// This is used by RegisterTileCatalog to ensure catalogs are valid before registration.
func ValidateTileCatalog(catalog map[string]Tile, catalogName string) error {
	for tileID, tile := range catalog {
		// Rule 1: Tile ID must be non-empty (map key may differ from tile.ID when reusing images, e.g. training catalog)
		if tile.ID == "" {
			return fmt.Errorf("catalog '%s': tile map key '%s' has empty tile.ID", catalogName, tileID)
		}

		// Rule 2: Tile should have at least one zone
		if len(tile.Zones) == 0 {
			return fmt.Errorf("catalog '%s': tile '%s' has no zones", catalogName, tileID)
		}

		// Validate each zone
		for i, zone := range tile.Zones {
			// Rule 3: Zone should have a valid feature type
			validTypes := []Feature{FeatureCity, FeatureRoad, FeatureField, FeatureMonastery, FeatureBlank, FeatureRiver, FeatureFog, FeatureTownHall, FeatureAcrobats, FeatureCircus, FeatureTower, FeatureGreatCity}
			isValidType := false
			for _, vt := range validTypes {
				if zone.Type == vt {
					isValidType = true
					break
				}
			}
			if !isValidType {
				return fmt.Errorf("catalog '%s': tile '%s' zone %d has invalid feature type: %s", catalogName, tileID, i, zone.Type)
			}

			// Rule 10: A river runs through the middle of a side: it touches
			// only Mid segments, on one side (a spring or lake), two, or
			// three (a fork).
			if zone.Type == FeatureRiver {
				if err := validateRiverZone(zone); err != nil {
					return fmt.Errorf("catalog '%s': tile '%s' zone %d: %v", catalogName, tileID, i, err)
				}
			}

			// Rule 11: Fog, or a town hall, covers the whole tile: it is the
			// tile's only zone and touches all four sides along their full
			// length.
			if zone.Type.closesSides() {
				if err := validateWholeTile(tile); err != nil {
					return fmt.Errorf("catalog '%s': tile '%s' zone %d: %v", catalogName, tileID, i, err)
				}
			}

			// Rule 13: A site is in the middle of its tile and touches no side.
			if (zone.Type == FeatureAcrobats || zone.Type == FeatureCircus || zone.Type == FeatureTower) && (len(zone.Edges) > 0 || !zone.Center) {
				return fmt.Errorf("catalog '%s': tile '%s' zone %d: a site for %s must be a centre zone with no edges", catalogName, tileID, i, zone.Type)
			}

			// Rule 4: Coordinates should be reasonable (0-100)
			if zone.X < 0 || zone.X > 100 || zone.Y < 0 || zone.Y > 100 {
				return fmt.Errorf("catalog '%s': tile '%s' zone %d has coordinates out of range: X=%f, Y=%f (must be 0-100)", catalogName, tileID, i, zone.X, zone.Y)
			}

			// Rule 9: Only cities can have a shield, a cathedral or goods, only
			// roads an inn and only monasteries a shrine; bonuses must have valid X/Y
			if zone.Bonus != nil {
				if zone.Bonus.X < 0 || zone.Bonus.X > 100 || zone.Bonus.Y < 0 || zone.Bonus.Y > 100 {
					return fmt.Errorf("catalog '%s': tile '%s' zone %d bonus has coordinates out of range: X=%f, Y=%f (must be 0-100)", catalogName, tileID, i, zone.Bonus.X, zone.Bonus.Y)
				}
				if (zone.Bonus.Type == BonusShield || zone.Bonus.Type == BonusTwoShields) && zone.Type != FeatureCity {
					return fmt.Errorf("catalog '%s': tile '%s' zone %d is %s but has BonusShield (only cities can have shields)", catalogName, tileID, i, zone.Type)
				}
				if zone.Bonus.Type == BonusCathedral && zone.Type != FeatureCity {
					return fmt.Errorf("catalog '%s': tile '%s' zone %d is %s but has BonusCathedral (only cities can have cathedrals)", catalogName, tileID, i, zone.Type)
				}
				if zone.Bonus.isGoods() && zone.Type != FeatureCity {
					return fmt.Errorf("catalog '%s': tile '%s' zone %d is %s but has goods, %s (only cities can have goods)", catalogName, tileID, i, zone.Type, zone.Bonus.Type)
				}
				if zone.Bonus.Type == BonusShrine && zone.Type != FeatureMonastery {
					return fmt.Errorf("catalog '%s': tile '%s' zone %d is %s but has BonusShrine (only monastery zones can be shrines)", catalogName, tileID, i, zone.Type)
				}
				if zone.Bonus.Type == BonusInn && zone.Type != FeatureRoad {
					return fmt.Errorf("catalog '%s': tile '%s' zone %d is %s but has BonusInn (only roads can have inns)", catalogName, tileID, i, zone.Type)
				}
			}
		}

		// Rule 5: Validate edge coverage and no overlaps
		if err := ValidateTileEdgeCoverage(tile, catalogName, tileID); err != nil {
			return err
		}
	}
	return nil
}

// ValidateTileEdgeCoverage validates that a tile's edges are properly defined.
// Returns an error if there are conflicts (e.g., EastFull + EastMid).
func ValidateTileEdgeCoverage(tile Tile, catalogName, tileID string) error {
	// Collect all edge segments from all zones
	segmentCount := make(map[EdgeSegment]int)
	for _, zone := range tile.Zones {
		for _, seg := range zone.Edges {
			segmentCount[seg]++
		}
	}

	// Check for duplicate segments
	for seg, count := range segmentCount {
		if count > 1 {
			return fmt.Errorf("catalog '%s': tile '%s' has segment %s appearing %d times (should appear exactly once)", catalogName, tileID, seg, count)
		}
	}

	// Define edge segment relationships
	edgeSegments := map[string]struct {
		full     EdgeSegment
		segments []EdgeSegment
		halves   [2]EdgeSegment
	}{
		"North": {NorthFull, []EdgeSegment{NorthWest, NorthMid, NorthEast}, [2]EdgeSegment{NorthHalfWest, NorthHalfEast}},
		"East":  {EastFull, []EdgeSegment{EastNorth, EastMid, EastSouth}, [2]EdgeSegment{EastHalfNorth, EastHalfSouth}},
		"South": {SouthFull, []EdgeSegment{SouthEast, SouthMid, SouthWest}, [2]EdgeSegment{SouthHalfWest, SouthHalfEast}},
		"West":  {WestFull, []EdgeSegment{WestNorth, WestMid, WestSouth}, [2]EdgeSegment{WestHalfNorth, WestHalfSouth}},
	}

	// For each edge (North, East, South, West), verify coverage
	for edgeName, edgeInfo := range edgeSegments {
		hasFull := segmentCount[edgeInfo.full] > 0

		// Count how many individual segments are present
		individualSegmentCount := 0
		for _, seg := range edgeInfo.segments {
			if segmentCount[seg] > 0 {
				individualSegmentCount++
			}
		}

		// Rule 12: A split side has both halves, of the same feature, and
		// nothing else on that side.
		if a, b := segmentCount[edgeInfo.halves[0]], segmentCount[edgeInfo.halves[1]]; a+b > 0 {
			if a+b != 2 || hasFull || individualSegmentCount > 0 {
				return fmt.Errorf("catalog '%s': tile '%s' %s edge must be split into both its halves and nothing else", catalogName, tileID, edgeName)
			}
			if tile.typeAt(edgeInfo.halves[0]) != tile.typeAt(edgeInfo.halves[1]) {
				return fmt.Errorf("catalog '%s': tile '%s' %s edge is split between two different features", catalogName, tileID, edgeName)
			}
			continue
		}

		// Rule 6: Cannot have both Full and individual segments on the same edge
		// This is the critical check that should catch bugs like tile-O where EastFull
		// was incorrectly used together with EastMid, EastNorth, and EastSouth
		if hasFull && individualSegmentCount > 0 {
			return fmt.Errorf("catalog '%s': tile '%s' has %s edge conflict: %sFull is used together with %d individual segments. Cannot use full edge together with partial edges on the same side",
				catalogName, tileID, edgeName, edgeName, individualSegmentCount)
		}

		// Rule 7: Edge must be fully covered
		if !hasFull && individualSegmentCount > 0 {
			if individualSegmentCount != len(edgeInfo.segments) {
				return fmt.Errorf("catalog '%s': tile '%s' %s edge has %d segments but needs %d for full coverage (or use %sFull)",
					catalogName, tileID, edgeName, individualSegmentCount, len(edgeInfo.segments), edgeName)
			}
		}

		// Rule 8: At least one way to cover the edge exists
		edgeCovered := hasFull || individualSegmentCount == len(edgeInfo.segments)
		if !edgeCovered {
			return fmt.Errorf("catalog '%s': tile '%s' %s edge is not fully covered", catalogName, tileID, edgeName)
		}
	}
	return nil
}

// typeAt is the feature on this segment of the tile's edge.
func (t Tile) typeAt(seg EdgeSegment) Feature {
	for _, z := range t.Zones {
		if slices.Contains(z.Edges, seg) {
			return z.Type
		}
	}
	return ""
}

// validateRiverZone checks the shape of one river zone.
func validateRiverZone(zone FeatureZone) error {
	if zone.Center {
		return fmt.Errorf("a river can't be a centre zone")
	}
	if len(zone.Edges) < 1 || len(zone.Edges) > 3 {
		return fmt.Errorf("a river must touch 1 to 3 sides, not %d", len(zone.Edges))
	}
	for _, seg := range zone.Edges {
		switch seg {
		case NorthMid, EastMid, SouthMid, WestMid:
		default:
			return fmt.Errorf("a river must leave a side through its middle segment, not %s", seg)
		}
	}
	for i, seg := range zone.Edges {
		if slices.Contains(zone.Edges[:i], seg) {
			return fmt.Errorf("a river can't touch %s twice", seg)
		}
	}
	return nil
}

func validateWholeTile(tile Tile) error {
	what := tile.Zones[0].Type
	if len(tile.Zones) != 1 {
		return fmt.Errorf("%s must be a tile's only zone", what)
	}
	zone := tile.Zones[0]
	if zone.Center || zone.Bonus != nil {
		return fmt.Errorf("%s can't be a centre zone or carry a bonus", what)
	}
	want := map[EdgeSegment]bool{NorthFull: true, EastFull: true, SouthFull: true, WestFull: true}
	if len(zone.Edges) != len(want) {
		return fmt.Errorf("%s must touch all four sides along their full length", what)
	}
	for _, seg := range zone.Edges {
		if !want[seg] {
			return fmt.Errorf("%s must touch all four sides along their full length, not %s", what, seg)
		}
		delete(want, seg)
	}
	return nil
}

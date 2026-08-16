package blocking

import (
	"testing"

	"HumpYard/internal/config"
	"HumpYard/internal/model"
)

// capacityYard builds a yard whose EAST block owns a single short
// classification track together with the overflow and repair tracks the yard
// header references. C01 is dimensioned so that exactly one 60 ft car fits on
// it once the yard coupler slack is taken into account.
func capacityYard() *config.Config {
	cfg := &config.Config{Version: 1}
	cfg.Yard = config.Yard{
		ID:             "WBKH",
		Name:           "Westbrook Hump Yard",
		CrestGradePct:  2.4,
		LongCarFt:      89,
		OverflowTrack:  "C08",
		RepairTrack:    "C09",
		CouplerSlackFt: 2,
	}
	cfg.Blocks = []model.Block{
		{ID: "EAST", Name: "Eastbound manifest", Priority: 10, Destinations: []string{"ALB"}},
		{ID: "HOLD", Name: "Hold and rehandle", Priority: 90, Destinations: []string{"HLD"}},
		{ID: "RIP", Name: "Repair in place", Priority: 95, Destinations: []string{"RIP"}},
	}
	cfg.Class = []model.ClassTrack{
		{ID: "C01", Block: "EAST", CapacityFt: 123, WeightLimitTons: 6000, GradePct: 1.2},
		{ID: "C08", Block: "HOLD", CapacityFt: 4000, WeightLimitTons: 7000, GradePct: 1.0},
		{ID: "C09", Block: "RIP", CapacityFt: 1200, WeightLimitTons: 2400, GradePct: 0.3},
	}
	cfg.Hazmat = config.HazmatRules{MaxPlacardsPerTrack: 12}
	return cfg
}

// capacityCar builds a plain 60 ft eastbound boxcar.
func capacityCar(number string) model.Car {
	return model.Car{
		Mark: "AAAX", Number: number, Kind: "boxcar",
		LengthFt: 60, TareTons: 30, GrossTons: 100, Axles: 4,
		Destination: "ALB", Restriction: model.CutFree,
	}
}

// trackLoadOf returns the reported load of one classification track.
func trackLoadOf(p Plan, trackID string) (TrackLoad, bool) {
	for _, tl := range p.Tracks {
		if tl.TrackID == trackID {
			return tl, true
		}
	}
	return TrackLoad{}, false
}

func TestBlockTrackIsNeverLoadedPastItsStatedCapacity(t *testing.T) {
	cfg := capacityYard()
	order := model.YardOrder{
		OrderID: "WBKH-9001",
		YardID:  "WBKH",
		Trains: []model.InboundTrain{{
			ID: "T101", ArrivalMinute: 30, ReceivingID: "R01", Inspected: true,
			Cars: []model.Car{capacityCar("100001"), capacityCar("100002")},
		}},
	}
	plan := Build(cfg, order)

	first, ok := plan.AssignmentFor("AAAX 100001")
	if !ok {
		t.Fatal("the first car is missing from the plan")
	}
	if first.Status != StatusAssigned || first.TrackID != "C01" {
		t.Fatalf("first car went to %q with status %q, want C01 assigned", first.TrackID, first.Status)
	}

	second, ok := plan.AssignmentFor("AAAX 100002")
	if !ok {
		t.Fatal("the second car is missing from the plan")
	}
	if second.Status != StatusOverflow {
		t.Fatalf("second car status %q, want %q", second.Status, StatusOverflow)
	}
	if second.TrackID != cfg.Yard.OverflowTrack {
		t.Fatalf("second car went to %q, want the overflow track %q", second.TrackID, cfg.Yard.OverflowTrack)
	}
	if len(plan.Overflow) != 1 || plan.Overflow[0] != "AAAX 100002" {
		t.Fatalf("overflow list %v, want [AAAX 100002]", plan.Overflow)
	}

	for _, tl := range plan.Tracks {
		if tl.UsedFt > tl.CapacityFt {
			t.Fatalf("track %s holds %d ft on a %d ft track", tl.TrackID, tl.UsedFt, tl.CapacityFt)
		}
		if tl.RemainingFt < 0 {
			t.Fatalf("track %s reports %d ft remaining", tl.TrackID, tl.RemainingFt)
		}
		if tl.UsedTons > tl.LimitTons {
			t.Fatalf("track %s carries %.1f tons over its %.1f ton limit", tl.TrackID, tl.UsedTons, tl.LimitTons)
		}
	}

	c01, ok := trackLoadOf(plan, "C01")
	if !ok {
		t.Fatal("C01 is missing from the reported track loads")
	}
	if len(c01.CarIDs) != 1 || c01.CarIDs[0] != "AAAX 100001" {
		t.Fatalf("C01 holds %v, want only the first car", c01.CarIDs)
	}
	if c01.UsedFt != 62 {
		t.Fatalf("C01 used length %d ft, want 62 ft", c01.UsedFt)
	}

	overflow, ok := trackLoadOf(plan, cfg.Yard.OverflowTrack)
	if !ok {
		t.Fatal("the overflow track is missing from the reported track loads")
	}
	if len(overflow.CarIDs) != 1 || overflow.CarIDs[0] != "AAAX 100002" {
		t.Fatalf("overflow track holds %v, want only the second car", overflow.CarIDs)
	}

	digest := plan.Digest()
	if digest.Assigned != 1 || digest.Overflow != 1 || digest.Rejected != 0 {
		t.Fatalf("unexpected digest %+v", digest)
	}
}

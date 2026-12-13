package layers

import (
	"context"
	"testing"
	"time"

	"github.com/mjudeikis/baltic-osint-hub/internal/store"
)

// Our corridor boxes span 137,000 km² and swallow the Helsinki and Tallinn
// anchorages, so ships waiting for a berth sat inside them reporting "at
// anchor" and raising loitering detections. Anchor was the bigger miss;
// only "moored" was excluded before.
func TestStationaryByStatus(t *testing.T) {
	cases := map[int]bool{
		0:  false, // under way using engine — a genuine stop is interesting
		1:  true,  // at anchor
		2:  false, // not under command — adrift, worth seeing
		3:  false, // restricted manoeuvrability
		5:  true,  // moored
		6:  true,  // aground
		8:  false, // under way sailing
		15: false, // undefined — absence of a status is not a clearance
	}
	for status, want := range cases {
		if got := stationaryByStatus(status); got != want {
			t.Errorf("stationaryByStatus(%d) = %v, want %v", status, got, want)
		}
	}
}

// Pilot boats, SAR craft and tugs hold station as their actual job — 23% of
// vessels in Finnish waters. Tankers, cargo and fishing vessels must still
// raise a detection, and an unclassified vessel must never be filtered out.
func TestIsServiceVessel(t *testing.T) {
	suppressed := map[int]string{
		50: "pilot", 51: "search and rescue", 52: "tug",
		53: "port tender", 55: "law enforcement", 58: "medical", 59: "non-combatant",
	}
	for code, what := range suppressed {
		if !store.IsServiceVessel(code) {
			t.Errorf("ship type %d (%s) should be treated as service craft", code, what)
		}
	}
	kept := map[int]string{
		0:  "unknown — not classified is not cleared",
		30: "fishing — trawling a cable route is itself a tactic",
		35: "military",
		60: "passenger",
		70: "cargo",
		80: "tanker",
		89: "tanker, hazardous category",
		90: "other",
	}
	for code, why := range kept {
		if store.IsServiceVessel(code) {
			t.Errorf("ship type %d must NOT be suppressed (%s)", code, why)
		}
	}
}

// After a break in polling, every tracked vessel's last fix predates the
// break. Those silences are ours, not the ships', and must not be reported as
// AIS gaps. When aisstream fed this watch, every reconnect flooded the sea
// layer this way.
func TestAISGapNotReportedAcrossPollBreak(t *testing.T) {
	var events []string
	w := &AISWatch{sink: func(_ context.Context, _ *VesselFix, _, event string, _ time.Time) {
		events = append(events, event)
	}}
	t0 := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	fix := northFix(t0)

	w.Observe(context.Background(), []VesselFix{fix}, t0)
	// Polling stopped for three hours; the ship transmitted throughout.
	fix.At = t0.Add(3 * time.Hour)
	w.Observe(context.Background(), []VesselFix{fix}, t0.Add(3*time.Hour))
	if len(events) != 0 {
		t.Fatalf("gap spanning a poll break was reported: %v", events)
	}
}

// Polled every 15 minutes while the ship's transmission stayed frozen for 75
// minutes: that silence is the ship's, and reappearing inside the corridor
// reports it once.
func TestAISGapReportedWhilePolling(t *testing.T) {
	var events []string
	w := &AISWatch{sink: func(_ context.Context, _ *VesselFix, _, event string, _ time.Time) {
		events = append(events, event)
	}}
	t0 := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	fix := northFix(t0)
	for p := 0; p <= 5; p++ {
		// Same stale transmission every poll: no new information.
		w.Observe(context.Background(), []VesselFix{fix}, t0.Add(time.Duration(p)*15*time.Minute))
	}
	if len(events) != 0 {
		t.Fatalf("repeated stale fix raised events: %v", events)
	}
	fix.At = t0.Add(80 * time.Minute)
	w.Observe(context.Background(), []VesselFix{fix}, t0.Add(90*time.Minute))
	if len(events) != 1 || events[0] != "ais-gap" {
		t.Fatalf("genuine gap not reported: %v", events)
	}
}

// South of the Finnish network's reception a ship drops out because we stop
// hearing it, not because it switched off. Gaps there are not reported.
func TestAISGapIgnoredAtCoverageEdge(t *testing.T) {
	var events []string
	w := &AISWatch{sink: func(_ context.Context, _ *VesselFix, _, event string, _ time.Time) {
		events = append(events, event)
	}}
	c, ok := corridorReaching(gapCoverageLatMin)
	if !ok {
		t.Skip("no corridor extends south of the gap coverage limit")
	}
	t0 := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	fix := VesselFix{MMSI: 7, Lat: (c.LatMin + gapCoverageLatMin) / 2, Lon: (c.LonMin + c.LonMax) / 2, SOG: 10, At: t0}
	for p := 0; p <= 6; p++ {
		w.Observe(context.Background(), []VesselFix{fix}, t0.Add(time.Duration(p)*15*time.Minute))
	}
	fix.At = t0.Add(90 * time.Minute)
	w.Observe(context.Background(), []VesselFix{fix}, t0.Add(105*time.Minute))
	if len(events) != 0 {
		t.Fatalf("gap at the coverage edge was reported: %v", events)
	}
}

// Loitering is timed by the ship's own transmissions: three 15-minute polls
// of a stopped tanker span 30 minutes and report it once.
func TestAISLoiteringTimedByMessageTime(t *testing.T) {
	var events []string
	w := &AISWatch{sink: func(_ context.Context, _ *VesselFix, _, event string, _ time.Time) {
		events = append(events, event)
	}}
	w.shipTypes = map[int64]int{}
	t0 := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	fix := northFix(t0)
	fix.SOG = 0.2
	for p := 0; p <= 3; p++ {
		fix.At = t0.Add(time.Duration(p) * 15 * time.Minute)
		if p == 0 {
			w.Observe(context.Background(), []VesselFix{fix}, fix.At)
			w.shipTypes[fix.MMSI] = 80 // tanker: never suppressed
			continue
		}
		w.Observe(context.Background(), []VesselFix{fix}, fix.At)
	}
	if len(events) != 1 || events[0] != "loitering" {
		t.Fatalf("loitering not reported exactly once: %v", events)
	}
}

// northFix is a moving vessel in the middle of a corridor that lies inside
// the Finnish network's reliable coverage.
func northFix(at time.Time) VesselFix {
	for _, c := range CableCorridors {
		lat := (c.LatMin + c.LatMax) / 2
		if lat >= gapCoverageLatMin {
			return VesselFix{MMSI: 123, Lat: lat, Lon: (c.LonMin + c.LonMax) / 2, SOG: 10, At: at}
		}
	}
	panic("no corridor inside gap coverage")
}

// corridorReaching returns a corridor that extends south of lat.
func corridorReaching(lat float64) (Box, bool) {
	for _, c := range CableCorridors {
		if c.LatMin < lat && c.LatMax > lat {
			return c, true
		}
	}
	return Box{}, false
}

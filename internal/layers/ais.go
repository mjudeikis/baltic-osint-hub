package layers

import (
	"context"
	"log/slog"
	"time"

	"github.com/mjudeikis/baltic-osint-hub/internal/store"
)

// AISWatch records suspicious vessel behaviour inside the Baltic cable
// corridors:
//   - loitering: speed < 1 kn for 30+ minutes mid-corridor
//   - ais-gap: transponder silent for 1h+ while inside a corridor
//
// It is fed by the Digitraffic poll in AISArchive, every AISArchiveInterval
// (15 minutes by default). Until December 2026 it consumed the aisstream.io
// websocket instead. aisstream shuts down on 2026-12-31 and stopped issuing
// keys before that, so the watch moved to the Finnish national AIS network,
// which needs no key. The cost is coverage. Digitraffic does not see the
// southern Baltic, so NordBalt now has no sea-activity watch at all (see the
// coverage table on AISArchive).
//
// Every clock here is the AIS message's own timestamp, not the time we polled.
// A vessel's silence is measured between two of its transmissions, so a slow
// poll cannot make a ship look dark.
//
// Two exclusions keep this from describing a working harbour rather than
// detecting anything. Both were added after a week of live data produced 97
// loitering events of which only 3 involved a sanctioned vessel:
//
//   - Navigational status. A vessel that reports itself moored or AT ANCHOR is
//     parked, not loitering. Anchor was the bigger miss: our corridor boxes
//     span 137,000 km² and swallow the Helsinki and Tallinn anchorages, where
//     ships wait for a berth entirely legitimately.
//   - Ship type. Pilot boats, SAR craft, tugs and port tenders hold station as
//     their actual job. In Finnish waters they are 23% of all vessels.
type AISWatch struct {
	DB  *store.Store
	Log *slog.Logger
	// MaxPollSpacing is the longest interval between two polls that still
	// counts as watching continuously. Beyond it, silences that span the
	// break are ours, not the ships'. Zero means defaultMaxPollSpacing.
	MaxPollSpacing time.Duration

	vessels map[int64]*vesselState
	// shipTypes caches the type lookup so the hot path does not hit the
	// database per position report. Missing entries are re-checked, because a
	// vessel we have not yet classified must never be silently filtered.
	shipTypes map[int64]int
	// run counts unbroken stretches of polling. A vessel whose previous fix
	// was observed in an earlier run was not silent; we were. See Observe.
	run      int
	lastPoll time.Time
	// sink receives detections; nil means record to the database. Tests set
	// it to observe Observe without a store.
	sink func(ctx context.Context, fix *VesselFix, corridor, event string, started time.Time)
}

// VesselFix is one AIS position report, whatever network delivered it.
type VesselFix struct {
	MMSI    int64
	Lat     float64
	Lon     float64
	SOG     float64
	NavStat int
	// At is the time the vessel transmitted this position.
	At time.Time
}

type vesselState struct {
	corridor   string
	lastSeen   time.Time
	lastLat    float64
	run        int
	slowSince  *time.Time
	reportedAt time.Time
}

const (
	loiterSpeedKn   = 1.0
	loiterAfter     = 30 * time.Minute
	gapAfter        = 1 * time.Hour
	seaDedupeWindow = 12 * time.Hour
	stateTTL        = 6 * time.Hour

	defaultMaxPollSpacing = 40 * time.Minute

	// gapCoverageLatMin is the southern limit for AIS-gap detection. The
	// Finnish network's reception ends at about 57.4°N (measured 2026-08-29),
	// and the central-baltic corridor extends to 56.5°N. A ship sailing south
	// out of reception and back is not going dark; it is leaving our sight. A
	// gap counts only when both ends of the silence are well inside coverage.
	gapCoverageLatMin = 58.0
)

// Observe processes one poll's worth of fixes. It must see every vessel the
// network reports, not only those inside a corridor, because leaving a
// corridor is what ends a vessel's watch. polledAt is when the poll ran.
func (w *AISWatch) Observe(ctx context.Context, fixes []VesselFix, polledAt time.Time) {
	if w.vessels == nil {
		w.vessels = map[int64]*vesselState{}
		w.shipTypes = map[int64]int{}
	}
	spacing := w.MaxPollSpacing
	if spacing <= 0 {
		spacing = defaultMaxPollSpacing
	}
	if w.lastPoll.IsZero() || polledAt.Sub(w.lastPoll) > spacing {
		w.run++
	}
	w.lastPoll = polledAt

	for i := range fixes {
		w.handleFix(ctx, &fixes[i])
	}
	w.cleanup(polledAt)
}

func (w *AISWatch) handleFix(ctx context.Context, fix *VesselFix) {
	corridor := Sector(CableCorridors, fix.Lat, fix.Lon)
	st := w.vessels[fix.MMSI]

	if corridor == "" {
		// Left the corridor while transmitting. That is a normal exit, so
		// forget the vessel.
		delete(w.vessels, fix.MMSI)
		return
	}
	if st != nil && !fix.At.After(st.lastSeen) {
		// The network still holds the same transmission as last poll. That
		// is no new information, and it is how a dark vessel looks while it
		// stays dark.
		return
	}
	if st == nil {
		st = &vesselState{}
		w.vessels[fix.MMSI] = st
	} else if st.run != w.run {
		// The vessel's last fix was observed before a break in our polling.
		// The silence since then may be ours, not the ship's. When aisstream
		// fed this watch, every reconnect once flagged every vessel in every
		// corridor at once, with the outage as their "dark" period. Nor can a
		// loiter that began before the break be trusted to have continued
		// through it, so that clock restarts too.
		st.slowSince = nil
	} else if st.corridor != "" && fix.At.Sub(st.lastSeen) > gapAfter &&
		st.lastLat >= gapCoverageLatMin && fix.Lat >= gapCoverageLatMin {
		// Reappeared inside a corridor after going dark inside one.
		w.record(ctx, fix, corridor, "ais-gap", st.lastSeen)
	}
	st.corridor = corridor
	st.lastSeen = fix.At
	st.lastLat = fix.Lat
	st.run = w.run

	// A vessel reporting itself moored, at anchor or aground is stationary by
	// declaration, not by behaviour worth flagging.
	slow := fix.SOG < loiterSpeedKn && !stationaryByStatus(fix.NavStat)
	if !slow {
		st.slowSince = nil
		return
	}
	if st.slowSince == nil {
		t := fix.At
		st.slowSince = &t
		return
	}
	if fix.At.Sub(*st.slowSince) >= loiterAfter && fix.At.Sub(st.reportedAt) > seaDedupeWindow {
		// Service craft hold station for a living; only their loitering is
		// suppressed. An AIS gap on a pilot boat would still be reported,
		// because going dark is not part of anyone's job.
		if w.isServiceVessel(ctx, fix.MMSI) {
			st.reportedAt = fix.At // don't re-check this vessel every position
			return
		}
		w.record(ctx, fix, corridor, "loitering", *st.slowSince)
		st.reportedAt = fix.At
	}
}

func (w *AISWatch) record(ctx context.Context, fix *VesselFix, corridor, event string, started time.Time) {
	if w.sink != nil {
		w.sink(ctx, fix, corridor, event, started)
		return
	}
	// Position reports carry no name. The registry poll that follows every
	// position poll fills vessel_types, so the name is usually already there.
	name := ""
	if known, err := w.DB.LookupVesselTypes(ctx, []int64{fix.MMSI}); err == nil {
		name = known[fix.MMSI].Name
	}
	lat, lon := fix.Lat, fix.Lon
	sog := float32(fix.SOG)
	added, err := w.DB.InsertSeaEvent(ctx, &store.SeaEvent{
		MMSI:      fix.MMSI,
		ShipName:  name,
		Corridor:  corridor,
		Lat:       &lat,
		Lon:       &lon,
		SOG:       &sog,
		Event:     event,
		StartedAt: &started,
	}, seaDedupeWindow)
	if err != nil {
		w.Log.Error("sea event insert", "err", err)
		return
	}
	if added {
		w.Log.Info("sea event", "event", event, "mmsi", fix.MMSI,
			"name", name, "corridor", corridor)
	}
}

// stationaryByStatus reports whether an AIS navigational status already
// explains the vessel not moving: 1 at anchor, 5 moored, 6 aground.
func stationaryByStatus(navStatus int) bool {
	return navStatus == 1 || navStatus == 5 || navStatus == 6
}

// isServiceVessel looks up the AIS ship type, caching per process. An unknown
// vessel returns false — not-yet-classified is not the same as cleared, and
// filtering on absence would let any vessel opt out by omission.
func (w *AISWatch) isServiceVessel(ctx context.Context, mmsi int64) bool {
	if t, ok := w.shipTypes[mmsi]; ok {
		return store.IsServiceVessel(t)
	}
	t, ok := w.DB.VesselTypeOf(ctx, mmsi)
	if !ok {
		return false
	}
	w.shipTypes[mmsi] = t
	return store.IsServiceVessel(t)
}

func (w *AISWatch) cleanup(now time.Time) {
	cutoff := now.Add(-stateTTL)
	for mmsi, st := range w.vessels {
		if st.lastSeen.Before(cutoff) {
			delete(w.vessels, mmsi)
			delete(w.shipTypes, mmsi)
		}
	}
}

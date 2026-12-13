-- 1. Remove map pins outside the region.
--
-- The classifier was told to geocode "any place" an item names, so the venue
-- of a statement became the incident's pin: Brussels, the Pentagon, Ottawa,
-- Hong Kong, Abu Dhabi. The enricher now drops such pins at ingest
-- (enrich.InRegion); this clears the ones already stored. The bounds must
-- match enrich.regionLat*/regionLon*. The place name is kept.
--
-- Events are recomputed from their members on every collector run, but only
-- within a 120-day window, so older events are cleared here directly.
UPDATE incidents SET lat = NULL, lon = NULL
WHERE lat IS NOT NULL
  AND NOT (lat BETWEEN 49 AND 70 AND lon BETWEEN 9 AND 33);

UPDATE events SET lat = NULL, lon = NULL
WHERE lat IS NOT NULL
  AND NOT (lat BETWEEN 49 AND 70 AND lon BETWEEN 9 AND 33);

-- 2. Drop incidents.confidence.
--
-- It was never written: every row held the default 0. The confidence shown
-- to readers is the event's corroboration grade (events.confidence), and the
-- read path only fell back to this column for unclustered incidents, where
-- it served a misleading 0.
ALTER TABLE incidents DROP COLUMN IF EXISTS confidence;

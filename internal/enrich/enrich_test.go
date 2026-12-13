package enrich

import "testing"

func TestPassesPrefilter(t *testing.T) {
	cases := []struct {
		source, title string
		want          bool
	}{
		{"lrt-en", "GPS jamming disrupts flights over Lithuania", true},
		{"lrt-en", "Vilnius marathon draws record crowd", false},
		{"err-news", "Estonia expels Russian diplomat over espionage", true},
		{"err-news", "Estonian film wins festival award", false},
		{"euvsdisinfo", "Weekly disinfo review", true}, // always-relevant source
		{"notes-from-poland", "Drone incursion closes Warsaw airport", true},
		{"gdelt:example.com", "Undersea cable damaged in Baltic Sea", true},
		// Region implied by the source, threat term in text.
		{"reddit:r/lithuania", "Another drone spotted near the airport", true},
		{"reddit:r/lithuania", "Best kepta duona in Vilnius old town?", false},
		// Russian-language Telegram posts.
		{"tg:meduzalive", "В Литве заявили о новой диверсии на железной дороге", true},
		{"tg:meduzalive", "Новый альбом группы вышел сегодня", false},
		// Movement captions from Belarus-scoped channels: no country named,
		// town only — region is implied by the source.
		{"tg:belzhd_live", "Эшелон с военной техникой прошёл через Оршу", true},
		{"tg:belzhd_live", "Колонна танков замечена под Гродно", true},
		{"tg:belzhd_live", "Курс доллара снова вырос", false},
		// Nordic press. These carry the first report of most Baltic Sea cable
		// incidents, and before Swedish and Finnish terms were added every one
		// of them failed the region test and was dropped silently.
		{"svt-nyheter", "Misstänkt sabotage mot kabel i Östersjön", true},
		{"svt-nyheter", "Ryska fartyg observerade nära Gotland", true},
		{"svt-nyheter", "Melodifestivalen lockade rekordpublik", false},
		{"yle-news", "Undersea cable between Finland and Estonia damaged", true},
		{"yle-news", "Kaapeli katkesi Suomen ja Viron välillä", true},
		{"yle-news", "Helsinki cafe wins pastry award", false},
	}
	for _, c := range cases {
		if got := PassesPrefilter(c.source, c.title, ""); got != c.want {
			t.Errorf("PassesPrefilter(%q, %q) = %v, want %v", c.source, c.title, got, c.want)
		}
	}
}

func TestParseVerdicts(t *testing.T) {
	text := "Here are the results:\n```json\n" +
		`[{"id": 1, "relevant": true, "category": "gps-jamming", "countries": ["LT"], "severity": 3, "summary": "Jamming reported."},
		  {"id": 2, "relevant": false},
		  {"id": 3, "relevant": true, "category": "bogus", "countries": ["EE"], "severity": 9, "summary": "x"}]` +
		"\n```"
	verdicts, err := parseVerdicts(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(verdicts) != 3 {
		t.Fatalf("got %d verdicts", len(verdicts))
	}
	if !verdicts[0].Relevant || verdicts[0].Category != "gps-jamming" {
		t.Errorf("verdict 0: %+v", verdicts[0])
	}
	if verdicts[1].Relevant {
		t.Errorf("verdict 1 should be irrelevant")
	}
	// Unknown category falls back, severity clamps.
	if verdicts[2].Category != "political" || verdicts[2].Severity != 5 {
		t.Errorf("verdict 2 not sanitized: %+v", verdicts[2])
	}
}

func TestParseVerdictsNoJSON(t *testing.T) {
	if _, err := parseVerdicts("I cannot classify these items."); err == nil {
		t.Fatal("expected error for response without JSON")
	}
}

// Country tags outside the monitored region are dropped; an item left with
// none is not an incident here.
func TestParseVerdictsFiltersCountries(t *testing.T) {
	verdicts, err := parseVerdicts(`[
	  {"id": 1, "relevant": true, "category": "military", "countries": ["RU", "LT", "FI"], "severity": 2, "summary": "x"},
	  {"id": 2, "relevant": true, "category": "military", "countries": ["RU", "BY"], "severity": 2, "summary": "y"},
	  {"id": 3, "relevant": true, "category": "military", "countries": ["lt"], "severity": 2, "summary": "z"}]`)
	if err != nil {
		t.Fatal(err)
	}
	if got := verdicts[0].Countries; len(got) != 1 || got[0] != "LT" {
		t.Errorf("verdict 1 countries = %v, want [LT]", got)
	}
	if verdicts[1].Relevant {
		t.Error("verdict 2 with only off-region countries should be irrelevant")
	}
	if verdicts[2].Relevant {
		t.Error("verdict 3 with a malformed country code should be irrelevant")
	}
}

// Pins outside the region are the venue of a statement, not the incident,
// and are dropped while the place name survives. These are real places the
// classifier pinned in November–December 2026.
func TestParseVerdictsDropsOutOfRegionPins(t *testing.T) {
	text := `[
	  {"id": 1, "relevant": true, "category": "cyber", "countries": ["LV"], "severity": 1, "summary": "a", "place": "Ottawa, Canada", "lat": 45.42, "lon": -75.69},
	  {"id": 2, "relevant": true, "category": "political", "countries": ["EE"], "severity": 1, "summary": "b", "place": "Brussels, Belgium", "lat": 50.85, "lon": 4.35},
	  {"id": 3, "relevant": true, "category": "military", "countries": ["LT"], "severity": 2, "summary": "c", "place": "State Duma (Moscow)", "lat": 55.76, "lon": 37.62},
	  {"id": 4, "relevant": true, "category": "airspace-border", "countries": ["PL"], "severity": 3, "summary": "d", "place": "Przemyśl", "lat": 49.78, "lon": 22.77},
	  {"id": 5, "relevant": true, "category": "undersea-infrastructure", "countries": ["EE"], "severity": 3, "summary": "e", "place": "Gulf of Finland", "lat": 59.8, "lon": 25.0},
	  {"id": 6, "relevant": true, "category": "military", "countries": ["LT"], "severity": 2, "summary": "f", "place": "Pskov", "lat": 57.82, "lon": 28.33},
	  {"id": 7, "relevant": true, "category": "military", "countries": ["LT"], "severity": 2, "summary": "g", "place": "Vilnius", "lat": 54.69, "lon": null}
	]`
	verdicts, err := parseVerdicts(text)
	if err != nil {
		t.Fatal(err)
	}
	wantPin := map[int64]bool{1: false, 2: false, 3: false, 4: true, 5: true, 6: true, 7: false}
	for _, v := range verdicts {
		if got := v.Lat != nil && v.Lon != nil; got != wantPin[v.ID] {
			t.Errorf("item %d (%s): pinned = %v, want %v", v.ID, v.Place, got, wantPin[v.ID])
		}
		if (v.Lat == nil) != (v.Lon == nil) {
			t.Errorf("item %d: half a coordinate survived", v.ID)
		}
		if v.Place == "" {
			t.Errorf("item %d: place name dropped", v.ID)
		}
	}
}

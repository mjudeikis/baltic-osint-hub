package sources

import "time"

const (
	fast = 30 * time.Minute
	slow = 6 * time.Hour
)

// All returns every configured fetcher. Feed URLs verified 2026-08-29.
// Sources without a public feed (NKSC, TVP World) are reached only when the
// press or a Google News query picks them up.
//
// Deliberately NOT ingested, so the reasons are not rediscovered later:
//   - Shadowserver's daily country telemetry is the best open cyber signal for
//     this region, but their published terms forbid scraping. It needs their
//     permission first, which is not ours to assume.
//   - Großwald's Baltic Sea Security Tracker and ISW both forbid incorporation
//     into other datasets or mapping platforms. Cite and link, never ingest.
//   - Google's threat-intelligence blog serves an HTML shell at its advertised
//     RSS path, not a feed.
//
// Removed 2026-12-13 after failing every run for the 30 days of history
// kept (or longer):
//   - Reddit (r/BalticStates, r/lithuania, r/latvia, r/Eesti, r/poland): the
//     unauthenticated .rss listings answer 429 or 404 to any non-browser
//     client since 2026-11-17. Coming back needs an OAuth app (client
//     credentials against oauth.reddit.com). When they did work, 313 items
//     in a month yielded 9 incidents.
//   - Jamestown Foundation: 403 from its bot protection since 2026-12-07.
//     It refuses automated clients; we do not dress up as a browser.
//   - Elering: rss.xml now redirects to a 404; the site has no feed.
//   - Kommersant: connections time out from outside Russia. TASS, RIA,
//     Interfax and Zvezda cover the same official layer.
//   - Telegram MotolkoHelp: the channel's last post was 2025-02-05.
//     belzhd_live and belarusian_silovik cover Belarusian military movement.
//   - GDELT DOC API: never returned an article in the 30 days of history.
//     The query was rejected as "too short or too long" (the "invalid
//     character 'Y'" decode errors were that sentence), and every shorter,
//     valid query was answered 429 from the cluster's network. The raw
//     15-minute files are not a replacement: on 2026-12-13 a GKG slot held 684
//     documents worldwide, 11 of them located in LT/LV/EE/PL/BY, and none of
//     those was regional security news.
//   - lv-mod-lv: a second registration of lv-mod's feed URL.
func All() []Fetcher {
	feeds := []Fetcher{
		// Tier 2 — national English-language news.
		NewRSS("lrt-en", "https://www.lrt.lt/en/news-in-english?rss", "en", fast),
		NewRSS("err-news", "https://news.err.ee/rss", "en", fast),
		NewRSS("lsm-en", "https://eng.lsm.lv/rss/", "en", fast),
		NewRSS("notes-from-poland", "https://notesfrompoland.com/feed/", "en", fast),

		// Tier 1 — structured / institutional.
		NewRSS("euvsdisinfo", "https://euvsdisinfo.eu/feed/", "en", slow),
		NewRSS("cert-pl", "https://cert.pl/en/rss.xml", "en", slow),

		// Tier 3 — think tanks and government.
		NewRSS("cepa", "https://cepa.org/feed/", "en", slow),
		NewRSS("icds", "https://icds.ee/en/feed/", "en", slow),
		// Dormant, not broken: the feed is valid but its newest post was
		// 2026-09-20, outside the 14-day ingest window, so it finds 0 items.
		// Kept so it resumes on its own (see BECID below).
		NewRSS("warsaw-institute", "https://warsawinstitute.org/feed/", "en", slow),
		// Both ministries quietly abandoned their English feeds (kam.lt/en
		// stopped 2026-08-14, mil.ee/en 2026-07-31) while the native-language
		// ones stayed live; the enricher translates anyway. kam.lt without
		// "www": the www host has answered 520 (Cloudflare origin error) since
		// at least November 2026 while the bare domain serves the feed.
		NewRSS("lt-mod", "https://kam.lt/feed/", "lt", slow),
		NewRSS("ee-mil", "https://mil.ee/feed/", "et", slow),
		NewRSS("lv-mod", "https://www.mod.gov.lv/lv/rss.xml", "lv", slow),

		// Telegram — public channels commonly monitored for Russia/Belarus
		// OSINT, read via the t.me/s web preview. mod_russia and rybar are
		// monitored as primary sources of Russian military/propaganda
		// messaging, not as trusted reporting; classification handles framing.
		NewTelegram("meduzalive", "ru"),
		NewTelegram("astrapress", "ru"),
		NewTelegram("nexta_live", "ru"),
		NewTelegram("rybar", "ru"),
		NewTelegram("mod_russia", "ru"),
		// Military-movement tracking: the Belarusian railway workers'
		// community that reports military rail echelons (belzhd_live), and a
		// Rybar-adjacent RU military channel.
		NewTelegram("belzhd_live", "ru"),
		NewTelegram("milinfolive", "ru"),

		// Bluesky keyword monitors (unauthenticated search API).
		NewBluesky("baltic-jamming", `baltic jamming`),
		NewBluesky("baltic-sabotage", `baltic sabotage`),
		NewBluesky("baltic-airspace", `baltic airspace violation`),
	}
	return append(feeds, extraSources()...)
}

// extraSources are the second wave: national-language press, security services,
// EU agencies, and targeted Google News queries. Several exist specifically to
// balance the feed — arrests, prosecutions, deployments and procurement are
// news too, and a threat-only source list makes an ordinary week look dire.
// All URLs verified 2026-08-29.
func extraSources() []Fetcher {
	return []Fetcher{
		// --- Security services & national CERTs ---
		NewRSS("lt-vsd", "https://www.vsd.lt/rss/", "lt", slow),
		NewRSS("cert-lv", "https://cert.lv/en/feed/rss/all", "en", slow),
		NewRSS("ee-ria", "https://www.ria.ee/rss-feeds/rss.xml", "et", slow),

		// --- Government / defence (heavily favourable-leaning) ---
		NewRSS("ee-mod", "https://www.kaitseministeerium.ee/en/rss-feeds/rss.xml", "en", slow),
		NewRSS("ee-gov", "https://www.valitsus.ee/en/rss-feeds/rss.xml", "en", slow),
		NewRSS("ee-mfa", "https://vm.ee/en/rss-feeds/rss.xml", "en", slow),

		// --- EU agencies: interdictions, border ops, sanctions ---
		NewRSS("frontex", "https://frontex.europa.eu/media-centre/news/news-release/feed", "en", slow),
		NewRSS("europol", "https://www.europol.europa.eu/rss.xml", "en", slow),
		NewRSS("ec-press", "https://ec.europa.eu/commission/presscorner/api/rss?language=en", "en", slow),

		// --- National-language press (catches what the English editions omit) ---
		NewRSS("err-et", "https://www.err.ee/rss", "et", fast),
		NewRSS("err-ru", "https://rus.err.ee/rss", "ru", fast),
		NewRSS("postimees", "https://news.postimees.ee/rss", "et", fast),
		NewRSS("delfi-lv", "https://www.delfi.lv/rss.xml", "lv", fast),
		NewRSS("lsm-lv", "https://www.lsm.lv/rss/", "lv", fast),
		NewRSS("diena-lv", "https://www.diena.lv/rss", "lv", slow),
		NewRSS("15min-lt", "https://www.15min.lt/rss", "lt", fast),
		// Delfi retired the old /rss/feeds/*.xml endpoints (frozen at
		// 2026-08-12, still served with a 200); v2 channel feeds replaced them.
		NewRSS("delfi-lt", "https://feed.delfi.lt/v2/channel/global-lt?format=rss", "lt", fast),
		NewRSS("defence24-pl", "https://defence24.pl/rss", "pl", fast),
		NewRSS("tvn24", "https://tvn24.pl/najnowsze.xml", "pl", fast),
		NewRSS("rzeczpospolita", "https://www.rp.pl/rss/1019", "pl", slow),
		NewRSS("bnn", "https://bnn-news.com/feed", "en", slow),

		// --- Research & investigation ---
		NewRSS("osw-warsaw", "https://www.osw.waw.pl/en/rss.xml", "en", slow),
		NewRSS("bellingcat", "https://www.bellingcat.com/feed/", "en", slow),
		NewRSS("disinfolab", "https://www.disinfo.eu/feed/", "en", slow),

		// --- Regional fact-checking hubs (EDMO) ---
		// BECID is the Baltic EDMO hub (Tartu, Re:Baltica, Delfi EE/LT) and
		// FACT hub also covers LT/LV/EE. Both publish analysis rather than
		// data, so they are ingested as reporting; the classifier drops the
		// training-and-events items that make up much of the feed.
		//
		// BECID's newest post when this was added was 10 June 2026, so it
		// yields nothing under the 14-day ingest window — that is the feed
		// being dormant, not a fetcher bug. Kept so it resumes on its own if
		// they start publishing again. The regional disinfo-analysis
		// ecosystem is generally quiet: Debunk.org managed four posts in all
		// of 2026.
		NewRSS("becid", "https://becid.ut.ee/feed/", "en", slow),
		NewRSS("fact-hub", "https://fact-hub.eu/feed/", "en", slow),

		// --- Cyber reporting ---
		// Recorded Future's newsroom, one of the very few threat-intelligence
		// outlets with an open feed — most of that industry publishes nothing
		// machine-readable without a sales conversation. Carries only a handful
		// of items per fetch, so it is polled on the fast interval.
		NewRSS("the-record", "https://therecord.media/feed", "en", fast),

		// --- Maritime: cable incidents and shadow-fleet reporting ---
		NewRSS("maritime-exec", "https://maritime-executive.com/articles.rss", "en", slow),

		// --- Nordic press: the Baltic Sea half of the watch ---
		// Undersea infrastructure is one of our ten categories, but until these
		// were added every source sat on the southern and eastern shore. The
		// cables that matter run Finland–Estonia (Balticconnector, EstLink) and
		// Sweden–Baltic, and those incidents are routinely broken by Finnish
		// and Swedish newsrooms hours before the Baltic press picks them up.
		// Neither country is in our monitored set; they are here because what
		// happens in their waters lands on LT/LV/EE/PL.
		//
		// Yle permits RSS reuse for headlines that link back to the original
		// but forbids copying article text, so it is headlines-only.
		NewRSS("yle-news", "https://feeds.yle.fi/uutiset/v1/recent.rss?publisherIds=YLE_NEWS", "en", fast).HeadlinesOnly(),
		NewRSS("svt-nyheter", "https://www.svt.se/rss.xml", "sv", fast),

		// --- Independent Russian-language press in exile ---
		// Classified independent, not state-controlled: the distinction is the
		// whole point of the credibility field. They cover Russian domestic
		// decision-making that state wires present only after the fact.
		NewRSS("moscow-times", "https://www.themoscowtimes.com/rss/news", "en", fast),
		NewRSS("novaya-europe", "https://novayagazeta.eu/feed/rss", "ru", slow),
		NewRSS("meduza-en", "https://meduza.io/rss/en/all", "en", fast),

		// --- Targeted Google News queries. These are the main lever for a
		// balanced feed: the arrests queries and gnews-nato exist to surface
		// interdictions and reinforcement, which generic threat feeds
		// under-report.
		//
		// The arrests query used to be one flat OR chain of countries and
		// verbs, which Google read loosely enough to match old features and
		// almost nothing current: 1 new item in the 30 days to 2026-12-13.
		// Grouped, and split by language, the same week returned 7 English,
		// 10 Polish and 2 Latvian items, nearly all real arrests or verdicts.
		// Estonian returned none that week; it is kept because KAPO cases are
		// reported first in Estonian and the query costs one request.
		NewGoogleNews("gnews-arrests", "(Lithuania OR Latvia OR Estonia OR Poland) (spy OR espionage OR sabotage OR saboteur) (arrested OR detained OR charged OR convicted OR sentenced)", "en", "US:en"),
		NewGoogleNews("gnews-arrests-pl", "(szpieg OR szpiegostwo OR dywersja OR sabotaż) (zatrzymany OR zatrzymani OR zarzuty OR skazany OR ABW)", "pl", "PL:pl"),
		NewGoogleNews("gnews-arrests-lv", "(spiegošana OR spiegs OR sabotāža OR diversija) (aizturēts OR apsūdzēts OR notiesāts OR VDD)", "lv", "LV:lv"),
		NewGoogleNews("gnews-arrests-et", "(spioon OR spionaaž OR sabotaaž OR õõnestustegevus) (vahistati OR kinni OR süüdistus OR mõisteti OR KAPO)", "et", "EE:et"),
		NewGoogleNews("gnews-nato", "NATO Baltic deployment OR reinforcement OR air defence", "en", "US:en"),
		NewGoogleNews("gnews-cable", "Baltic Sea cable OR pipeline damage vessel", "en", "US:en"),
		NewGoogleNews("gnews-lt", "sabotažas OR diversija OR šnipinėjimas", "lt", "LT:lt"),

		// --- Russian and Belarusian state media ---
		// The official layer. Telegram already gives us the propaganda and the
		// exile-press layers, but formal signalling — exercise announcements,
		// policy statements, ministry releases — happens on the wires. Every
		// one of these is classified state-controlled: monitored as evidence
		// of messaging, marked in the UI, and excluded from the posture
		// reading so an adversary cannot move our own threat gauge.
		NewRSS("tass-en", "https://tass.com/rss/v2.xml", "en", fast),
		NewRSS("tass-ru", "https://tass.ru/rss/v2.xml", "ru", fast),
		NewRSS("ria", "https://ria.ru/export/rss2/index.xml", "ru", fast),
		NewRSS("interfax", "https://www.interfax.ru/rss.asp", "ru", fast),
		NewRSS("zvezda", "https://tvzvezda.ru/export/rss.xml", "ru", slow),
		NewRSS("belta", "https://www.belta.by/rss", "ru", slow),

		// Kaliningrad regional press publishes no reachable feed (klops,
		// newkaliningrad and rugrad all refuse automated clients), so the
		// exclave's local reporting is covered by a scoped news query instead.
		NewGoogleNews("gnews-kaliningrad", "Калининград учения OR военные OR полигон OR железная дорога", "ru", "RU:ru"),

		// --- Telegram: Belarus monitoring and Russian investigative outlets ---
		NewTelegram("zerkalo_io", "ru"),
		NewTelegram("belarusian_silovik", "ru"),
		NewTelegram("belamova", "ru"),
		NewTelegram("mediazzzona", "ru"),
		NewTelegram("theinsider", "ru"),
		NewTelegram("LRT_lt", "lt"),
		// Kremlin-aligned outlet targeting Baltic audiences — monitored to see
		// the narrative aimed at the region, never as reporting.
		NewTelegram("baltnews", "ru"),
	}
}

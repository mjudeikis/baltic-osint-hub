import { useEffect, useState } from "react";
import { SourceStatus } from "../api";
import { freshness, relative } from "../freshness";
import { cssColor, textColor } from "../taxonomy";

// Direct links to the methodology, not the repository root: the auditability
// claim depends on a reader being able to reach these in one click.
export const METHODOLOGY_DOCS = [
  { label: "Methodology", href: "https://github.com/mjudeikis/baltic-osint-hub/blob/main/docs/methodology.md" },
  { label: "SAR detection", href: "https://github.com/mjudeikis/baltic-osint-hub/blob/main/docs/sar-detection.md" },
  { label: "Watchlist", href: "https://github.com/mjudeikis/baltic-osint-hub/blob/main/docs/watchlist.md" },
  { label: "Ukraine 2021–22 baseline", href: "https://github.com/mjudeikis/baltic-osint-hub/blob/main/docs/ukraine-2021-22.md" },
];

export default function StatusBanner({ sources }: { sources: SourceStatus[] }) {
  // Re-render on a timer so "14 min ago" stays honest on a dashboard that is
  // left open; the data itself is refetched by App.
  const [, tick] = useState(0);
  useEffect(() => {
    const id = setInterval(() => tick((n) => n + 1), 30_000);
    return () => clearInterval(id);
  }, []);

  if (sources.length === 0) {
    return (
      <div className="banner" role="status">
        <span style={{ color: "var(--text-muted)" }}>Loading collection status…</span>
      </div>
    );
  }

  const { lastRun, age, state } = freshness(sources);
  const failing = sources.filter((s) => s.error);

  // ◆/◇ are status-alarm glyphs; ▲/▼ are reserved for tone direction.
  const status =
    state === "stalled"
      ? { label: "Collection stalled", symbol: "◆", cssVar: "--status-critical" }
      : state === "stale"
        ? { label: "Data may be stale", symbol: "◇", cssVar: "--status-warning" }
        : { label: "Live", symbol: "●", cssVar: "--status-good" };

  return (
    <div className="banner" role="status">
      <span className="level" style={{ color: textColor(status.cssVar) }}>
        <span className="dot" style={{ background: cssColor(status.cssVar) }} />
        {status.symbol} {status.label}
      </span>
      <span>
        Last sync{" "}
        <strong title={lastRun?.toLocaleString("en-GB")}>{relative(age)}</strong>
      </span>
      <span className="banner-sep">·</span>
      <span>
        {sources.length - failing.length}/{sources.length} sources OK
        {/* Hover-only titles are invisible to touch and screen readers, so
            few names appear inline; long lists defer to the Sources table,
            which spells every error out. */}
        {failing.length > 0 && failing.length <= 3 && (
          <span> (failing: {failing.map((f) => f.source).join(", ")})</span>
        )}
        {failing.length > 3 && (
          <span>
            {" "}
            ({failing.length} failing — <a href="#sources">see Sources</a>)
          </span>
        )}
      </span>
      <span className="banner-sep">·</span>
      <span style={{ color: "var(--text-muted)" }}>collector runs hourly</span>
      <a
        className="banner-repo"
        href={METHODOLOGY_DOCS[0]!.href}
        target="_blank"
        rel="noopener noreferrer"
        title="Read the methodology — how events are counted, classified and scored"
      >
        <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true" fill="currentColor">
          <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82a7.4 7.4 0 0 1 2-.27c.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8Z" />
        </svg>
        Methodology
      </a>
      {/* Pre-filled with what the reader was looking at, so a misclassified
          item or a wrong site can be reported without retyping the context. */}
      <a
        className="banner-issue"
        href={issueURL(lastRun, failing.length, sources.length)}
        target="_blank"
        rel="noopener noreferrer"
        title="Report a misclassified item, a wrong site, or anything that looks off"
      >
        <svg className="icon" viewBox="0 0 24 24" width="14" height="14" aria-hidden="true">
          <path d="M4 22V4a1 1 0 0 1 .4-.8A6 6 0 0 1 8 2c3 0 5 2 7.33 2q2 0 3.87-1.33a.5.5 0 0 1 .8.4V14a1 1 0 0 1-.4.8A6 6 0 0 1 16 16c-3 0-5-2-8-2a6 6 0 0 0-4 1.53" />
        </svg>
        Report an issue
      </a>
    </div>
  );
}

// Classification is automated and will get things wrong; the fastest way to
// improve it is to make reporting an error trivial. The body carries the
// context a maintainer would otherwise have to ask for.
function issueURL(lastRun: Date | null, failing: number, total: number): string {
  const body = [
    "<!-- What looks wrong? A misclassified item, a wrong tone, a site in the",
    "     wrong place, or a source that should be added or removed. -->",
    "",
    "**What I saw:**",
    "",
    "**What I expected:**",
    "",
    "---",
    `Page: ${typeof location !== "undefined" ? location.href : ""}`,
    `Last sync: ${lastRun ? lastRun.toISOString() : "unknown"}`,
    `Sources: ${total - failing}/${total} healthy`,
    `Reported: ${new Date().toISOString()}`,
  ].join("\n");
  const q = new URLSearchParams({ title: "", body });
  return `https://github.com/mjudeikis/baltic-osint-hub/issues/new?${q}`;
}

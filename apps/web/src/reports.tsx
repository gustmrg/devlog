import { useEffect, useState } from "react";
import { api, today } from "./api";
type Totals = {
  minutes: number;
  billable_minutes: number;
  amount_cents: Record<string, number>;
  estimate_minutes: number;
  deliveries: Record<string, number>;
};
type Report = {
  total: Totals;
  groups: Record<string, Record<string, Totals>>;
  daily_target_minutes: number;
  highlights: { source: string; description: string }[];
};
function week(day: string) {
  const d = new Date(day + "T12:00:00Z");
  d.setUTCDate(d.getUTCDate() - ((d.getUTCDay() + 6) % 7));
  return Array.from({ length: 7 }, (_, i) =>
    new Date(d.getTime() + i * 86400000).toISOString().slice(0, 10),
  );
}
const hours = (m: number) => (m / 60).toFixed(2);
const amounts = (t: Totals) =>
  Object.entries(t.amount_cents)
    .map(([c, n]) => c + " " + (n / 100).toFixed(2))
    .join(" / ") || "-";
export function Reports({
  zone,
  dashboard,
}: {
  zone: string;
  dashboard: boolean;
}) {
  const days = week(today(zone));
  const [from, F] = useState(days[0]),
    [to, T] = useState(days[6]),
    [group, G] = useState("project"),
    [r, R] = useState<Report>(),
    [error, E] = useState(""),
    [style, S] = useState(""),
    [markdown, M] = useState(""),
    [client, C] = useState(""),
    [project, P] = useState(""),
    [projects, PS] = useState<any[]>([]);
  const q = new URLSearchParams({
    from,
    to,
    client,
    project_id: project,
  }).toString();
  useEffect(() => {
    api("projects")
      .then(PS)
      .catch((e) => E(String(e)));
  }, []);
  useEffect(() => {
    let active = true;
    M("");
    api((dashboard ? "dashboard" : "reports/summary") + "?" + q)
      .then((v) => {
        if (active) {
          R(v);
          E("");
        }
      })
      .catch((e) => {
        if (active) E(String(e));
      });
    return () => {
      active = false;
    };
  }, [q, dashboard]);
  async function generate() {
    try {
      const res = await fetch("/api/reports/activity?" + q, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ ai: !!style, style }),
      });
      if (!res.ok) throw Error((await res.json()).error.message);
      M(await res.text());
    } catch (e) {
      E(String(e));
    }
  }
  return (
    <>
      <h1>{dashboard ? "Dashboard" : "Reports"}</h1>
      <section>
        <label>
          From
          <input type="date" value={from} onChange={(e) => F(e.target.value)} />
        </label>
        <label>
          Through
          <input type="date" value={to} onChange={(e) => T(e.target.value)} />
        </label>
      </section>
      <label>
        Client
        <input value={client} onChange={(e) => C(e.target.value)} />
      </label>
      <label>
        Project
        <select value={project} onChange={(e) => P(e.target.value)}>
          <option value="">All projects</option>
          {projects.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
      </label>
      {error && <p role="alert">{error}</p>}
      {r && (
        <>
          <section>
            <article>
              <h2>{hours(r.total.minutes)} h</h2>
              <p>
                {hours(r.total.billable_minutes)} h billable /{" "}
                {hours(r.total.minutes - r.total.billable_minutes)} h
                non-billable
              </p>
            </article>
            <article>
              <h2>Receivable</h2>
              {amounts(r.total)}
            </article>
          </section>
          <label>
            Group by
            <select value={group} onChange={(e) => G(e.target.value)}>
              {["project", "client", "ticket", "tag", "day"].map((g) => (
                <option key={g}>{g}</option>
              ))}
            </select>
          </label>
          <table>
            <thead>
              <tr>
                {[
                  "Group",
                  "Hours",
                  "Billable hours",
                  "Estimate (h)",
                  "Receivable",
                  "Deliveries",
                ].map((v) => (
                  <th key={v}>{v}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {Object.entries(r.groups[group] || {}).map(([k, t]) => (
                <tr key={k}>
                  <td>{k}</td>
                  <td>{hours(t.minutes)}</td>
                  <td>{hours(t.billable_minutes)}</td>
                  <td>
                    {t.estimate_minutes ? hours(t.estimate_minutes) : "-"}
                  </td>
                  <td>{amounts(t)}</td>
                  <td>
                    {Object.entries(t.deliveries)
                      .map(([kind, n]) => n + " " + kind)
                      .join(", ")}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {dashboard ? (
            <>
              <h2>Week of {from}</h2>
              {from &&
                week(from).map((day) => (
                  <p key={day}>
                    {day}{" "}
                    <meter
                      min={0}
                      max={r.daily_target_minutes}
                      value={r.groups.day?.[day]?.minutes || 0}
                    />{" "}
                    {hours(r.groups.day?.[day]?.minutes || 0)} /{" "}
                    {hours(r.daily_target_minutes)} h
                  </p>
                ))}
              <h2>Deliveries</h2>
              {Object.entries(r.total.deliveries).map(([k, n]) => (
                <p key={k}>
                  {k}: {n}
                </p>
              ))}
              {r.highlights.map((h) => (
                <p key={h.source}>{h.description}</p>
              ))}
            </>
          ) : (
            <>
              <a href={"/api/reports/export.csv?" + q}>
                Download timesheet CSV
              </a>
              <h2>Activity report</h2>
              <label>
                Writing style
                <select value={style} onChange={(e) => S(e.target.value)}>
                  <option value="">Deterministic Markdown</option>
                  {["concise", "detailed", "formal", "impersonal"].map((s) => (
                    <option key={s}>{s}</option>
                  ))}
                </select>
              </label>
              <button onClick={generate}>Generate Markdown</button>
              {markdown && (
                <>
                  <a
                    download="activity.md"
                    href={
                      "data:text/markdown;charset=utf-8," +
                      encodeURIComponent(markdown)
                    }
                  >
                    Download Markdown
                  </a>
                  <pre>{markdown}</pre>
                </>
              )}
            </>
          )}
        </>
      )}
    </>
  );
}

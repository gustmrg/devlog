import { useEffect, useState } from "react";
import {
  Clock,
  Download,
  FileDown,
  FileText,
  Package,
  Receipt,
  Sparkles,
  Wallet,
  type LucideIcon,
} from "lucide-react";
import { api, today } from "@/lib/api";
import { Empty, ErrorAlert, PageHeader } from "@/components/form";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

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
const weekday = (day: string) =>
  new Date(day + "T12:00:00Z").toLocaleDateString([], {
    weekday: "short",
    day: "2-digit",
    month: "short",
    timeZone: "UTC",
  });

function Stat({
  icon: Icon,
  label,
  value,
  hint,
}: {
  icon: LucideIcon;
  label: string;
  value: string;
  hint?: string;
}) {
  return (
    <Card>
      <CardHeader>
        <CardDescription className="flex items-center gap-2">
          <Icon className="size-4" />
          {label}
        </CardDescription>
        <CardTitle className="text-2xl font-semibold tabular-nums">
          {value}
        </CardTitle>
        {hint && <p className="text-xs text-muted-foreground">{hint}</p>}
      </CardHeader>
    </Card>
  );
}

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
      <PageHeader
        title={dashboard ? "Dashboard" : "Reports"}
        description={
          dashboard
            ? "Hours, receivables, and deliveries against your daily target."
            : "Timesheets and activity reports for a period."
        }
      />
      <Card size="sm">
        <CardContent className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div className="grid gap-2">
            <Label htmlFor="report-from">From</Label>
            <Input
              id="report-from"
              type="date"
              value={from}
              onChange={(e) => F(e.target.value)}
            />
          </div>
          <div className="grid gap-2">
            <Label htmlFor="report-to">Through</Label>
            <Input
              id="report-to"
              type="date"
              value={to}
              onChange={(e) => T(e.target.value)}
            />
          </div>
          <div className="grid gap-2">
            <Label htmlFor="report-client">Client</Label>
            <Input
              id="report-client"
              value={client}
              onChange={(e) => C(e.target.value)}
            />
          </div>
          <div className="grid gap-2">
            <Label htmlFor="report-project">Project</Label>
            <NativeSelect
              id="report-project"
              value={project}
              onChange={(e) => P(e.target.value)}
              className="w-full"
            >
              <NativeSelectOption value="">All projects</NativeSelectOption>
              {projects.map((p) => (
                <NativeSelectOption key={p.id} value={p.id}>
                  {p.name}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </div>
        </CardContent>
      </Card>
      <ErrorAlert message={error} />
      {r && (
        <>
          <div className="grid gap-4 sm:grid-cols-3">
            <Stat icon={Clock} label="Total" value={hours(r.total.minutes) + " h"} />
            <Stat
              icon={Wallet}
              label="Billable"
              value={hours(r.total.billable_minutes) + " h"}
              hint={
                hours(r.total.minutes - r.total.billable_minutes) +
                " h non-billable"
              }
            />
            <Stat icon={Receipt} label="Receivable" value={amounts(r.total)} />
          </div>
          {dashboard && (
            <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1.5fr)_minmax(0,1fr)]">
              <Card>
                <CardHeader>
                  <CardTitle>Week of {from}</CardTitle>
                  <CardDescription>
                    Daily target {hours(r.daily_target_minutes)} h
                  </CardDescription>
                </CardHeader>
                <CardContent className="grid gap-3">
                  {from &&
                    week(from).map((day) => {
                      const m = r.groups.day?.[day]?.minutes || 0;
                      const pct = r.daily_target_minutes
                        ? Math.min(100, (m / r.daily_target_minutes) * 100)
                        : 0;
                      return (
                        <div
                          key={day}
                          className="grid grid-cols-[6.5rem_1fr_3.5rem] items-center gap-3 text-sm"
                        >
                          <span className="text-muted-foreground">
                            {weekday(day)}
                          </span>
                          <div
                            role="meter"
                            aria-valuemin={0}
                            aria-valuemax={r.daily_target_minutes}
                            aria-valuenow={m}
                            className="h-2 overflow-hidden rounded-full bg-muted"
                          >
                            <div
                              className="h-full rounded-full bg-primary"
                              style={{ width: pct + "%" }}
                            />
                          </div>
                          <span className="text-right tabular-nums">
                            {hours(m)} h
                          </span>
                        </div>
                      );
                    })}
                </CardContent>
              </Card>
              <Card>
                <CardHeader>
                  <CardTitle>Deliveries</CardTitle>
                </CardHeader>
                <CardContent className="grid gap-4">
                  {Object.keys(r.total.deliveries).length ? (
                    <div className="flex flex-wrap gap-2">
                      {Object.entries(r.total.deliveries).map(([k, n]) => (
                        <Badge key={k} variant="secondary">
                          <Package />
                          {n} {k}
                        </Badge>
                      ))}
                    </div>
                  ) : (
                    <p className="text-sm text-muted-foreground">
                      No deliveries.
                    </p>
                  )}
                  {r.highlights.length > 0 && (
                    <ul className="grid gap-2 border-t pt-4 text-sm">
                      {r.highlights.map((h) => (
                        <li key={h.source} className="flex gap-2">
                          <Sparkles className="mt-0.5 size-4 shrink-0 text-primary" />
                          {h.description}
                        </li>
                      ))}
                    </ul>
                  )}
                </CardContent>
              </Card>
            </div>
          )}
          <Card className="pb-0">
            <CardHeader>
              <CardTitle>Breakdown</CardTitle>
              <CardAction>
                <NativeSelect
                  size="sm"
                  aria-label="Group by"
                  value={group}
                  onChange={(e) => G(e.target.value)}
                >
                  {["project", "client", "ticket", "tag", "day"].map((g) => (
                    <NativeSelectOption key={g} value={g}>
                      By {g}
                    </NativeSelectOption>
                  ))}
                </NativeSelect>
              </CardAction>
            </CardHeader>
            {Object.keys(r.groups[group] || {}).length ? (
              <Table>
                <TableHeader>
                  <TableRow>
                    {[
                      "Group",
                      "Hours",
                      "Billable hours",
                      "Estimate (h)",
                      "Receivable",
                      "Deliveries",
                    ].map((v, i) => (
                      <TableHead
                        key={v}
                        className={i ? (i < 4 ? "text-right" : "") : "pl-4"}
                      >
                        {v}
                      </TableHead>
                    ))}
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {Object.entries(r.groups[group] || {}).map(([k, t]) => (
                    <TableRow key={k}>
                      <TableCell className="pl-4 font-medium">{k}</TableCell>
                      <TableCell className="text-right tabular-nums">
                        {hours(t.minutes)}
                      </TableCell>
                      <TableCell className="text-right tabular-nums">
                        {hours(t.billable_minutes)}
                      </TableCell>
                      <TableCell className="text-right tabular-nums">
                        {t.estimate_minutes ? hours(t.estimate_minutes) : "-"}
                      </TableCell>
                      <TableCell>{amounts(t)}</TableCell>
                      <TableCell>
                        {Object.entries(t.deliveries)
                          .map(([kind, n]) => n + " " + kind)
                          .join(", ")}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : (
              <Empty>No time in this period.</Empty>
            )}
          </Card>
          {!dashboard && (
            <Card>
              <CardHeader>
                <CardTitle>Activity report</CardTitle>
                <CardDescription>
                  Generate a Markdown summary of the period, optionally written
                  by AI in a given style.
                </CardDescription>
                <CardAction>
                  <Button variant="outline" asChild>
                    <a href={"/api/reports/export.csv?" + q}>
                      <FileDown />
                      Timesheet CSV
                    </a>
                  </Button>
                </CardAction>
              </CardHeader>
              <CardContent className="grid gap-4">
                <div className="flex flex-wrap items-end gap-2">
                  <div className="grid gap-2">
                    <Label htmlFor="report-style">Writing style</Label>
                    <NativeSelect
                      id="report-style"
                      value={style}
                      onChange={(e) => S(e.target.value)}
                    >
                      <NativeSelectOption value="">
                        Deterministic Markdown
                      </NativeSelectOption>
                      {["concise", "detailed", "formal", "impersonal"].map(
                        (s) => (
                          <NativeSelectOption key={s} value={s}>
                            {s}
                          </NativeSelectOption>
                        ),
                      )}
                    </NativeSelect>
                  </div>
                  <Button onClick={generate}>
                    <FileText />
                    Generate Markdown
                  </Button>
                  {markdown && (
                    <Button variant="outline" asChild>
                      <a
                        download="activity.md"
                        href={
                          "data:text/markdown;charset=utf-8," +
                          encodeURIComponent(markdown)
                        }
                      >
                        <Download />
                        Download Markdown
                      </a>
                    </Button>
                  )}
                </div>
                {markdown && (
                  <pre className="max-h-[32rem] overflow-auto rounded-lg bg-muted p-4 text-xs whitespace-pre-wrap [overflow-wrap:anywhere]">
                    {markdown}
                  </pre>
                )}
              </CardContent>
            </Card>
          )}
        </>
      )}
    </>
  );
}

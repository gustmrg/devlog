import { useEffect, useState } from "react";
import { Play, Save, Square, Trash2, X } from "lucide-react";
import { cn } from "@/lib/utils";
import { api, duration, list, today, words, type Item } from "@/lib/api";
import { Empty, ErrorAlert, Field, Form, PageHeader } from "@/components/form";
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
import { Suggestions } from "@/pages/suggestions";

export function Day({ zone }: { zone: string }) {
  const [day, setDay] = useState(today(zone)),
    [projects, setP] = useState<Item[]>([]),
    [tags, setT] = useState<Item[]>([]),
    [rows, setRows] = useState<Item[]>([]),
    [timer, setTimer] = useState<Item | null>(null),
    [edit, setEdit] = useState<Item | null>(null),
    [error, fail] = useState("");
  const refresh = async () => {
    const [p, t, r, clock] = await Promise.all([
      list("projects"),
      list("tags"),
      list("time-entries?from=" + day + "&to=" + day),
      api("timer"),
    ]);
    setP(p);
    setT(t);
    setRows(r);
    setTimer(clock);
  };
  useEffect(() => {
    setEdit(null);
    refresh().catch((e) => fail(String(e)));
  }, [day]);
  const total = rows.reduce((s, r) => s + (r.day_minutes ?? r.minutes ?? 0), 0);
  return (
    <>
      <PageHeader
        title="Day"
        description="Record time, run the timer, and review the day's activity."
      >
        <Input
          aria-label="Selected day"
          type="date"
          value={day}
          onChange={(e) => setDay(e.target.value)}
          className="w-auto"
        />
      </PageHeader>
      <ErrorAlert message={error} />
      {timer && (
        <Card className="flex-row items-center gap-3 px-4 ring-primary/30">
          <span className="relative flex size-2.5">
            <span className="absolute inline-flex size-full animate-ping rounded-full bg-primary opacity-75" />
            <span className="relative inline-flex size-2.5 rounded-full bg-primary" />
          </span>
          <div className="grid flex-1 gap-0.5">
            <span className="text-xs text-muted-foreground">Timer running</span>
            <span className="font-medium">
              {timer.description || "Untitled"}
            </span>
          </div>
          <Form
            submit={async () => {
              await api("timer/stop", "POST");
              await refresh();
            }}
          >
            <Button variant="destructive">
              <Square />
              Stop
            </Button>
          </Form>
        </Card>
      )}
      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)]">
        <Card className="gap-0 pb-0">
          <CardHeader className="border-b">
            <CardTitle>Time entries</CardTitle>
            <CardDescription>
              {rows.length} {rows.length === 1 ? "entry" : "entries"}
            </CardDescription>
            <CardAction>
              <Badge variant="secondary">{duration(total)}</Badge>
            </CardAction>
          </CardHeader>
          {rows.length ? (
            <ul className="divide-y">
              {rows.map((r) => {
                const project = projects.find((p) => p.id === r.project_id);
                const minutes = r.day_minutes ?? r.minutes;
                return (
                  <li key={r.id}>
                    <button
                      onClick={() => setEdit(r)}
                      className={cn(
                        "flex w-full items-center gap-3 px-4 py-3 text-left transition-colors hover:bg-muted",
                        r.id === edit?.id && "bg-muted",
                      )}
                    >
                      <span
                        className="size-2.5 shrink-0 rounded-full"
                        style={{ background: project?.color || "var(--border)" }}
                      />
                      <span className="grid flex-1 gap-0.5 overflow-hidden">
                        <span className="truncate font-medium">
                          {r.description || "Untitled"}
                        </span>
                        <span className="truncate text-xs text-muted-foreground">
                          {project?.name || "Unassigned"}
                          {r.tickets?.length ? " · " + r.tickets.join(", ") : ""}
                        </span>
                      </span>
                      {minutes != null ? (
                        <span className="text-sm tabular-nums">
                          {duration(minutes)}
                        </span>
                      ) : (
                        <Badge>Running</Badge>
                      )}
                    </button>
                  </li>
                );
              })}
            </ul>
          ) : (
            <Empty>No time recorded.</Empty>
          )}
        </Card>
        <Card key={edit?.id || day}>
          <CardHeader>
            <CardTitle>{edit ? "Edit entry" : "Record time"}</CardTitle>
            <CardDescription>
              Enter a duration, or a start and end time.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Form
              className="sm:grid-cols-2"
              submit={async (d) => {
                const action = d.get("action");
                if (action === "delete") {
                  if (!confirm("Delete this entry?")) return;
                  await api("time-entries/" + edit!.id, "DELETE");
                } else {
                  const body: Record<string, unknown> = {
                    description: d.get("description"),
                    project_id: d.get("project") || null,
                    tickets: words(d.get("tickets")),
                    tags: d.getAll("tags"),
                  };
                  if (d.get("billable") !== "default")
                    body.billable = d.get("billable") === "yes";
                  if (action === "timer")
                    await api("timer/start", "POST", body);
                  else {
                    const start = d.get("start"),
                      end = d.get("end");
                    Object.assign(
                      body,
                      start || end
                        ? {
                            start_at: new Date(String(start)).toISOString(),
                            end_at: new Date(String(end)).toISOString(),
                          }
                        : {
                            day,
                            minutes: Number(d.get("minutes")),
                            start_at: null,
                            end_at: null,
                          },
                    );
                    await api(
                      "time-entries" + (edit ? "/" + edit.id : ""),
                      edit ? "PATCH" : "POST",
                      body,
                    );
                  }
                }
                setEdit(null);
                await refresh();
              }}
            >
              <Field
                name="description"
                label="Description"
                value={edit?.description}
                className="sm:col-span-2"
              />
              <div className="grid gap-2">
                <Label htmlFor="field-project">Project</Label>
                <NativeSelect
                  id="field-project"
                  name="project"
                  defaultValue={edit?.project_id || ""}
                  className="w-full"
                >
                  <NativeSelectOption value="">Unassigned</NativeSelectOption>
                  {projects
                    .filter((p) => !p.archived_at || p.id === edit?.project_id)
                    .map((p) => (
                      <NativeSelectOption key={p.id} value={p.id}>
                        {p.name}
                      </NativeSelectOption>
                    ))}
                </NativeSelect>
              </div>
              <div className="grid gap-2">
                <Label htmlFor="field-billable">Billing</Label>
                <NativeSelect
                  id="field-billable"
                  name="billable"
                  defaultValue={
                    edit ? (edit.billable ? "yes" : "no") : "default"
                  }
                  className="w-full"
                >
                  <NativeSelectOption value="default">
                    Project default
                  </NativeSelectOption>
                  <NativeSelectOption value="yes">Billable</NativeSelectOption>
                  <NativeSelectOption value="no">Non-billable</NativeSelectOption>
                </NativeSelect>
              </div>
              <Field
                name="tickets"
                label="Tickets"
                placeholder="ABC-123, ABC-124"
                value={edit?.tickets?.join(", ")}
                className="sm:col-span-2"
              />
              {tags.length > 0 && (
                <div className="grid gap-2 sm:col-span-2">
                  <Label>Tags</Label>
                  <div className="flex flex-wrap gap-2">
                    {tags.map((t) => (
                      <label
                        key={t.id}
                        className="flex cursor-pointer items-center gap-1.5 rounded-full border px-3 py-1 text-xs transition-colors hover:bg-muted has-checked:border-primary has-checked:bg-primary/10 has-checked:text-primary"
                      >
                        <input
                          type="checkbox"
                          name="tags"
                          value={t.id}
                          defaultChecked={edit?.tags?.includes(t.id)}
                          className="sr-only"
                        />
                        <span
                          className="size-2 rounded-full"
                          style={{ background: t.color || "var(--border)" }}
                        />
                        {t.name}
                      </label>
                    ))}
                  </div>
                </div>
              )}
              <Field
                label="Duration (minutes)"
                name="minutes"
                type="number"
                value={edit?.minutes || ""}
                className="sm:col-span-2"
              />
              <Field
                name="start"
                label="Start (RFC 3339)"
                placeholder="2026-01-31T09:00:00-03:00"
                value={edit?.start_at || ""}
              />
              <Field
                name="end"
                label="End (RFC 3339)"
                placeholder="2026-01-31T10:30:00-03:00"
                value={edit?.end_at || ""}
              />
              <div className="flex flex-wrap gap-2 border-t pt-4 sm:col-span-2">
                <Button>
                  <Save />
                  Save entry
                </Button>
                {edit ? (
                  <>
                    <Button
                      type="button"
                      variant="ghost"
                      onClick={() => setEdit(null)}
                    >
                      <X />
                      Cancel
                    </Button>
                    <Button
                      variant="destructive"
                      name="action"
                      value="delete"
                      className="ml-auto"
                    >
                      <Trash2 />
                      Delete
                    </Button>
                  </>
                ) : (
                  <Button variant="outline" name="action" value="timer">
                    <Play />
                    Start timer
                  </Button>
                )}
              </div>
            </Form>
          </CardContent>
        </Card>
      </div>
      <Suggestions date={day} zone={zone} onChange={refresh} />
    </>
  );
}

import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter, NavLink, Routes, Route } from "react-router-dom";
import { api, list, Item, words, today } from "./api";
import { Suggestions } from "./suggestions";
import { Reports } from "./reports";
import { Feed } from "./feed";
import "./style.css";
import { Button } from "./button";

export function Form({
  submit,
  children,
}: {
  submit: (d: FormData) => Promise<void>;
  children: React.ReactNode;
}) {
  const [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  return (
    <form
      onSubmit={async (e) => {
        e.preventDefault();
        if (busy) return;
        const form = e.currentTarget;
        const data = new FormData(
          form,
          (e.nativeEvent as SubmitEvent).submitter,
        );
        setBusy(true);
        setError("");
        try {
          await submit(data);
        } catch (e) {
          setError(String(e));
        } finally {
          setBusy(false);
        }
      }}
    >
      <fieldset disabled={busy}>{children}</fieldset>
      {error && <p role="alert">{error}</p>}
    </form>
  );
}
export function Field({
  name,
  label,
  value = "",
  type = "text",
  required = false,
}: {
  name: string;
  label: string;
  value?: string | number;
  type?: string;
  required?: boolean;
}) {
  return (
    <label>
      {label}
      <input name={name} type={type} defaultValue={value} required={required} />
    </label>
  );
}
function Catalog({ kind }: { kind: "projects" | "tags" }) {
  const [items, set] = useState<Item[]>([]),
    [selected, select] = useState(""),
    [error, fail] = useState("");
  const reload = () => list(kind).then(set);
  useEffect(() => {
    select("");
    reload().catch((e) => fail(String(e)));
  }, [kind]);
  const current = items.find((i) => i.id === selected);
  return (
    <>
      <h1>{kind === "projects" ? "Projects" : "Tags"}</h1>
      {error}
      <section>
        <aside>
          <button onClick={() => select("")}>
            New {kind === "tags" ? "tag" : "project"}
          </button>
          {items.map((i) => (
            <button key={i.id} onClick={() => select(i.id)}>
              {i.name}
              {i.archived_at ? " (archived)" : ""}
            </button>
          ))}
        </aside>
        <article key={kind + selected}>
          <Form
            submit={async (d) => {
              const endpoint = kind + (selected ? "/" + selected : "");
              const action = d.get("action");
              if (action === "delete") {
                if (!confirm("Delete this record?")) return;
                await api(endpoint, "DELETE");
              } else if (action === "archive")
                await api(endpoint, "PATCH", {
                  archived_at: current?.archived_at
                    ? null
                    : new Date().toISOString(),
                });
              else {
                const body: Record<string, unknown> = {
                  name: d.get("name"),
                  color: d.get("color"),
                };
                if (kind === "projects")
                  Object.assign(body, {
                    client: d.get("client"),
                    repos: words(d.get("repos")),
                    currency: d.get("currency") || null,
                    hourly_rate_cents: d.get("rate")
                      ? Math.round(Number(d.get("rate")) * 100)
                      : null,
                    estimate_minutes: d.get("estimate")
                      ? Math.round(Number(d.get("estimate")) * 60)
                      : null,
                    billable_default: d.has("billable"),
                  });
                await api(endpoint, selected ? "PATCH" : "POST", body);
              }
              await reload();
              select("");
            }}
          >
            <Field name="name" label="Name" required value={current?.name} />
            <Field
              name="color"
              label="Color"
              type="color"
              value={current?.color || "#487956"}
            />
            {kind === "projects" && (
              <>
                <Field
                  name="client"
                  label="Client"
                  value={current?.client || ""}
                />
                <Field
                  name="repos"
                  label="Repositories (comma-separated)"
                  value={current?.repos.join(", ")}
                />
                <Field
                  name="rate"
                  label="Hourly rate"
                  value={
                    current?.hourly_rate_cents != null
                      ? current.hourly_rate_cents / 100
                      : ""
                  }
                />
                <Field
                  name="currency"
                  label="Currency"
                  value={current?.currency || ""}
                />
                <Field
                  name="estimate"
                  label="Estimate (hours)"
                  value={
                    current?.estimate_minutes != null
                      ? current.estimate_minutes / 60
                      : ""
                  }
                />
                <label>
                  <input
                    type="checkbox"
                    name="billable"
                    defaultChecked={current?.billable_default}
                  />{" "}
                  Billable by default
                </label>
              </>
            )}
            <button>Save</button>
            {selected && (
              <>
                {kind === "projects" && (
                  <button name="action" value="archive">
                    {current?.archived_at ? "Restore" : "Archive"}
                  </button>
                )}
                <button name="action" value="delete">
                  Delete
                </button>
              </>
            )}
          </Form>
        </article>
      </section>
    </>
  );
}
function Day({ zone }: { zone: string }) {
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
  return (
    <>
      <h1>Day</h1>
      <input
        aria-label="Selected day"
        type="date"
        value={day}
        onChange={(e) => setDay(e.target.value)}
      />
      {error}
      <section>
        <article>
          <h2>Time entries</h2>
          {rows.map((r) => (
            <p key={r.id}>
              <button onClick={() => setEdit(r)}>
                {r.description || "Untitled"} | {r.day_minutes ?? r.minutes ?? "Running"}{" "}
                {r.minutes != null ? "min" : ""}
              </button>
            </p>
          ))}
          {!rows.length && <p>No time recorded.</p>}
          {timer && (
            <Form
              submit={async () => {
                await api("timer/stop", "POST");
                await refresh();
              }}
            >
              <button>Stop timer: {timer.description}</button>
            </Form>
          )}
        </article>
        <article key={edit?.id || day}>
          <h2>{edit ? "Edit entry" : "Record time"}</h2>
          <Form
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
                if (action === "timer") await api("timer/start", "POST", body);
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
            />
            <label>
              Project
              <select name="project" defaultValue={edit?.project_id || ""}>
                <option value="">Unassigned</option>
                {projects
                  .filter((p) => !p.archived_at || p.id === edit?.project_id)
                  .map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.name}
                    </option>
                  ))}
              </select>
            </label>
            <Field
              name="tickets"
              label="Tickets (comma-separated)"
              value={edit?.tickets?.join(", ")}
            />
            <label>
              Tags
              <select multiple name="tags" defaultValue={edit?.tags || []}>
                {tags.map((t) => (
                  <option key={t.id} value={t.id}>
                    {t.name}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Billing
              <select
                name="billable"
                defaultValue={edit ? (edit.billable ? "yes" : "no") : "default"}
              >
                <option value="default">Project default</option>
                <option value="yes">Billable</option>
                <option value="no">Non-billable</option>
              </select>
            </label>
            <Field
              label="Duration (minutes)"
              name="minutes"
              type="number"
              value={edit?.minutes || ""}
            />
            {["start", "end"].map((k) => (
              <Field
                key={k}
                name={k}
                label={k + " (RFC 3339, optional)"}
                value={edit?.[k + "_at"] || ""}
              />
            ))}
            <button>Save entry</button>
            {edit ? (
              <>
                <button name="action" value="delete">
                  Delete
                </button>
                <button type="button" onClick={() => setEdit(null)}>
                  Cancel
                </button>
              </>
            ) : (
              <button name="action" value="timer">
                Start timer
              </button>
            )}
          </Form>
        </article>
      </section>
      <Suggestions date={day} zone={zone} onChange={refresh} />
    </>
  );
}
function App() {
  const [zone, set] = useState(""),
    [error, fail] = useState("");
  const session = async () => set((await api("status")).timezone);
  useEffect(() => {
    const out = () => set("");
    window.addEventListener("signed-out", out);
    session().catch((e) => {
      if (!String(e).includes("credentials")) fail(String(e));
    });
    return () => window.removeEventListener("signed-out", out);
  }, []);
  if (!zone)
    return (
      <main>
        <h1>DevLog</h1>
        <Form
          submit={async (d) => {
            await api("session", "POST", undefined, String(d.get("token")));
            await session();
          }}
        >
          <Field label="Access token" name="token" type="password" required />
          <Button>Sign in</Button>
        </Form>
        {error}
      </main>
    );
  return (
    <>
      <header>
        <strong>DevLog</strong>
        <nav>
          {[
            "Day",
            "Projects",
            "Tags",
            "Activity",
            "Devices",
            "Dashboard",
            "Reports",
          ].map((n, i) => (
            <NavLink key={n} to={i ? "/" + n.toLowerCase() : "/"}>
              {n}
            </NavLink>
          ))}
        </nav>
        <Form
          submit={async () => {
            await api("session", "DELETE");
            set("");
          }}
        >
          <button>Sign out</button>
        </Form>
      </header>
      <main>
        <Routes>
          <Route
            path="/dashboard"
            element={<Reports zone={zone} dashboard />}
          />
          <Route
            path="/reports"
            element={<Reports zone={zone} dashboard={false} />}
          />
          <Route path="/activity" element={<Feed />} />
          <Route path="/devices" element={<Feed devices />} />
          <Route path="/" element={<Day zone={zone} />} />
          {(["projects", "tags"] as const).map((k) => (
            <Route
              key={k}
              path={"/" + k}
              element={<Catalog key={k} kind={k} />}
            />
          ))}
        </Routes>
      </main>
    </>
  );
}
createRoot(document.getElementById("root")!).render(
  <BrowserRouter>
    <App />
  </BrowserRouter>,
);

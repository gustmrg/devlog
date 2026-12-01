import { useEffect, useState } from "react";
import { api } from "./api";
export function Feed({ devices = false }: { devices?: boolean }) {
  const [rows, set] = useState<any[]>([]),
    [query, filter] = useState(""),
    [error, fail] = useState("");
  useEffect(() => {
    let active = true;
    api((devices ? "devices" : "activity") + "?" + query)
      .then((v) => {
        if (active) set(v);
      })
      .catch((e) => fail(String(e)));
    return () => {
      active = false;
    };
  }, [query, devices]);
  return (
    <>
      <h1>{devices ? "Devices" : "Activity"}</h1>
      {error}
      {!devices && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            filter(
              new URLSearchParams(
                new FormData(e.currentTarget) as any,
              ).toString(),
            );
          }}
        >
          <fieldset>
            {[
              "from",
              "to",
              "project_id",
              "repo",
              "ticket",
              "source",
              "kind",
            ].map((k) => (
              <label key={k}>
                {k}
                <input
                  name={k}
                  type={["from", "to"].includes(k) ? "date" : "text"}
                />
              </label>
            ))}
            <button>Filter</button>
          </fieldset>
        </form>
      )}
      {rows.map((r) =>
        devices ? (
          <article key={r.device + r.collector}>
            <strong>
              {r.device} | {r.collector}
            </strong>
            <p>
              {r.detail.error ||
                r.detail.skipped ||
                r.detail.entries + " events"}{" "}
              | Last run {r.last_run} | Covered through{" "}
              {r.covered_to || "unknown"}
            </p>
          </article>
        ) : (
          <article key={r.source}>
            <strong>{r.description}</strong>
            <p>
              {r.activity.occurredAt} | {r.activity.kind} | {r.activity.repo} |{" "}
              {r.activity.tickets?.join(", ")}
            </p>
          </article>
        ),
      )}
      {!rows.length && <p>No records.</p>}
    </>
  );
}

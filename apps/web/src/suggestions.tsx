import { useEffect, useState } from "react";
import { api } from "./api";
export function Suggestions({
  date,
  zone,
  onChange,
}: {
  date: string;
  zone: string;
  onChange: () => Promise<void>;
}) {
  const [result, set] = useState<any>(),
    [err, fail] = useState("");
  useEffect(() => {
    set(undefined);
    fail("");
  }, [date]);
  async function load() {
    set(await api("suggestions?date=" + date));
  }
  const time = (v: string) =>
    new Date(v).toLocaleTimeString([], {
      timeZone: zone,
      hour: "2-digit",
      minute: "2-digit",
    });
  return (
    <article>
      <h2>Suggested entries</h2>
      <button onClick={() => load().catch((e) => fail(String(e)))}>
        Review activity for this day
      </button>
      {err && <p role="alert">{err}</p>}
      {result?.suggestions.map((s: any) => (
        <form
          key={s.start_at + s.end_at}
          onSubmit={async (e) => {
            e.preventDefault();
            const d = new FormData(e.currentTarget);
            try {
              await api("time-entries", "POST", {
                ...s,
                description: d.get("description"),
                start_at: d.get("start"),
                end_at: d.get("end"),
              });
              await onChange();
              await load();
            } catch (e) {
              fail(String(e));
            }
          }}
        >
          <label>
            Description
            <input name="description" defaultValue={s.description} />
          </label>
          <label>
            Start
            <input name="start" defaultValue={s.start_at} />
          </label>
          <label>
            End
            <input name="end" defaultValue={s.end_at} />
          </label>
          <button>Accept entry</button>
          <button
            type="button"
            onClick={async (e) => {
              const input = e.currentTarget.form!.elements.namedItem(
                "description",
              ) as HTMLInputElement;
              try {
                const r = await api("suggestions/description", "POST", {
                  description: input.value,
                });
                input.value = r.description;
              } catch (e) {
                fail(String(e));
              }
            }}
          >
            Polish description
          </button>
        </form>
      ))}
      {result && (
        <>
          <h3>Unaccounted intervals</h3>
          {result.gaps.map((g: any) => (
            <p key={g.start}>
              {time(g.start)} | {time(g.end)}
            </p>
          ))}
        </>
      )}
    </article>
  );
}

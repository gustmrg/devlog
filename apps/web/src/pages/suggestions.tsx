import { useEffect, useState } from "react";
import { Check, Clock, Sparkles, WandSparkles } from "lucide-react";
import { api } from "@/lib/api";
import { ErrorAlert } from "@/components/form";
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
    <Card>
      <CardHeader>
        <CardTitle>Suggested entries</CardTitle>
        <CardDescription>
          Turn the day's collected activity into editable time entries.
        </CardDescription>
        <CardAction>
          <Button
            variant="outline"
            onClick={() => load().catch((e) => fail(String(e)))}
          >
            <Sparkles />
            Review activity
          </Button>
        </CardAction>
      </CardHeader>
      {(err || result) && (
        <CardContent className="grid gap-4">
          <ErrorAlert message={err} />
          {result?.suggestions.map((s: any) => (
            <form
              key={s.start_at + s.end_at}
              className="grid gap-3 rounded-lg border p-4 sm:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_minmax(0,1fr)]"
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
              <div className="grid gap-2">
                <Label>Description</Label>
                <Input name="description" defaultValue={s.description} />
              </div>
              <div className="grid gap-2">
                <Label>Start</Label>
                <Input name="start" defaultValue={s.start_at} />
              </div>
              <div className="grid gap-2">
                <Label>End</Label>
                <Input name="end" defaultValue={s.end_at} />
              </div>
              <div className="flex flex-wrap gap-2 sm:col-span-3">
                <Button size="sm">
                  <Check />
                  Accept entry
                </Button>
                <Button
                  size="sm"
                  type="button"
                  variant="outline"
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
                  <WandSparkles />
                  Polish description
                </Button>
              </div>
            </form>
          ))}
          {result && (
            <div className="grid gap-2">
              <h3 className="text-sm font-medium">Unaccounted intervals</h3>
              {result.gaps.length ? (
                <div className="flex flex-wrap gap-2">
                  {result.gaps.map((g: any) => (
                    <Badge key={g.start} variant="outline">
                      <Clock />
                      {time(g.start)} – {time(g.end)}
                    </Badge>
                  ))}
                </div>
              ) : (
                <p className="text-sm text-muted-foreground">None.</p>
              )}
            </div>
          )}
        </CardContent>
      )}
    </Card>
  );
}

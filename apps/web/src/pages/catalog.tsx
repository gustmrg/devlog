import { useEffect, useState } from "react";
import { Archive, ArchiveRestore, Plus, Save, Trash2 } from "lucide-react";
import { cn } from "@/lib/utils";
import { api, list, words, type Item } from "@/lib/api";
import { Empty, ErrorAlert, Field, Form, PageHeader } from "@/components/form";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

export function Catalog({ kind }: { kind: "projects" | "tags" }) {
  const [items, set] = useState<Item[]>([]),
    [selected, select] = useState(""),
    [error, fail] = useState("");
  const reload = () => list(kind).then(set);
  useEffect(() => {
    select("");
    reload().catch((e) => fail(String(e)));
  }, [kind]);
  const current = items.find((i) => i.id === selected);
  const noun = kind === "tags" ? "tag" : "project";
  return (
    <>
      <PageHeader
        title={kind === "projects" ? "Projects" : "Tags"}
        description={
          kind === "projects"
            ? "Clients, repositories, rates, and estimates for billable work."
            : "Labels to categorize time entries."
        }
      >
        <Button onClick={() => select("")}>
          <Plus />
          New {noun}
        </Button>
      </PageHeader>
      <ErrorAlert message={error} />
      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.5fr)]">
        <Card className="gap-0 py-0">
          {items.length ? (
            <ul className="divide-y">
              {items.map((i) => (
                <li key={i.id}>
                  <button
                    onClick={() => select(i.id)}
                    className={cn(
                      "flex w-full items-center gap-3 px-4 py-3 text-left text-sm transition-colors hover:bg-muted",
                      i.id === selected && "bg-muted font-medium",
                    )}
                  >
                    <span
                      className="size-3 shrink-0 rounded-full ring-1 ring-foreground/10"
                      style={{ background: i.color || "var(--muted)" }}
                    />
                    <span className="flex-1 truncate">{i.name}</span>
                    {i.client && (
                      <span className="truncate text-xs text-muted-foreground">
                        {i.client}
                      </span>
                    )}
                    {i.archived_at && <Badge variant="secondary">Archived</Badge>}
                  </button>
                </li>
              ))}
            </ul>
          ) : (
            <Empty>No {kind} yet.</Empty>
          )}
        </Card>
        <Card key={kind + selected}>
          <CardHeader>
            <CardTitle>{current ? current.name : "New " + noun}</CardTitle>
            <CardDescription>
              {current ? "Edit the details below." : "Fill in the details below."}
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Form
              className="sm:grid-cols-2"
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
              <div className="grid gap-2">
                <Label htmlFor="field-color">Color</Label>
                <Input
                  id="field-color"
                  name="color"
                  type="color"
                  defaultValue={current?.color || "#487956"}
                  className="w-16 cursor-pointer p-1"
                />
              </div>
              {kind === "projects" && (
                <>
                  <Field
                    name="client"
                    label="Client"
                    value={current?.client || ""}
                  />
                  <Field
                    name="repos"
                    label="Repositories"
                    placeholder="owner/repo, owner/other"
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
                    placeholder="USD"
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
                  <Label className="self-end pb-2 font-normal">
                    <Checkbox
                      name="billable"
                      defaultChecked={current?.billable_default}
                    />
                    Billable by default
                  </Label>
                </>
              )}
              <div className="flex flex-wrap gap-2 border-t pt-4 sm:col-span-2">
                <Button>
                  <Save />
                  Save
                </Button>
                {selected && (
                  <>
                    {kind === "projects" && (
                      <Button variant="outline" name="action" value="archive">
                        {current?.archived_at ? <ArchiveRestore /> : <Archive />}
                        {current?.archived_at ? "Restore" : "Archive"}
                      </Button>
                    )}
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
                )}
              </div>
            </Form>
          </CardContent>
        </Card>
      </div>
    </>
  );
}

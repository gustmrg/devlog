import { useEffect, useState } from "react";
import { Filter } from "lucide-react";
import { api } from "@/lib/api";
import { Empty, ErrorAlert, PageHeader } from "@/components/form";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

const filters: [string, string][] = [
  ["from", "From"],
  ["to", "To"],
  ["project_id", "Project ID"],
  ["repo", "Repository"],
  ["ticket", "Ticket"],
  ["source", "Source"],
  ["kind", "Kind"],
];

const when = (v: string) => {
  const d = new Date(v);
  return isNaN(d.getTime()) ? v : d.toLocaleString();
};

export function Feed() {
  const [rows, set] = useState<any[]>([]),
    [query, filter] = useState(""),
    [error, fail] = useState("");
  useEffect(() => {
    let active = true;
    api("activity?" + query)
      .then((v) => {
        if (active) set(v);
      })
      .catch((e) => fail(String(e)));
    return () => {
      active = false;
    };
  }, [query]);
  return (
    <>
      <PageHeader
        title="Activity"
        description="Commits, pull requests, and other events collected from your devices."
      />
      <ErrorAlert message={error} />
      <Card>
        <CardContent>
          <form
            className="grid items-end gap-4 sm:grid-cols-2 lg:grid-cols-4"
            onSubmit={(e) => {
              e.preventDefault();
              filter(
                new URLSearchParams(
                  new FormData(e.currentTarget) as any,
                ).toString(),
              );
            }}
          >
            {filters.map(([k, label]) => (
              <div key={k} className="grid gap-2">
                <Label htmlFor={"filter-" + k}>{label}</Label>
                <Input
                  id={"filter-" + k}
                  name={k}
                  type={["from", "to"].includes(k) ? "date" : "text"}
                />
              </div>
            ))}
            <Button>
              <Filter />
              Filter
            </Button>
          </form>
        </CardContent>
      </Card>
      <Card className="py-0">
        {rows.length ? (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="pl-4">When</TableHead>
                <TableHead>Description</TableHead>
                <TableHead>Kind</TableHead>
                <TableHead>Repository</TableHead>
                <TableHead className="pr-4">Tickets</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((r) => (
                <TableRow key={r.source}>
                  <TableCell className="pl-4 text-muted-foreground">
                    {when(r.activity.occurredAt)}
                  </TableCell>
                  <TableCell className="max-w-md truncate font-medium">
                    {r.description}
                  </TableCell>
                  <TableCell>
                    <Badge variant="secondary">{r.activity.kind}</Badge>
                  </TableCell>
                  <TableCell>{r.activity.repo}</TableCell>
                  <TableCell className="pr-4">
                    {r.activity.tickets?.join(", ")}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        ) : (
          <Empty>No records.</Empty>
        )}
      </Card>
    </>
  );
}

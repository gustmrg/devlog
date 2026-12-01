import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import {
  ArrowLeft,
  CircleAlert,
  FolderGit2,
  KeyRound,
  Plus,
  RefreshCw,
  Save,
  Trash2,
} from "lucide-react";
import { api } from "@/lib/api";
import { ErrorAlert, PageHeader } from "@/components/form";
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
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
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
import {
  ago,
  PairingInstructions,
  sourceLabels,
  status,
  type Device,
  type DeviceConfig,
  type Pairing,
} from "@/pages/devices";

// Same grouping the server uses for the default configuration: the folder
// that holds a repository, or the repository itself when it sits directly in
// the home folder.
function folderOf(repo: string) {
  const parent = repo.slice(0, repo.lastIndexOf("/"));
  return parent === "~" || parent === "" ? repo : parent;
}

const intervals = [1, 2, 3, 4, 6, 8, 12, 24];

function toggle(list: string[], value: string, on: boolean) {
  return on ? [...list, value] : list.filter((v) => v !== value);
}

function AddValue({
  placeholder,
  onAdd,
}: {
  placeholder: string;
  onAdd: (value: string) => void;
}) {
  const [value, setValue] = useState("");
  const add = () => {
    if (value.trim()) onAdd(value.trim());
    setValue("");
  };
  return (
    <div className="flex gap-2">
      <Input
        value={value}
        placeholder={placeholder}
        onChange={(e) => setValue(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            add();
          }
        }}
      />
      <Button type="button" variant="outline" onClick={add}>
        <Plus />
        Add
      </Button>
    </div>
  );
}

function CheckRow({
  checked,
  onChange,
  title,
  hint,
}: {
  checked: boolean;
  onChange: (on: boolean) => void;
  title: string;
  hint?: string;
}) {
  return (
    <Label className="flex items-start gap-3 rounded-lg border p-3 font-normal has-data-checked:border-primary/40 has-data-checked:bg-primary/5">
      <Checkbox
        checked={checked}
        onCheckedChange={(v) => onChange(v === true)}
        className="mt-0.5"
      />
      <span className="grid gap-0.5">
        <span className="font-medium">{title}</span>
        {hint && <span className="text-xs text-muted-foreground">{hint}</span>}
      </span>
    </Label>
  );
}

export function DeviceDetail() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [device, setDevice] = useState<Device>(),
    [config, setConfig] = useState<DeviceConfig>(),
    [pairing, setPairing] = useState<Pairing | null>(null),
    [notice, setNotice] = useState(""),
    [error, fail] = useState("");
  const load = async () => {
    const all: Device[] = await api("devices");
    const d = all.find((x) => x.id === id);
    if (!d) throw Error("Device not found");
    setDevice(d);
    setConfig(d.config);
  };
  useEffect(() => {
    load().catch((e) => fail(String(e)));
  }, [id]);
  if (!device || !config)
    return (
      <>
        <ErrorAlert message={error} />
      </>
    );

  const run = async (action: () => Promise<void>) => {
    fail("");
    setNotice("");
    try {
      await action();
    } catch (e) {
      fail(String(e));
    }
  };
  const inv = device.inventory;
  const available = inv.sources || [];
  const folders = new Map<string, string[]>();
  for (const repo of inv.repositories || []) {
    const folder = folderOf(repo);
    folders.set(folder, [...(folders.get(folder) || []), repo.split("/").pop()!]);
  }
  for (const root of config.roots) if (!folders.has(root)) folders.set(root, []);
  const emails = [...new Set([...(inv.emails || []), ...config.author_emails])];
  const s = status(device);

  return (
    <>
      <div className="grid gap-3">
        <Button variant="ghost" size="sm" className="w-fit" asChild>
          <Link to="/devices">
            <ArrowLeft />
            Devices
          </Link>
        </Button>
        <PageHeader
          title={device.name}
          description={
            inv.os
              ? `${inv.os}/${inv.arch} · CLI ${inv.version} · last seen ${ago(device.last_seen)}`
              : "This device has not connected yet."
          }
        >
          <Badge variant={s.variant}>{s.label}</Badge>
        </PageHeader>
      </div>
      <ErrorAlert message={error} />
      {notice && (
        <p className="rounded-lg border bg-muted/50 p-3 text-sm">{notice}</p>
      )}
      {!device.paired && (
        <Card>
          <CardHeader>
            <CardTitle>Connect this device</CardTitle>
            <CardDescription>
              Create a pairing code and run the command on the device.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Button
              onClick={() =>
                run(async () =>
                  setPairing(await api(`devices/${device.id}/pairing`, "POST")),
                )
              }
            >
              <KeyRound />
              Create pairing code
            </Button>
          </CardContent>
        </Card>
      )}
      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1.5fr)_minmax(0,1fr)]">
        <Card>
          <CardHeader>
            <CardTitle>What this device collects</CardTitle>
            <CardDescription>
              {device.inventory_at
                ? `Options come from the last scan of the device, ${ago(device.inventory_at)}.`
                : "Options appear after the device connects and scans its repositories."}
            </CardDescription>
          </CardHeader>
          <CardContent className="grid gap-6">
            <section className="grid gap-2">
              <h3 className="text-sm font-medium">Sources</h3>
              <div className="grid gap-2 sm:grid-cols-2">
                {Object.entries(sourceLabels).map(([key, label]) => (
                  <CheckRow
                    key={key}
                    title={label}
                    hint={
                      key === "github"
                        ? "Needs a GitHub token on the device"
                        : available.includes(key)
                          ? "Found on this device"
                          : "Not found on this device"
                    }
                    checked={config.sources.includes(key)}
                    onChange={(on) =>
                      setConfig({ ...config, sources: toggle(config.sources, key, on) })
                    }
                  />
                ))}
              </div>
            </section>
            <section className="grid gap-2">
              <h3 className="text-sm font-medium">Repository folders</h3>
              <p className="text-xs text-muted-foreground">
                Git and opencode look for repositories inside these folders.
              </p>
              {[...folders].map(([folder, repos]) => (
                <CheckRow
                  key={folder}
                  title={folder}
                  hint={
                    repos.length
                      ? `${repos.length} ${repos.length === 1 ? "repository" : "repositories"}: ${repos.join(", ")}`
                      : "Added by hand"
                  }
                  checked={config.roots.includes(folder)}
                  onChange={(on) =>
                    setConfig({ ...config, roots: toggle(config.roots, folder, on) })
                  }
                />
              ))}
              <AddValue
                placeholder="~/work"
                onAdd={(v) =>
                  config.roots.includes(v) ||
                  setConfig({ ...config, roots: [...config.roots, v] })
                }
              />
            </section>
            <section className="grid gap-2">
              <h3 className="text-sm font-medium">Your commit emails</h3>
              <p className="text-xs text-muted-foreground">
                Only commits by these authors count as yours.
              </p>
              {emails.map((email) => (
                <CheckRow
                  key={email}
                  title={email}
                  checked={config.author_emails.includes(email)}
                  onChange={(on) =>
                    setConfig({
                      ...config,
                      author_emails: toggle(config.author_emails, email, on),
                    })
                  }
                />
              ))}
              <AddValue
                placeholder="you@company.com"
                onAdd={(v) =>
                  config.author_emails.includes(v) ||
                  setConfig({ ...config, author_emails: [...config.author_emails, v] })
                }
              />
            </section>
            <section className="grid gap-2">
              <Label htmlFor="interval">Collect every</Label>
              <NativeSelect
                id="interval"
                value={config.interval_hours}
                onChange={(e) =>
                  setConfig({ ...config, interval_hours: Number(e.target.value) })
                }
              >
                {intervals.map((h) => (
                  <NativeSelectOption key={h} value={h}>
                    {h === 1 ? "hour" : h + " hours"}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </section>
            <div className="border-t pt-4">
              <Button
                onClick={() =>
                  run(async () => {
                    const d: Device = await api(`devices/${device.id}`, "PATCH", { config });
                    setDevice(d);
                    setConfig(d.config);
                    setNotice("Saved. The device uses it on its next collection.");
                  })
                }
              >
                <Save />
                Save
              </Button>
            </div>
          </CardContent>
        </Card>
        <div className="grid gap-6">
          <Card className="pb-0">
            <CardHeader>
              <CardTitle>Collections</CardTitle>
            </CardHeader>
            {device.runs.length ? (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="pl-4">Source</TableHead>
                    <TableHead>Last run</TableHead>
                    <TableHead className="pr-4">Result</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {device.runs.map((r) => (
                    <TableRow key={r.collector}>
                      <TableCell className="pl-4 font-medium">
                        {sourceLabels[r.collector] || r.collector}
                      </TableCell>
                      <TableCell className="text-muted-foreground">
                        {ago(r.last_run)}
                      </TableCell>
                      <TableCell className="pr-4 whitespace-normal">
                        {r.detail.error ? (
                          <span className="flex items-start gap-1 text-destructive">
                            <CircleAlert className="mt-0.5 size-3.5 shrink-0" />
                            {r.detail.error}
                          </span>
                        ) : (
                          r.detail.skipped || `${r.detail.entries ?? 0} events`
                        )}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : (
              <p className="px-4 pb-4 text-sm text-muted-foreground">
                No collections yet.
              </p>
            )}
          </Card>
          <Card>
            <CardHeader>
              <CardTitle>Manage</CardTitle>
            </CardHeader>
            <CardContent className="grid gap-2">
              <Button
                variant="outline"
                className="justify-start"
                disabled={!device.paired}
                onClick={() =>
                  run(async () => {
                    await api(`devices/${device.id}/rescan`, "POST");
                    setNotice("The device looks for repositories again on its next collection.");
                  })
                }
              >
                <RefreshCw />
                Scan for repositories again
              </Button>
              <Button
                variant="outline"
                className="justify-start"
                onClick={() =>
                  run(async () =>
                    setPairing(await api(`devices/${device.id}/pairing`, "POST")),
                  )
                }
              >
                <FolderGit2 />
                Reconnect with a new code
              </Button>
              <Button
                variant="destructive"
                className="justify-start"
                onClick={() =>
                  run(async () => {
                    if (!confirm(`Remove ${device.name}? It stops sending activity; collected activity is kept.`))
                      return;
                    await api(`devices/${device.id}`, "DELETE");
                    navigate("/devices");
                  })
                }
              >
                <Trash2 />
                Remove device
              </Button>
            </CardContent>
          </Card>
        </div>
      </div>
      <Dialog
        open={!!pairing}
        onOpenChange={(open) => {
          if (!open) {
            setPairing(null);
            load().catch((e) => fail(String(e)));
          }
        }}
      >
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>Connect {device.name}</DialogTitle>
            <DialogDescription>
              Run the command on the device. Its current connection keeps working
              until the code is used.
            </DialogDescription>
          </DialogHeader>
          {pairing && <PairingInstructions pairing={pairing} />}
        </DialogContent>
      </Dialog>
    </>
  );
}

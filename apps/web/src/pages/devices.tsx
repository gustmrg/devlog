import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  Apple,
  Check,
  CircleAlert,
  Copy,
  Laptop,
  Loader2,
  Monitor,
  Plus,
  Terminal,
} from "lucide-react";
import { api } from "@/lib/api";
import { Empty, ErrorAlert, Form, Field, PageHeader } from "@/components/form";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

export type DeviceConfig = {
  sources: string[];
  roots: string[];
  author_emails: string[];
  interval_hours: number;
};
export type Device = {
  id: string;
  name: string;
  paired: boolean;
  pairing_expires_at: string;
  config: DeviceConfig;
  inventory: {
    os?: string;
    arch?: string;
    version?: string;
    repositories?: string[];
    emails?: string[];
    sources?: string[];
  };
  inventory_at: string;
  created_at: string;
  last_seen: string;
  runs: {
    collector: string;
    last_run: string;
    covered_to: string;
    detail: { entries?: number; error?: string; skipped?: string };
  }[];
};
export type Pairing = { code: string; code_expires_at: string };

export const sourceLabels: Record<string, string> = {
  git: "Git commits",
  "claude-code": "Claude Code sessions",
  opencode: "opencode sessions",
  github: "GitHub activity",
};

export function ago(value: string) {
  if (!value) return "never";
  const minutes = Math.round((Date.now() - new Date(value).getTime()) / 60000);
  if (minutes < 1) return "just now";
  if (minutes < 60) return minutes + " min ago";
  const hours = Math.round(minutes / 60);
  if (hours < 48) return hours + " h ago";
  return Math.round(hours / 24) + " days ago";
}

// A device that collects every hour should have been seen within a few hours.
export function status(d: Device): {
  label: string;
  variant: "default" | "secondary" | "destructive" | "outline";
} {
  if (!d.paired) return { label: "Waiting for pairing", variant: "outline" };
  if (d.runs.some((r) => r.detail.error))
    return { label: "Collection failing", variant: "destructive" };
  const quiet = Date.now() - new Date(d.last_seen).getTime();
  if (!d.last_seen || quiet > (d.config.interval_hours + 3) * 3600000)
    return { label: "Not seen recently", variant: "secondary" };
  return { label: "Connected", variant: "default" };
}

function CopyLine({ text }: { text: string }) {
  const [copied, setCopied] = useState(false);
  return (
    <div className="flex items-start gap-2 rounded-lg bg-muted p-3">
      <code className="flex-1 font-mono text-xs break-all">{text}</code>
      <Button
        type="button"
        size="icon-sm"
        variant="ghost"
        aria-label="Copy command"
        onClick={async () => {
          await navigator.clipboard.writeText(text);
          setCopied(true);
          setTimeout(() => setCopied(false), 1500);
        }}
      >
        {copied ? <Check /> : <Copy />}
      </Button>
    </div>
  );
}

const installer = "https://raw.githubusercontent.com/gustmrg/devlog/main/scripts/";

export function PairingInstructions({ pairing }: { pairing: Pairing }) {
  const server = window.location.origin;
  const minutes = Math.max(
    0,
    Math.round((new Date(pairing.code_expires_at).getTime() - Date.now()) / 60000),
  );
  return (
    <div className="grid gap-4">
      <div className="grid justify-items-center gap-1 rounded-lg border p-4 text-center">
        <span className="text-xs text-muted-foreground">Pairing code</span>
        <span className="font-mono text-2xl font-semibold tracking-widest">
          {pairing.code}
        </span>
        <span className="text-xs text-muted-foreground">
          Expires in {minutes} min and works once
        </span>
      </div>
      <Tabs defaultValue={/Win/.test(navigator.userAgent) ? "windows" : "unix"}>
        <TabsList className="w-full">
          <TabsTrigger value="unix">
            <Apple />
            macOS / Linux
          </TabsTrigger>
          <TabsTrigger value="windows">
            <Monitor />
            Windows
          </TabsTrigger>
          <TabsTrigger value="cli">
            <Terminal />
            CLI installed
          </TabsTrigger>
        </TabsList>
        <TabsContent value="unix" className="grid gap-2">
          <p className="text-sm text-muted-foreground">
            Run in a terminal on the device:
          </p>
          <CopyLine
            text={`curl -fsSL ${installer}install.sh | DEVLOG_SERVER=${server} DEVLOG_PAIRING_CODE=${pairing.code} sh`}
          />
        </TabsContent>
        <TabsContent value="windows" className="grid gap-2">
          <p className="text-sm text-muted-foreground">Run in PowerShell on the device:</p>
          <CopyLine
            text={`$env:DEVLOG_SERVER='${server}'; $env:DEVLOG_PAIRING_CODE='${pairing.code}'; irm ${installer}install.ps1 | iex`}
          />
        </TabsContent>
        <TabsContent value="cli" className="grid gap-2">
          <p className="text-sm text-muted-foreground">
            If the device already has the DevLog CLI:
          </p>
          <CopyLine text={`devlog connect ${server} ${pairing.code}`} />
        </TabsContent>
      </Tabs>
    </div>
  );
}

function AddDevice({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const navigate = useNavigate();
  const [created, setCreated] = useState<(Device & Pairing) | null>(null),
    [paired, setPaired] = useState(false);
  useEffect(() => {
    if (!open) {
      setCreated(null);
      setPaired(false);
    }
  }, [open]);
  useEffect(() => {
    if (!created || paired) return;
    const poll = setInterval(async () => {
      const devices: Device[] = await api("devices");
      if (devices.find((d) => d.id === created.id)?.paired) setPaired(true);
    }, 3000);
    return () => clearInterval(poll);
  }, [created, paired]);
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Add device</DialogTitle>
          <DialogDescription>
            {created
              ? "Install the DevLog CLI on the device and connect it with this code."
              : "Name the computer that will collect your activity."}
          </DialogDescription>
        </DialogHeader>
        {!created ? (
          <Form
            submit={async (d) => {
              setCreated(await api("devices", "POST", { name: d.get("name") }));
            }}
          >
            <Field name="name" label="Name" placeholder="Work laptop" required />
            <Button>
              <Plus />
              Create pairing code
            </Button>
          </Form>
        ) : (
          <div className="grid gap-4">
            <PairingInstructions pairing={created} />
            {paired ? (
              <div className="flex items-center justify-between gap-3 rounded-lg border border-primary/40 bg-primary/10 p-3 text-sm">
                <span className="flex items-center gap-2 font-medium">
                  <Check className="size-4 text-primary" />
                  {created.name} is connected.
                </span>
                <Button size="sm" onClick={() => navigate("/devices/" + created.id)}>
                  Review what it collects
                </Button>
              </div>
            ) : (
              <p className="flex items-center gap-2 text-sm text-muted-foreground">
                <Loader2 className="size-4 animate-spin" />
                Waiting for the device to connect…
              </p>
            )}
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}

export function Devices() {
  const navigate = useNavigate();
  const [devices, set] = useState<Device[]>([]),
    [adding, setAdding] = useState(false),
    [error, fail] = useState("");
  const reload = () =>
    api("devices")
      .then(set)
      .catch((e) => fail(String(e)));
  useEffect(() => {
    reload();
  }, [adding]);
  return (
    <>
      <PageHeader
        title="Devices"
        description="Computers that collect your commits and coding sessions."
      >
        <Button onClick={() => setAdding(true)}>
          <Plus />
          Add device
        </Button>
      </PageHeader>
      <ErrorAlert message={error} />
      {devices.length ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {devices.map((d) => {
            const s = status(d);
            return (
              <Card
                key={d.id}
                role="link"
                tabIndex={0}
                onClick={() => navigate("/devices/" + d.id)}
                onKeyDown={(e) => e.key === "Enter" && navigate("/devices/" + d.id)}
                className="cursor-pointer transition-colors hover:bg-muted/40"
              >
                <CardHeader>
                  <CardTitle className="flex items-center gap-2">
                    <Laptop className="size-4 text-muted-foreground" />
                    {d.name}
                  </CardTitle>
                  <CardDescription>
                    {d.inventory.os
                      ? `${d.inventory.os}/${d.inventory.arch} · CLI ${d.inventory.version}`
                      : "Not connected yet"}
                  </CardDescription>
                </CardHeader>
                <CardContent className="grid gap-3">
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge variant={s.variant}>
                      {s.variant === "destructive" && <CircleAlert />}
                      {s.label}
                    </Badge>
                    <span className="text-xs text-muted-foreground">
                      Last seen {ago(d.last_seen)}
                    </span>
                  </div>
                  {d.paired && (
                    <p className="text-xs text-muted-foreground">
                      {d.config.sources.length
                        ? d.config.sources.map((x) => sourceLabels[x] || x).join(", ")
                        : "No sources enabled"}{" "}
                      · every {d.config.interval_hours} h
                    </p>
                  )}
                </CardContent>
              </Card>
            );
          })}
        </div>
      ) : (
        <Card>
          <Empty>
            No devices yet. Add the computer you code on to start collecting.
          </Empty>
        </Card>
      )}
      <AddDevice open={adding} onOpenChange={setAdding} />
    </>
  );
}

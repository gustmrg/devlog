import { useState } from "react";
import {
  Activity,
  CalendarClock,
  Eye,
  EyeOff,
  FileText,
  LogIn,
} from "lucide-react";
import { DevLogIcon } from "@/components/devlog-icon";
import { api } from "@/lib/api";
import { cn } from "@/lib/utils";
import { themes, useTheme } from "@/lib/theme";
import { ErrorAlert, Form } from "@/components/form";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

const features = [
  { icon: CalendarClock, text: "Track time with a timer or manual entries" },
  { icon: Activity, text: "Collect commits and pull requests from every device" },
  { icon: FileText, text: "Turn hours into timesheets, receivables, and reports" },
];

function Logo({ className }: { className?: string }) {
  return (
    <div className={cn("flex items-center gap-2.5", className)}>
      <div className="flex size-9 items-center justify-center rounded-lg bg-primary text-primary-foreground ring-1 ring-white/20">
        <DevLogIcon className="size-5" />
      </div>
      <span className="text-lg font-semibold">DevLog</span>
    </div>
  );
}

export function SignIn({
  onSignedIn,
  error,
}: {
  onSignedIn: () => Promise<void>;
  error: string;
}) {
  const [visible, setVisible] = useState(false);
  const [theme, setTheme] = useTheme();
  const current = themes[theme];
  return (
    <main className="grid min-h-svh lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <aside className="relative hidden flex-col justify-between overflow-hidden bg-primary p-10 text-primary-foreground lg:flex dark:bg-primary/10 dark:text-foreground">
        <div
          aria-hidden
          className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_20%_10%,rgb(255_255_255/0.14),transparent_45%),radial-gradient(circle_at_90%_90%,rgb(0_0_0/0.18),transparent_50%)]"
        />
        <Logo className="relative" />
        <div className="relative grid max-w-md gap-8">
          <div className="grid gap-3">
            <h2 className="text-4xl font-semibold tracking-tight">
              Your workday, logged.
            </h2>
            <p className="opacity-80">
              A private time tracker that knows what you worked on, so the
              timesheet writes itself.
            </p>
          </div>
          <ul className="grid gap-4">
            {features.map((f) => (
              <li key={f.text} className="flex items-center gap-3">
                <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-white/10">
                  <f.icon className="size-4" />
                </span>
                <span className="text-sm opacity-90">{f.text}</span>
              </li>
            ))}
          </ul>
        </div>
        <p className="relative text-xs opacity-70">
          Self-hosted · single user · private network
        </p>
      </aside>
      <section className="relative flex items-center justify-center p-6">
        <Button
          variant="ghost"
          size="sm"
          className="absolute top-4 right-4 text-muted-foreground"
          onClick={() => setTheme(current.next)}
        >
          <current.icon />
          {current.label}
        </Button>
        <div className="grid w-full max-w-sm gap-8">
          <Logo className="lg:hidden" />
          <div className="grid gap-1.5">
            <h1 className="text-2xl font-semibold tracking-tight">Sign in</h1>
            <p className="text-sm text-muted-foreground">
              Enter the access token configured on your DevLog server.
            </p>
          </div>
          <div className="grid gap-4">
            <Form
              submit={async (d) => {
                await api("session", "POST", undefined, String(d.get("token")));
                await onSignedIn();
              }}
            >
              <div className="grid gap-2">
                <Label htmlFor="token">Access token</Label>
                <div className="relative">
                  <Input
                    id="token"
                    name="token"
                    type={visible ? "text" : "password"}
                    autoComplete="current-password"
                    autoFocus
                    required
                    className="h-10 pr-10"
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label={visible ? "Hide token" : "Show token"}
                    className="absolute top-1/2 right-1.5 -translate-y-1/2 text-muted-foreground"
                    onClick={() => setVisible(!visible)}
                  >
                    {visible ? <EyeOff /> : <Eye />}
                  </Button>
                </div>
              </div>
              <Button size="lg" className="h-10 w-full">
                <LogIn />
                Sign in
              </Button>
            </Form>
            <ErrorAlert message={error} />
          </div>
        </div>
      </section>
    </main>
  );
}

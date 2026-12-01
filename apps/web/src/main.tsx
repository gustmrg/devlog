import { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter, Routes, Route, useLocation } from "react-router-dom";
import { api } from "@/lib/api";
import { AppSidebar, navigation } from "@/components/app-sidebar";
import { ErrorAlert } from "@/components/form";
import { Separator } from "@/components/ui/separator";
import {
  SidebarInset,
  SidebarProvider,
  SidebarTrigger,
} from "@/components/ui/sidebar";
import { TooltipProvider } from "@/components/ui/tooltip";
import { Day } from "@/pages/day";
import { Catalog } from "@/pages/catalog";
import { Feed } from "@/pages/feed";
import { Devices } from "@/pages/devices";
import { DeviceDetail } from "@/pages/device";
import { Reports } from "@/pages/reports";
import { SignIn } from "@/pages/sign-in";
import "./index.css";

function Breadcrumb() {
  const { pathname } = useLocation();
  const matches = (to: string) =>
    to === "/" ? pathname === "/" : pathname === to || pathname.startsWith(to + "/");
  const group = navigation.find((g) => g.items.some((i) => matches(i.to)));
  const item = group?.items.find((i) => matches(i.to));
  if (!group || !item) return null;
  return (
    <p className="flex items-center gap-1.5 text-sm text-muted-foreground">
      {group.label}
      <span>/</span>
      <span className="font-medium text-foreground">{item.title}</span>
    </p>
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
  if (!zone) return <SignIn onSignedIn={session} error={error} />;
  return (
    <TooltipProvider delayDuration={0}>
      <SidebarProvider>
        <AppSidebar
          zone={zone}
          onSignOut={() =>
            api("session", "DELETE")
              .then(() => set(""))
              .catch((e) => fail(String(e)))
          }
        />
        <SidebarInset>
          <header className="flex h-14 shrink-0 items-center gap-2 border-b px-4">
            <SidebarTrigger className="-ml-1" />
            <Separator
              orientation="vertical"
              className="mr-2 data-vertical:h-4 data-vertical:self-center"
            />
            <Breadcrumb />
          </header>
          <div className="mx-auto grid w-full max-w-6xl gap-6 p-4 md:p-6">
            <ErrorAlert message={error} />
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
              <Route path="/devices" element={<Devices />} />
              <Route path="/devices/:id" element={<DeviceDetail />} />
              <Route path="/" element={<Day zone={zone} />} />
              {(["projects", "tags"] as const).map((k) => (
                <Route
                  key={k}
                  path={"/" + k}
                  element={<Catalog key={k} kind={k} />}
                />
              ))}
            </Routes>
          </div>
        </SidebarInset>
      </SidebarProvider>
    </TooltipProvider>
  );
}

createRoot(document.getElementById("root")!).render(
  <BrowserRouter>
    <App />
  </BrowserRouter>,
);

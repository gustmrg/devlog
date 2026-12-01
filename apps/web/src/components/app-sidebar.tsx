import { NavLink, useLocation } from "react-router-dom";
import {
  Activity,
  CalendarClock,
  FileText,
  FolderKanban,
  Globe,
  LayoutDashboard,
  LogOut,
  MonitorSmartphone,
  Tag,
  type LucideIcon,
} from "lucide-react";
import { DevLogIcon } from "@/components/devlog-icon";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
  useSidebar,
} from "@/components/ui/sidebar";
import { themes, useTheme } from "@/lib/theme";

type NavItem = { title: string; to: string; icon: LucideIcon };

export const navigation: { label: string; items: NavItem[] }[] = [
  {
    label: "Tracking",
    items: [
      { title: "Day", to: "/", icon: CalendarClock },
      { title: "Activity", to: "/activity", icon: Activity },
    ],
  },
  {
    label: "Insights",
    items: [
      { title: "Dashboard", to: "/dashboard", icon: LayoutDashboard },
      { title: "Reports", to: "/reports", icon: FileText },
    ],
  },
  {
    label: "Catalog",
    items: [
      { title: "Projects", to: "/projects", icon: FolderKanban },
      { title: "Tags", to: "/tags", icon: Tag },
      { title: "Devices", to: "/devices", icon: MonitorSmartphone },
    ],
  },
];

export function AppSidebar({
  zone,
  onSignOut,
}: {
  zone: string;
  onSignOut: () => void;
}) {
  const { pathname } = useLocation();
  const { setOpenMobile } = useSidebar();
  const [theme, setTheme] = useTheme();
  const current = themes[theme];
  return (
    <Sidebar collapsible="icon">
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" asChild>
              <NavLink to="/" onClick={() => setOpenMobile(false)}>
                <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
                  <DevLogIcon className="size-4" />
                </div>
                <div className="grid flex-1 text-left leading-tight">
                  <span className="truncate font-semibold">DevLog</span>
                  <span className="truncate text-xs text-muted-foreground">
                    Time tracker
                  </span>
                </div>
              </NavLink>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        {navigation.map((group) => (
          <SidebarGroup key={group.label}>
            <SidebarGroupLabel>{group.label}</SidebarGroupLabel>
            <SidebarGroupContent>
              <SidebarMenu>
                {group.items.map((item) => (
                  <SidebarMenuItem key={item.to}>
                    <SidebarMenuButton
                      asChild
                      isActive={
                        item.to === "/"
                          ? pathname === "/"
                          : pathname.startsWith(item.to)
                      }
                      tooltip={item.title}
                    >
                      <NavLink
                        to={item.to}
                        end={item.to === "/"}
                        onClick={() => setOpenMobile(false)}
                      >
                        <item.icon />
                        <span>{item.title}</span>
                      </NavLink>
                    </SidebarMenuButton>
                  </SidebarMenuItem>
                ))}
              </SidebarMenu>
            </SidebarGroupContent>
          </SidebarGroup>
        ))}
      </SidebarContent>
      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              tooltip={zone}
              className="text-muted-foreground hover:bg-transparent"
              asChild
            >
              <div>
                <Globe />
                <span>{zone}</span>
              </div>
            </SidebarMenuButton>
          </SidebarMenuItem>
          <SidebarMenuItem>
            <SidebarMenuButton
              tooltip={"Theme: " + current.label}
              onClick={() => setTheme(current.next)}
            >
              <current.icon />
              <span>Theme: {current.label}</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
          <SidebarMenuItem>
            <SidebarMenuButton tooltip="Sign out" onClick={onSignOut}>
              <LogOut />
              <span>Sign out</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  );
}

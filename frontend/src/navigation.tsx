import {
  BlocksIcon,
  BookOpenIcon,
  EthernetPortIcon,
  FileCode2Icon,
  HammerIcon,
  HardDriveIcon,
  KanbanSquareIcon,
  MonitorDotIcon,
  PackageIcon,
  RadioTowerIcon,
  RouteIcon,
  GemIcon,
  SwordsIcon,
  UsersIcon,
  TruckIcon,
} from "lucide-react";
import { type Permission, Permissions } from "@/constants/permissions";

export interface NavigationItem {
  title: string;
  url: string;
  permission?: Permission | null;
  icon?: React.ComponentType<{ className?: string }>;
  // When set, render an external <a target="_blank"> instead of a SPA <Link>.
  // The `url` field is ignored for routing-active-state matching in this case.
  externalUrl?: string;
  // An operation's entry that also shows with no operation scoped, after
  // the global ones: its page then lists every operation the user is in.
  unscoped?: boolean;
}

// Operation-scoped entries rendered ABOVE the global block: the operation's
// live minion sessions come first. Hidden until an operation is picked.
export const navigationOperationTopItems: NavigationItem[] = [
  {
    title: "Sessions",
    url: "/sessions",
    permission: null,
    icon: MonitorDotIcon,
  },
]

// Navigation entries that work even when no operation is scoped. Findings
// has a "global / cross-operation" mode for cross-op credential search; Wiki
// falls back to the synthetic Public operation tree when no scope is set.
export const navigationGlobalItems: NavigationItem[] = [
  {
    title: "Wiki",
    url: "/wiki",
    permission: null,
    icon: BookOpenIcon,
  },
  {
    title: "Findings",
    url: "/findings",
    permission: null,
    icon: GemIcon,
  },
];

// Operation-scoped entries rendered BELOW the global block. Hidden until
// the user picks an operation via the switcher, but those marked unscoped
// (Ports: every operation's, as Findings).
export const navigationOperationItems: NavigationItem[] = [
  {
    title: "Tasks",
    url: "/tasks",
    permission: null,
    icon: KanbanSquareIcon,
  },
  {
    title: "Timeline",
    url: "/timeline",
    permission: null,
    icon: RouteIcon,
  },
  {
    title: "Endpoints",
    url: "/endpoints",
    permission: null,
    icon: RadioTowerIcon,
  },
  {
    title: "Builds",
    url: "/builds",
    permission: null,
    icon: HammerIcon,
  },
  // The files operators keep in the operation, and how they hand them out.
  {
    title: "Distributions",
    url: "/distributions",
    permission: null,
    icon: TruckIcon,
  },
  {
    title: "Ports",
    url: "/ports",
    permission: null,
    icon: EthernetPortIcon,
    unscoped: true,
  },
];

export const navigationAdminItems: NavigationItem[] = [
  {
    title: "Operations",
    url: "/operations",
    permission: Permissions.OPERATION_READ,
    icon: SwordsIcon,
  },
  {
    title: "Users",
    url: "/users",
    permission: Permissions.USER_READ,
    icon: UsersIcon,
  },
  {
    title: "Modules",
    url: "/modules",
    permission: Permissions.MODULE_READ,
    icon: BlocksIcon,
  },
  // The object store core keeps its files in: the sidebar marks it with its
  // warnings (app-sidebar.tsx).
  {
    title: "Storage",
    url: "/storage",
    permission: Permissions.STORAGE_READ,
    icon: HardDriveIcon,
  },
  // Not an admin entry despite the group it sits in: publishing and
  // downloading a skill is open to anyone who can sign in. It lives down here
  // because it is a settings-shaped page an operator visits occasionally, not
  // somewhere they work.
  {
    title: "Skills",
    url: "/skills",
    permission: null,
    icon: PackageIcon,
  },
  {
    title: "API Docs",
    url: "/swagger/index.html",
    externalUrl: "/swagger/index.html",
    permission: Permissions.USER_READ,
    icon: FileCode2Icon,
  },
];

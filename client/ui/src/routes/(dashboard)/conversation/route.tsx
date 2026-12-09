import { createFileRoute, Outlet } from "@tanstack/react-router";

import { SidebarTrigger } from "@/components/ui/sidebar";

export const Route = createFileRoute("/(dashboard)/conversation")({
  component: Layout,
});

function Layout() {
  return (
    <>
      <header className="flex h-14 shrink-0 items-center gap-2 px-3">
        <SidebarTrigger />
        <span className="text-sm font-medium">Conversation</span>
      </header>
      <div className="flex min-h-0 min-w-0 flex-1 flex-col">
        <Outlet />
      </div>
    </>
  );
}

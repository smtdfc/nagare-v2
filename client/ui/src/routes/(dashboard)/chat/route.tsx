import { createFileRoute, Outlet } from "@tanstack/react-router";

import { SidebarTrigger } from "@/components/ui/sidebar";

export const Route = createFileRoute("/(dashboard)/chat")({
  component: Layout,
});

function Layout() {
  return (
    <>
      <header className="flex h-14 shrink-0 items-center gap-2 px-3">
        <SidebarTrigger />
        <span className="text-sm font-medium">Chat</span>
      </header>
      <Outlet />
    </>
  );
}

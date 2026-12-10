import { createFileRoute, Outlet, useMatch, useNavigate } from "@tanstack/react-router";
import { useEffect, useRef, useState } from "react";
import {
  Loader2Icon,
  MoreVerticalIcon,
  PencilIcon,
  ShrinkIcon,
  Trash2Icon,
} from "lucide-react";
import type { Session } from "@nagare-app/dtos";

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import { queryClient } from "@/lib/query-client";
import { sessionQuery, sessionsQuery, useSession } from "@/queries/session";
import { SessionService } from "@/services/session";

export const Route = createFileRoute("/(dashboard)/conversation")({
  component: Layout,
});

function Layout() {
  const match = useMatch({
    from: "/(dashboard)/conversation/$id",
    shouldThrow: false,
  });
  const id = match?.params.id ?? "";
  const { data: session } = useSession(id);
  const navigate = useNavigate();

  const [isEditingTitle, setIsEditingTitle] = useState(false);
  const [draftTitle, setDraftTitle] = useState("");
  const [isRenaming, setIsRenaming] = useState(false);
  const editingTitleRef = useRef(false);

  const [deleteOpen, setDeleteOpen] = useState(false);
  const [isDeleting, setIsDeleting] = useState(false);

  useEffect(() => {
    editingTitleRef.current = false;
    setIsEditingTitle(false);
    setDeleteOpen(false);
  }, [id]);

  const startRename = () => {
    if (!session) return;
    setDraftTitle(session.title);
    editingTitleRef.current = true;
    setIsEditingTitle(true);
  };

  const cancelRename = () => {
    editingTitleRef.current = false;
    setIsEditingTitle(false);
  };

  const commitRename = async () => {
    if (!editingTitleRef.current) return;
    editingTitleRef.current = false;
    setIsEditingTitle(false);

    const title = draftTitle.trim();
    if (!session || !title || title === session.title) return;

    setIsRenaming(true);
    try {
      const updated = await SessionService.renameSession(session.id, title);
      queryClient.setQueryData(sessionQuery(updated.id).queryKey, updated);
      queryClient.setQueryData<Session[]>(
        sessionsQuery.queryKey,
        (current = []) =>
          current.map((item) => (item.id === updated.id ? updated : item)),
      );
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    } finally {
      setIsRenaming(false);
    }
  };

  const handleDelete = async () => {
    if (!session || isDeleting) return;

    setIsDeleting(true);
    try {
      await SessionService.deleteSession(session.id);
      queryClient.setQueryData<Session[]>(
        sessionsQuery.queryKey,
        (current = []) => current.filter((item) => item.id !== session.id),
      );
      queryClient.removeQueries({ queryKey: sessionQuery(session.id).queryKey });
      void queryClient.invalidateQueries({ queryKey: sessionsQuery.queryKey });
      setDeleteOpen(false);
      await navigate({ to: "/" });
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    } finally {
      setIsDeleting(false);
    }
  };

  const handleCompact = () => {
    window.dispatchEvent(new CustomEvent("nagare:compact-conversation"));
  };

  return (
    <>
      <header className="flex h-14 shrink-0 items-center gap-2 px-3">
        <SidebarTrigger />
        {isEditingTitle ? (
          <div className="w-56 max-w-[50vw]">
            <Input
              value={draftTitle}
              disabled={isRenaming}
              autoFocus
              onFocus={(event) => event.currentTarget.select()}
              onChange={(event) => setDraftTitle(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === "Enter") {
                  void commitRename();
                } else if (event.key === "Escape") {
                  cancelRename();
                }
              }}
              onBlur={() => void commitRename()}
              aria-label="Conversation title"
            />
          </div>
        ) : (
          <span className="min-w-0 flex-1 truncate text-sm font-medium">
            {session?.title || "Conversation"}
          </span>
        )}

        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                size="icon-sm"
                variant="ghost"
                aria-label="Conversation actions"
                disabled={!session}
              >
                <MoreVerticalIcon />
              </Button>
            }
          />
          <DropdownMenuContent align="end" className="w-48">
            <DropdownMenuItem
              disabled={!session || isRenaming}
              onClick={startRename}
            >
              <PencilIcon />
              <span>Rename</span>
            </DropdownMenuItem>
            <DropdownMenuItem disabled={!id} onClick={handleCompact}>
              <ShrinkIcon />
              <span>Compact</span>
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              variant="destructive"
              disabled={!session || isDeleting}
              onClick={() => setDeleteOpen(true)}
            >
              <Trash2Icon />
              <span>Delete</span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </header>
      <div className="flex min-h-0 min-w-0 flex-1 flex-col">
        <Outlet />
      </div>

      <AlertDialog
        open={deleteOpen}
        onOpenChange={(open) => {
          if (!open && !isDeleting) setDeleteOpen(false);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete this conversation?</AlertDialogTitle>
            <AlertDialogDescription>
              {session
                ? `"${session.title}" and its history will be permanently deleted. This cannot be undone.`
                : "This conversation and its history will be permanently deleted. This cannot be undone."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={isDeleting}>Cancel</AlertDialogCancel>
            <Button
              variant="destructive"
              disabled={isDeleting}
              onClick={() => void handleDelete()}
            >
              {isDeleting ? (
                <Loader2Icon className="animate-spin" />
              ) : (
                "Delete"
              )}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}

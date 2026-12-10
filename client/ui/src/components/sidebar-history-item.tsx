import { Session } from "@nagare-app/dtos";
import { useState } from "react";
import {
  SidebarMenuAction,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from "./ui/sidebar";
import { Link, useMatch, useNavigate } from "@tanstack/react-router";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "./ui/dropdown-menu";
import { MoreHorizontalIcon, PencilIcon, Trash2Icon } from "lucide-react";
import { DeleteSessionDialog } from "./delete-session-dialog";
import { RenameTitleInput } from "./rename-title-input";
import { toast } from "./ui/toast";
import { getErrorMessage } from "@/lib/error";
import { queryClient } from "@/lib/query-client";
import { sessionQuery, sessionsQuery } from "@/queries/session";
import { SessionService } from "@/services/session";

type SidebarHistoryItemProps = {
  session: Session;
};

export function SidebarHistoryItem({ session }: SidebarHistoryItemProps) {
  const { isMobile } = useSidebar();
  const navigate = useNavigate();
  const activeChatMatch = useMatch({
    from: "/(dashboard)/conversation/$id",
    shouldThrow: false,
  });
  const [isDeleting, setIsDeleting] = useState(false);
  const [confirmDeleteOpen, setConfirmDeleteOpen] = useState(false);
  const [isEditing, setIsEditing] = useState(false);
  const [isRenaming, setIsRenaming] = useState(false);

  const startRename = () => {
    setIsEditing(true);
  };

  const commitRename = async (title: string) => {
    setIsEditing(false);

    if (!title || title === session.title) return;

    setIsRenaming(true);
    try {
      const updated = await SessionService.renameSession(session.id, title);
      queryClient.setQueryData<Session[]>(
        sessionsQuery.queryKey,
        (current = []) =>
          current.map((item) => (item.id === updated.id ? updated : item)),
      );
      queryClient.setQueryData(sessionQuery(updated.id).queryKey, updated);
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
    if (isDeleting) return;
    setIsDeleting(true);
    try {
      await SessionService.deleteSession(session.id);
      queryClient.setQueryData<Session[]>(
        sessionsQuery.queryKey,
        (current = []) => current.filter((item) => item.id !== session.id),
      );
      queryClient.removeQueries({
        queryKey: sessionQuery(session.id).queryKey,
      });
      queryClient.removeQueries({ queryKey: ["chat", session.id] });
      void queryClient.invalidateQueries({ queryKey: sessionsQuery.queryKey });
      setConfirmDeleteOpen(false);

      if (activeChatMatch?.params.id === session.id) {
        await navigate({ to: "/" });
      }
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

  if (isEditing) {
    return (
      <SidebarMenuItem>
        <RenameTitleInput
          initialTitle={session.title}
          disabled={isRenaming}
          ariaLabel="Session title"
          onCommit={(title) => void commitRename(title)}
          onCancel={() => setIsEditing(false)}
        />
      </SidebarMenuItem>
    );
  }

  return (
    <SidebarMenuItem>
      <SidebarMenuButton
        tooltip={session.title}
        isActive={activeChatMatch?.params.id === session.id}
        render={<Link to="/conversation/$id" params={{ id: session.id }} />}
      >
        <span>{session.title}</span>
      </SidebarMenuButton>
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <SidebarMenuAction showOnHover className="aria-expanded:bg-muted" />
          }
        >
          <MoreHorizontalIcon />
          <span className="sr-only">More</span>
        </DropdownMenuTrigger>
        <DropdownMenuContent
          className="w-44 rounded-lg"
          side={isMobile ? "bottom" : "right"}
          align={isMobile ? "end" : "start"}
        >
          <DropdownMenuGroup>
            <DropdownMenuItem disabled={isDeleting} onClick={startRename}>
              <PencilIcon className="text-muted-foreground" />
              <span>Rename</span>
            </DropdownMenuItem>
          </DropdownMenuGroup>
          <DropdownMenuSeparator />
          <DropdownMenuItem
            variant="destructive"
            disabled={isDeleting}
            onClick={() => setConfirmDeleteOpen(true)}
          >
            <Trash2Icon />
            <span>Delete</span>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <DeleteSessionDialog
        open={confirmDeleteOpen}
        sessionTitle={session.title}
        isDeleting={isDeleting}
        onOpenChange={setConfirmDeleteOpen}
        onConfirm={() => void handleDelete()}
      />
    </SidebarMenuItem>
  );
}

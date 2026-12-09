import { useEffect, useRef, useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  FolderOpenIcon,
  Loader2Icon,
  MoreHorizontalIcon,
  OctagonXIcon,
  PlusIcon,
  PowerIcon,
  PuzzleIcon,
  RefreshCwIcon,
  RotateCwIcon,
  Trash2Icon,
  UploadIcon,
} from "lucide-react";
import type { Plugin } from "@nagare-app/dtos";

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
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { Skeleton } from "@/components/ui/skeleton";
import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import {
  canPickFile,
  isDesktopEnvironment,
  pickFilePath,
} from "@/lib/environment";
import { cn } from "@/lib/utils";
import { pluginsQuery, usePluginStatus, usePlugins } from "@/queries/plugin";
import { PluginService, type PluginUploadResponse } from "@/services/plugin";

export const Route = createFileRoute("/(dashboard)/plugins")({
  component: RouteComponent,
});

const featureLabels: Record<string, string> = {
  chat: "Chat",
  model_provider: "Model provider",
  system_prompt: "System prompt",
  plugin_tool: "Tools",
};

function featureLabel(feature: string) {
  return featureLabels[feature] ?? feature;
}

function SignatureBadge({ status }: { status: string }) {
  const verified = status === "verified";
  const unverified = status === "unverified";

  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[11px] font-medium",
        verified
          ? "bg-emerald-500/10 text-emerald-600 dark:text-emerald-400"
          : unverified
            ? "bg-amber-500/10 text-amber-600 dark:text-amber-400"
            : "bg-muted text-muted-foreground",
      )}
    >
      {verified ? "Verified" : unverified ? "Unverified" : "Unsigned"}
    </span>
  );
}

function pluginStatus(plugin: Plugin) {
  if (!plugin.isActive) return { label: "Inactive", tone: "muted" as const };
  switch (plugin.lastStatus) {
    case "running":
      return { label: "Running", tone: "running" as const };
    case "failed":
      return { label: "Failed", tone: "failed" as const };
    case "stopped":
      return { label: "Stopped", tone: "muted" as const };
    default:
      return { label: "Unknown", tone: "muted" as const };
  }
}

function PluginCard({
  plugin,
  isToggling,
  onToggle,
  onUpdate,
  onUninstall,
}: {
  plugin: Plugin;
  isToggling: boolean;
  onToggle: () => void;
  onUpdate: () => void;
  onUninstall: () => void;
}) {
  const { data: runtime } = usePluginStatus(plugin.id, plugin.isActive);
  const status = pluginStatus(plugin);
  const title = plugin.name || plugin.packageName;

  return (
    <div className="rounded-xl border bg-card p-4 shadow-sm">
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-1">
          <div className="flex flex-wrap items-center gap-2">
            <h5 className="truncate text-sm font-medium text-card-foreground">
              {title}
            </h5>
            <span
              className={cn(
                "inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[11px] font-medium",
                status.tone === "running"
                  ? "bg-emerald-500/10 text-emerald-600 dark:text-emerald-400"
                  : status.tone === "failed"
                    ? "bg-destructive/10 text-destructive"
                    : "bg-muted text-muted-foreground",
              )}
            >
              {status.label}
            </span>
            <SignatureBadge status={plugin.signatureStatus} />
          </div>
          <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
            <span>v{plugin.version || "—"}</span>
            {plugin.author ? <span>by {plugin.author}</span> : null}
            <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[11px] text-foreground">
              {plugin.packageName}
            </code>
          </div>
        </div>

        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                size="icon-sm"
                variant="ghost"
                aria-label="Plugin actions"
                disabled={isToggling}
              >
                {isToggling ? (
                  <Loader2Icon className="animate-spin" />
                ) : (
                  <MoreHorizontalIcon />
                )}
              </Button>
            }
          />
          <DropdownMenuContent align="end" className="w-44">
            <DropdownMenuGroup>
              <DropdownMenuItem onClick={onToggle}>
                <PowerIcon />
                <span>{plugin.isActive ? "Deactivate" : "Activate"}</span>
              </DropdownMenuItem>
              <DropdownMenuItem onClick={onUpdate}>
                <UploadIcon />
                <span>Update…</span>
              </DropdownMenuItem>
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuItem variant="destructive" onClick={onUninstall}>
              <Trash2Icon />
              <span>Uninstall</span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      {plugin.features.length > 0 ? (
        <div className="mt-3 flex flex-wrap gap-1.5">
          {plugin.features.map((feature) => (
            <span
              key={feature}
              className="rounded-full bg-muted px-2 py-0.5 text-[11px] text-muted-foreground"
            >
              {featureLabel(feature)}
            </span>
          ))}
        </div>
      ) : null}

      <div className="mt-3 border-t pt-3 text-xs text-muted-foreground">
        {plugin.isActive && runtime?.pid ? (
          <span>
            PID <span className="text-foreground">{runtime.pid}</span> · CPU{" "}
            <span className="text-foreground">
              {runtime.cpuPercent.toFixed(1)}%
            </span>{" "}
            · Memory{" "}
            <span className="text-foreground">
              {runtime.memoryUsage.toFixed(1)} MB
            </span>
          </span>
        ) : (
          <span>
            Last status{" "}
            <span className="text-foreground">{plugin.lastStatus || "—"}</span>
          </span>
        )}
      </div>
    </div>
  );
}

function PluginFileField({
  label,
  accept,
  file,
  onChange,
}: {
  label: string;
  accept: string;
  file: File | null;
  onChange: (file: File | null) => void;
}) {
  const inputRef = useRef<HTMLInputElement>(null);

  return (
    <div className="flex flex-col gap-1.5">
      <Label>{label}</Label>
      <div className="flex items-center gap-2">
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => inputRef.current?.click()}
        >
          <UploadIcon />
          Choose file
        </Button>
        <span className="min-w-0 flex-1 truncate text-xs text-muted-foreground">
          {file ? file.name : "No file selected"}
        </span>
        <input
          ref={inputRef}
          type="file"
          accept={accept}
          className="hidden"
          onChange={(event) => onChange(event.target.files?.[0] ?? null)}
        />
      </div>
    </div>
  );
}

function InstallPluginDialog({
  open,
  target,
  onOpenChange,
}: {
  open: boolean;
  target: Plugin | null;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const [file, setFile] = useState<File | null>(null);
  const [signature, setSignature] = useState<File | null>(null);
  const [localPath, setLocalPath] = useState("");

  useEffect(() => {
    if (open) {
      setFile(null);
      setSignature(null);
      setLocalPath("");
    }
  }, [open]);

  const handleSaved = (data: PluginUploadResponse) => {
    void queryClient.invalidateQueries({ queryKey: pluginsQuery.queryKey });
    onOpenChange(false);
    if (data.warning) {
      toast.add({
        type: "warning",
        description: data.warning,
        priority: "high",
      });
    } else {
      toast.add({
        type: "success",
        description: target ? "Plugin updated." : "Plugin installed.",
        priority: "high",
      });
    }
  };

  const handleError = (error: unknown) => {
    toast.add({
      type: "error",
      description: getErrorMessage(error),
      priority: "high",
    });
  };

  const saveMutation = useMutation({
    mutationFn: async () => {
      if (!file) throw new Error("Choose a plugin package file first.");
      if (!/\.nagare_plugin$/i.test(file.name)) {
        throw new Error("Plugin package must end with .nagare_plugin.");
      }
      if (signature && !/\.sig$/i.test(signature.name)) {
        throw new Error("Signature file must end with .sig.");
      }
      return target
        ? PluginService.update(file, signature ?? undefined)
        : PluginService.install(file, signature ?? undefined);
    },
    onSuccess: handleSaved,
    onError: handleError,
  });

  const localMutation = useMutation({
    mutationFn: () => {
      const path = localPath.trim();
      return target
        ? PluginService.updateLocal(path)
        : PluginService.installLocal(path);
    },
    onSuccess: handleSaved,
    onError: handleError,
  });

  const isPending = saveMutation.isPending || localMutation.isPending;
  const isDesktop = isDesktopEnvironment();
  const pluginName = target?.name || target?.packageName || "this plugin";

  const handleBrowse = async () => {
    const picked = await pickFilePath({
      title: "Select plugin package",
      filters: [{ name: "Nagare plugin", extensions: ["nagare_plugin"] }],
    });
    if (picked) setLocalPath(picked);
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!isPending) onOpenChange(next);
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>
            {target ? "Update plugin" : "Install plugin"}
          </DialogTitle>
          <DialogDescription>
            {target
              ? isDesktop
                ? `Enter the path to the new package file for ${pluginName}.`
                : `Replace ${pluginName} with a new package file.`
              : isDesktop
                ? "Enter the path to a .nagare_plugin package on this machine."
                : "Upload a .nagare_plugin package. An optional detached signature (.sig) can be provided."}
          </DialogDescription>
        </DialogHeader>

        <div className="flex flex-col gap-4">
          {isDesktop ? (
            <div className="flex flex-col gap-1.5">
              <Label>Package path</Label>
              <div className="flex items-center gap-2">
                <Input
                  value={localPath}
                  onChange={(event) => setLocalPath(event.target.value)}
                  placeholder="/path/to/plugin.nagare_plugin"
                  className="font-mono text-xs"
                  disabled={isPending}
                />
                {canPickFile() ? (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={isPending}
                    onClick={() => void handleBrowse()}
                  >
                    <FolderOpenIcon />
                    Browse
                  </Button>
                ) : null}
              </div>
            </div>
          ) : (
            <>
              <PluginFileField
                key={`package-${open}`}
                label="Plugin package"
                accept=".nagare_plugin"
                file={file}
                onChange={setFile}
              />
              <PluginFileField
                key={`signature-${open}`}
                label="Signature (optional)"
                accept=".sig"
                file={signature}
                onChange={setSignature}
              />
            </>
          )}
        </div>

        <DialogFooter>
          <DialogClose
            render={<Button variant="outline" disabled={isPending} />}
          >
            Cancel
          </DialogClose>
          <Button
            disabled={
              (isDesktop ? !localPath.trim() : !file) || isPending
            }
            onClick={() =>
              isDesktop ? localMutation.mutate() : saveMutation.mutate()
            }
          >
            {isPending ? <Loader2Icon className="animate-spin" /> : null}
            {target ? "Update" : "Install"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function RouteComponent() {
  const queryClient = useQueryClient();
  const { data: plugins = [], isLoading, isFetching, error, refetch } = usePlugins();
  const [installOpen, setInstallOpen] = useState(false);
  const [updateTarget, setUpdateTarget] = useState<Plugin | null>(null);
  const [uninstallTarget, setUninstallTarget] = useState<Plugin | null>(null);

  const invalidatePlugins = () =>
    queryClient.invalidateQueries({ queryKey: pluginsQuery.queryKey });

  const toggleMutation = useMutation({
    mutationFn: (plugin: Plugin) =>
      plugin.isActive
        ? PluginService.deactivate(plugin.id)
        : PluginService.activate(plugin.id),
    onSuccess: (_data, plugin) => {
      void invalidatePlugins();
      toast.add({
        type: "success",
        description: plugin.isActive
          ? "Plugin deactivated."
          : "Plugin activated.",
        priority: "high",
      });
    },
    onError: (error) => {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    },
  });

  const uninstallMutation = useMutation({
    mutationFn: (id: string) => PluginService.uninstall(id),
    onSuccess: () => {
      void invalidatePlugins();
      setUninstallTarget(null);
      toast.add({
        type: "success",
        description: "Plugin uninstalled.",
        priority: "high",
      });
    },
    onError: (error) => {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    },
  });

  const togglingID = toggleMutation.isPending
    ? toggleMutation.variables?.id
    : undefined;

  const openInstall = () => {
    setUpdateTarget(null);
    setInstallOpen(true);
  };

  const openUpdate = (plugin: Plugin) => {
    setUpdateTarget(plugin);
    setInstallOpen(true);
  };

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <header className="flex h-14 shrink-0 items-center gap-2 px-3">
        <SidebarTrigger />
        <span className="text-sm font-medium">Plugins</span>
      </header>

      <div className="min-h-0 flex-1 overflow-y-auto">
        <div className="mx-auto flex w-full max-w-4xl flex-col gap-4 p-6">
          <div className="flex items-start justify-between gap-4">
            <div className="flex flex-col gap-1">
              <h3 className="text-lg font-semibold tracking-tight">Plugins</h3>
              <p className="text-xs text-muted-foreground">
                Extend Nagare with tools, model providers and chat features.
              </p>
            </div>
            <div className="flex shrink-0 gap-2">
              <Button
                size="sm"
                variant="outline"
                disabled={isFetching}
                onClick={() => void refetch()}
              >
                <RefreshCwIcon className={cn(isFetching && "animate-spin")} />
                Refresh
              </Button>
              <Button size="sm" onClick={openInstall}>
                <PlusIcon />
                Install plugin
              </Button>
            </div>
          </div>

          {error ? (
            <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-16 text-center">
              <OctagonXIcon className="size-6 text-destructive" />
              <p className="text-sm font-medium">Failed to load plugins</p>
              <p className="max-w-md text-xs text-muted-foreground">
                {getErrorMessage(error)}
              </p>
              <Button
                size="sm"
                variant="outline"
                disabled={isFetching}
                onClick={() => void refetch()}
              >
                <RotateCwIcon className={cn(isFetching && "animate-spin")} />
                Retry
              </Button>
            </div>
          ) : isLoading ? (
            <div className="flex flex-col gap-3">
              <Skeleton className="h-32 rounded-xl" />
              <Skeleton className="h-32 rounded-xl" />
              <Skeleton className="h-32 rounded-xl" />
            </div>
          ) : plugins.length === 0 ? (
            <Empty className="rounded-xl border border-dashed py-16">
              <EmptyHeader>
                <EmptyMedia
                  variant="icon"
                  className="rounded-full bg-muted text-muted-foreground"
                >
                  <PuzzleIcon className="size-5" />
                </EmptyMedia>
                <EmptyTitle>No plugins installed</EmptyTitle>
                <EmptyDescription>
                  Install a plugin package to add tools, model providers or
                  chat features to Nagare.
                </EmptyDescription>
              </EmptyHeader>
            </Empty>
          ) : (
            <div className="flex flex-col gap-3">
              {plugins.map((plugin) => (
                <PluginCard
                  key={plugin.id}
                  plugin={plugin}
                  isToggling={togglingID === plugin.id}
                  onToggle={() => toggleMutation.mutate(plugin)}
                  onUpdate={() => openUpdate(plugin)}
                  onUninstall={() => setUninstallTarget(plugin)}
                />
              ))}
            </div>
          )}
        </div>
      </div>

      <InstallPluginDialog
        open={installOpen}
        target={updateTarget}
        onOpenChange={setInstallOpen}
      />

      <AlertDialog
        open={uninstallTarget !== null}
        onOpenChange={(open) => {
          if (!open) setUninstallTarget(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Uninstall this plugin?</AlertDialogTitle>
            <AlertDialogDescription>
              {uninstallTarget
                ? `"${uninstallTarget.name || uninstallTarget.packageName}" will be stopped and removed. This cannot be undone.`
                : "This plugin will be stopped and removed. This cannot be undone."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={uninstallMutation.isPending}>
              Cancel
            </AlertDialogCancel>
            <Button
              variant="destructive"
              disabled={uninstallMutation.isPending}
              onClick={() => {
                if (uninstallTarget) uninstallMutation.mutate(uninstallTarget.id);
              }}
            >
              {uninstallMutation.isPending ? (
                <Loader2Icon className="animate-spin" />
              ) : (
                "Uninstall"
              )}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}

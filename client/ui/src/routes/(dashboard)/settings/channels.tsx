import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  OctagonXIcon,
  RadioIcon,
  RefreshCwIcon,
  RotateCwIcon,
} from "lucide-react";
import type { Channel } from "@nagare-app/dtos";

import { SettingsHeader } from "@/components/settings-header";
import { Button } from "@/components/ui/button";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import { Switch } from "@/components/ui/switch";
import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";
import { channelsQuery, useChannels } from "@/queries/channel";
import { ChannelService, type UpdateChannelSettings } from "@/services/channel";

export const Route = createFileRoute("/(dashboard)/settings/channels")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "Channels",
  },
});

function shortId(id: string) {
  return id.length > 12 ? `${id.slice(0, 8)}…` : id;
}

function ChannelCard({
  channel,
  isUpdating,
  onUpdate,
}: {
  channel: Channel;
  isUpdating: boolean;
  onUpdate: (settings: UpdateChannelSettings) => void;
}) {
  const title = channel.session_title || channel.external_id || "Session";

  return (
    <div className="rounded-xl border bg-card p-4 shadow-sm">
      <div className="flex flex-wrap items-center gap-2">
        <h5 className="truncate text-sm font-medium text-card-foreground">
          {title}
        </h5>
        {channel.external_id ? (
          <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[11px] text-foreground">
            {channel.external_id}
          </code>
        ) : null}
      </div>
      <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
        <span>
          Session{" "}
          <code className="font-mono" title={channel.session_id}>
            {shortId(channel.session_id)}
          </code>
        </span>
        {channel.plugin_id ? (
          <span>
            Plugin{" "}
            <code className="font-mono" title={channel.plugin_id}>
              {shortId(channel.plugin_id)}
            </code>
          </span>
        ) : null}
      </div>

      <div className="mt-3 flex flex-col gap-3 border-t pt-3">
        <div className="flex items-center justify-between gap-4">
          <div>
            <p className="text-sm">Channel enabled</p>
            <p className="text-xs text-muted-foreground">
              Plugins can use this channel.
            </p>
          </div>
          <Switch
            checked={channel.is_active}
            disabled={isUpdating}
            aria-label="Channel enabled"
            onCheckedChange={(checked) => onUpdate({ isActive: checked })}
          />
        </div>
        <div className="flex items-center justify-between gap-4">
          <div>
            <p className="text-sm">Allow plugin messages</p>
            <p className="text-xs text-muted-foreground">
              Plugins may send messages into this session through the channel.
            </p>
          </div>
          <Switch
            checked={channel.allow_messages}
            disabled={isUpdating}
            aria-label="Allow plugin messages"
            onCheckedChange={(checked) =>
              onUpdate({ allowMessages: checked })
            }
          />
        </div>
      </div>
    </div>
  );
}

function RouteComponent() {
  const queryClient = useQueryClient();
  const {
    data: channels = [],
    isLoading,
    isFetching,
    error,
    refetch,
  } = useChannels();

  const updateMutation = useMutation({
    mutationFn: ({
      id,
      settings,
    }: {
      id: string;
      settings: UpdateChannelSettings;
    }) => ChannelService.update(id, settings),
    onSuccess: (updated) => {
      queryClient.setQueryData<Channel[]>(
        channelsQuery.queryKey,
        (current = []) =>
          current.map((channel) =>
            channel.id === updated.id ? updated : channel,
          ),
      );
    },
    onError: (error) => {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
      void queryClient.invalidateQueries({ queryKey: channelsQuery.queryKey });
    },
  });

  const updatingID = updateMutation.isPending
    ? updateMutation.variables?.id
    : undefined;

  return (
    <div className="flex w-full flex-col items-center p-6">
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
        <SettingsHeader
          title="Channels"
          description="Messaging channels linked to sessions. Turn a channel off or block plugin messages without deleting the conversation."
          action={
            <Button
              size="sm"
              variant="outline"
              disabled={isFetching}
              onClick={() => void refetch()}
            >
              <RefreshCwIcon className={cn(isFetching && "animate-spin")} />
              Refresh
            </Button>
          }
        />

        {error ? (
          <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-16 text-center">
            <OctagonXIcon className="size-6 text-destructive" />
            <p className="text-sm font-medium">Failed to load channels</p>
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
            <Skeleton className="h-40 rounded-xl" />
            <Skeleton className="h-40 rounded-xl" />
            <Skeleton className="h-40 rounded-xl" />
          </div>
        ) : channels.length === 0 ? (
          <Empty className="rounded-xl border border-dashed py-16">
            <EmptyHeader>
              <EmptyMedia
                variant="icon"
                className="rounded-full bg-muted text-muted-foreground"
              >
                <RadioIcon className="size-5" />
              </EmptyMedia>
              <EmptyTitle>No channels yet</EmptyTitle>
              <EmptyDescription>
                Every conversation gets a channel. Channels appear here as
                soon as a session is created.
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        ) : (
          <div className="flex flex-col gap-3">
            {channels.map((channel) => (
              <ChannelCard
                key={channel.id}
                channel={channel}
                isUpdating={updatingID === channel.id}
                onUpdate={(settings) =>
                  updateMutation.mutate({ id: channel.id, settings })
                }
              />
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

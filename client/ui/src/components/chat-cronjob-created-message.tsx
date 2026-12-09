import { CalendarClock } from "lucide-react";
import { memo } from "react";

type ChatCronJobCreatedMessageProps = {
  name: string;
  cronExpr: string;
  nextRunTime?: string | null;
};

export const ChatCronJobCreatedMessage = memo(function ChatCronJobCreatedMessage({
  name,
  cronExpr,
  nextRunTime,
}: ChatCronJobCreatedMessageProps) {
  return (
    <div className="flex flex-wrap items-center gap-2 rounded-lg border bg-muted/40 px-3 py-2 text-xs text-muted-foreground">
      <CalendarClock className="size-3.5" />
      <span>Scheduled job created</span>
      <span className="font-medium text-foreground">{name}</span>
      <code className="font-mono">{cronExpr}</code>
      {nextRunTime ? (
        <span>next run {new Date(nextRunTime).toLocaleString()}</span>
      ) : null}
    </div>
  );
});

import { memo } from "react";
import { ConversationMessage } from "@/types/conversation-message";
import { ChatCronJobCreatedMessage } from "./chat-cronjob-created-message";
import { ChatHILApprovalMessage } from "./chat-hil-approval-message";
import { ChatReasoningMessage } from "./chat-reasoning-message";
import { ChatToolTraceMessage } from "./chat-tool-trace-message";
import { Markdown } from "./markdown";
import { isTextMessage } from "@/lib/conversation";

export const ChatAgentMessage = memo(function ChatAgentMessage({
  message,
  running = false,
  toolResult,
  sessionID,
}: {
  message: ConversationMessage;
  running?: boolean;
  toolResult?: ConversationMessage;
  sessionID?: string;
}) {
  const fields = message as unknown as Record<string, unknown>;

  if (isTextMessage(message)) {
    return <Markdown>{String(fields.content ?? "")}</Markdown>;
  }

  if (message.type === "CronJobCreated") {
    return (
      <ChatCronJobCreatedMessage
        name={String(fields.name ?? "")}
        cronExpr={String(fields.cron_expr ?? "")}
        nextRunTime={
          typeof fields.next_run_time === "string"
            ? fields.next_run_time
            : undefined
        }
      />
    );
  }

  if (message.type === "HumanApprovalRequest") {
    return (
      <ChatHILApprovalMessage
        sessionID={sessionID ?? ""}
        requestID={String(fields.request_id ?? "")}
        prompt={String(fields.prompt ?? "")}
      />
    );
  }

  if (message.type === "Reasoning" || message.type === "reasoning") {
    return (
      <ChatReasoningMessage
        text={String(fields.content ?? "")}
        running={running}
      />
    );
  }

  if (message.type === "ToolCall") {
    const resultFields = toolResult as unknown as
      | Record<string, unknown>
      | undefined;
    return (
      <ChatToolTraceMessage
        name={String(fields.name ?? "")}
        rawArguments={String(fields.raw_arguments ?? "")}
        result={resultFields ? String(resultFields.result ?? "") : undefined}
        isError={resultFields?.is_error === true}
      />
    );
  }

  if (message.type === "ToolCallResult") {
    return (
      <ChatToolTraceMessage
        name={String(fields.name ?? "")}
        result={String(fields.result ?? "")}
        isError={fields.is_error === true}
      />
    );
  }

  if (
    message.type === "AgentInvocationError" ||
    message.type === "ResponseFailed" ||
    (message.type === "AgentEnded" && fields.is_success === false)
  ) {
    return (
      <p className="text-xs text-destructive">{String(fields.error ?? "")}</p>
    );
  }

  return null;
});

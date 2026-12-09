import { memo } from "react";
import { isTextMessage, isUserTextMessage } from "@/lib/conversation";
import { ConversationMessage } from "@/types/conversation-message";
import { useReducedMotion } from "motion/react";
import { ChatAgentMessage } from "./chat-agent-message";
import { ChatUserTextMessage } from "./chat-user-text-message";
import { Message, MessageContent } from "./ui/message";
import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerViewport,
} from "./ui/message-scroller";

type ChatViewProps = {
  messages: ConversationMessage[];
  sessionID?: string;
};

export const ChatView = memo(function ChatView({
  messages,
  sessionID,
}: ChatViewProps) {
  const shouldReduceMotion = useReducedMotion();
  const toolCalls = new Set<string>();
  const toolResultsByCallId = new Map<string, ConversationMessage>();

  for (const message of messages) {
    const fields = message as unknown as Record<string, unknown>;
    const callId = typeof fields.call_id === "string" ? fields.call_id : "";
    if (!callId) continue;
    if (message.type === "ToolCall") {
      toolCalls.add(callId);
    } else if (message.type === "ToolCallResult") {
      toolResultsByCallId.set(callId, message);
    }
  }

  return (
    <MessageScroller>
      <MessageScrollerViewport>
        <MessageScrollerContent className="gap-3 px-8 pt-0 pb-10">
          {messages.map((message, index) => {
            if (message.type === "ToolPromote") {
              return null;
            }

            if (isTextMessage(message) && isUserTextMessage(message)) {
              return (
                <ChatUserTextMessage
                  key={message.id}
                  message={message}
                  shouldReduceMotion={shouldReduceMotion}
                />
              );
            }

            const fields = message as unknown as Record<string, unknown>;
            const callId =
              typeof fields.call_id === "string" ? fields.call_id : "";
            if (
              message.type === "ToolCallResult" &&
              callId &&
              toolCalls.has(callId)
            ) {
              return null;
            }

            const toolResult =
              message.type === "ToolCall" && callId
                ? toolResultsByCallId.get(callId)
                : undefined;

            return (
              <MessageScrollerItem key={message.id} messageId={message.id}>
                <Message>
                  <MessageContent className="gap-3">
                    <ChatAgentMessage
                      sessionID={sessionID}
                      message={message}
                      running={index === messages.length - 1}
                      toolResult={toolResult}
                    />
                  </MessageContent>
                </Message>
              </MessageScrollerItem>
            );
          })}
        </MessageScrollerContent>
      </MessageScrollerViewport>
      <MessageScrollerButton />
    </MessageScroller>
  );
});

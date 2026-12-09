import { ChatInput, ChatInputSubmission } from "@/components/chat-input";
import { ChatView } from "@/components/chat-view";
import { MessageScrollerProvider } from "@/components/ui/message-scroller";
import { useConversation } from "@/hooks/use-conversation";
import { getErrorMessage } from "@/lib/error";
import { queryClient } from "@/lib/query-client";
import { useSession } from "@/queries/session";
import {
  ConversationStream,
  ConversationSubscription,
} from "@/services/conversation-stream";
import { SessionService } from "@/services/session";
import { ConversationMessage } from "@/types/conversation-message";
import { ModelData } from "@/types/model";
import { createFileRoute } from "@tanstack/react-router";
import { useCallback, useEffect, useRef, useState } from "react";
import { toast } from "@/components/ui/toast";

export const Route = createFileRoute("/(dashboard)/conversation/$id")({
  component: RouteComponent,
});

function ChatComposer({
  disabled,
  modelData,
  onSubmit,
}: {
  disabled: boolean;
  modelData: ModelData;
  onSubmit: (data: ChatInputSubmission) => void;
}) {
  const [prompt, setPrompt] = useState("");

  return (
    <ChatInput
      value={prompt}
      onValueChange={setPrompt}
      onSubmit={onSubmit}
      disabled={disabled}
      modelData={modelData}
    />
  );
}

function RouteComponent() {
  const { id } = Route.useParams();
  const { messages, addMessage, setMessages } = useConversation();
  const { data: session } = useSession(id);
  const pendingMessage = queryClient.getQueryData<ChatInputSubmission>([
    "conversation",
    id,
  ]);
  const flushed = useRef(false);
  const sending = useRef(false);
  const stream = useRef<ConversationSubscription | null>(null);
  const [isSending, setIsSending] = useState(false);
  const [isStreaming, setIsStreaming] = useState(false);

  const sendText = async (text: string) => {
    if (sending.current || isStreaming || text.trim().length === 0) return;
    sending.current = true;
    setIsSending(true);
    setIsStreaming(true);
    try {
      await stream.current?.ready;
      await SessionService.sendMessage(id, { text: text.trim() });
    } catch (error) {
      setIsStreaming(false);
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
      throw error;
    } finally {
      sending.current = false;
      setIsSending(false);
    }
  };

  const handleSubmit = (data: ChatInputSubmission) => {
    void sendText(data.text);
  };

  const onStream = useCallback(
    (message: ConversationMessage) => {
      if (message.type === "AgentStarted") {
        setIsStreaming(true);
      } else if (
        message.type === "AgentEnded" ||
        message.type === "AgentInvocationError" ||
        message.type === "ResponseFailed"
      ) {
        setIsStreaming(false);
      }
      addMessage(message);
    },
    [addMessage],
  );

  useEffect(() => {
    let disposed = false;

    const subscription = ConversationStream.subscribe(id, (message) => {
      if (!disposed) onStream(message);
    });
    stream.current = subscription;

    const flushPending = async () => {
      if (disposed) return;

      const pending = queryClient.getQueryData<ChatInputSubmission>([
        "conversation",
        id,
      ]);
      if (!pending || flushed.current) return;

      flushed.current = true;
      setIsSending(true);
      setIsStreaming(true);
      try {
        await SessionService.sendMessage(id, { text: pending.text });
        queryClient.removeQueries({ queryKey: ["conversation", id] });
      } catch (error) {
        flushed.current = false;
        setIsStreaming(false);
        console.error("Failed to send pending message", error);
      } finally {
        setIsSending(false);
      }
    };

    void subscription.ready.then(flushPending).catch((error) => {
      if (!disposed) console.error("Failed to listen conversation", error);
    });

    return () => {
      disposed = true;
      stream.current = null;
      void subscription.close().catch((error) => {
        console.error("Failed to stop listening conversation", error);
      });
    };
  }, [id, onStream]);

  useEffect(() => {
    setMessages([]);
    setIsSending(false);
    setIsStreaming(false);
    flushed.current = false;
    sending.current = false;
  }, [id, setMessages]);

  useEffect(() => {
    let cancelled = false;

    void SessionService.getHistory(id)
      .then((history) => {
        if (cancelled) return;
        setMessages((current) => {
          const seen = new Set(current.map((message) => message.id));
          return [
            ...history.filter((message) => !seen.has(message.id)),
            ...current,
          ];
        });
      })
      .catch((error) => {
        if (!cancelled)
          console.error("Failed to load conversation history", error);
      });

    return () => {
      cancelled = true;
    };
  }, [id, setMessages]);

  return (
    <MessageScrollerProvider>
      <div className="relative flex h-dvh w-full flex-col overflow-hidden">
        <div className="relative min-h-0 flex-1 overflow-hidden">
          <ChatView messages={messages} sessionID={id} />
        </div>
        <div className="shrink-0 p-8 pt-0">
          <ChatComposer
            key={id}
            onSubmit={handleSubmit}
            disabled={isSending || isStreaming}
            modelData={
              pendingMessage?.modelData ?? {
                model: session?.current_model ?? "",
                provider: session?.current_provider_id ?? "",
              }
            }
          />
        </div>
      </div>
    </MessageScrollerProvider>
  );
}

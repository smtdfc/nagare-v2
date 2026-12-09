import { ChatInput, ChatInputSubmission } from "@/components/chat-input";
import { ChatView } from "@/components/chat-view";
import { MessageScrollerProvider } from "@/components/ui/message-scroller";
import { useConversation } from "@/hooks/use-conversation";
import { getErrorMessage } from "@/lib/error";
import { queryClient } from "@/lib/query-client";
import { sessionQuery, sessionsQuery, useSession } from "@/queries/session";
import {
  ConversationStream,
  ConversationSubscription,
} from "@/services/conversation-stream";
import { SessionService } from "@/services/session";
import { ConversationMessage } from "@/types/conversation-message";
import { ModelData } from "@/types/model";
import type { Session } from "@nagare-app/dtos";
import { createFileRoute } from "@tanstack/react-router";
import { useCallback, useEffect, useRef, useState } from "react";
import { toast } from "@/components/ui/toast";

export const Route = createFileRoute("/(dashboard)/conversation/$id")({
  component: RouteComponent,
});

function ChatComposer({
  disabled,
  isStreaming,
  isCancelling,
  modelData,
  onSubmit,
  onCancel,
  onModelChange,
}: {
  disabled: boolean;
  isStreaming: boolean;
  isCancelling: boolean;
  modelData: ModelData;
  onSubmit: (data: ChatInputSubmission) => void;
  onCancel: () => void;
  onModelChange: (modelData: ModelData) => void;
}) {
  const [prompt, setPrompt] = useState("");

  return (
    <ChatInput
      value={prompt}
      onValueChange={setPrompt}
      onSubmit={onSubmit}
      onCancel={onCancel}
      onModelChange={onModelChange}
      disabled={disabled}
      isStreaming={isStreaming}
      isCancelling={isCancelling}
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
  const [invokeID, setInvokeID] = useState("");
  const [isSending, setIsSending] = useState(false);
  const [isStreaming, setIsStreaming] = useState(false);
  const [isCancelling, setIsCancelling] = useState(false);

  const applyModel = useCallback(
    async (modelData: ModelData) => {
      if (!modelData.model || !modelData.provider) return;

      const current = queryClient.getQueryData<Session>(
        sessionQuery(id).queryKey,
      );
      if (
        current?.current_model === modelData.model &&
        current?.current_provider_id === modelData.provider
      ) {
        return;
      }

      const updated = await SessionService.switchModel(
        id,
        modelData.provider,
        modelData.model,
      );
      queryClient.setQueryData(sessionQuery(id).queryKey, updated);
      queryClient.setQueryData<Session[]>(
        sessionsQuery.queryKey,
        (currentList = []) =>
          currentList.map((item) =>
            item.id === updated.id ? updated : item,
          ),
      );
    },
    [id],
  );

  const handleModelChange = useCallback(
    (modelData: ModelData) => {
      void applyModel(modelData).catch((error) => {
        toast.add({
          type: "error",
          description: getErrorMessage(error),
          priority: "high",
        });
      });
    },
    [applyModel],
  );

  const sendText = async (text: string, modelData?: ModelData) => {
    if (sending.current || isStreaming || text.trim().length === 0) return;
    sending.current = true;
    setIsSending(true);
    setIsStreaming(true);
    try {
      await stream.current?.ready;
      if (modelData) {
        await applyModel(modelData);
      }
      const response = await SessionService.sendMessage(id, {
        text: text.trim(),
      });
      setInvokeID(response.invoke_id);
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
    void sendText(data.text, data.modelData);
  };

  const handleCancel = async () => {
    if (!invokeID || isCancelling) return;

    setIsCancelling(true);
    try {
      await SessionService.cancelInvocation(id, invokeID);
      setInvokeID("");
      setIsStreaming(false);
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    } finally {
      setIsCancelling(false);
    }
  };

  const onStream = useCallback(
    (message: ConversationMessage) => {
      if (message.type === "AgentStarted") {
        setInvokeID(message.invoke_id);
        setIsStreaming(true);
      } else if (
        message.type === "AgentEnded" ||
        message.type === "AgentInvocationError" ||
        message.type === "ResponseFailed"
      ) {
        setInvokeID("");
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
        await applyModel(pending.modelData);
        const response = await SessionService.sendMessage(id, {
          text: pending.text,
        });
        setInvokeID(response.invoke_id);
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
  }, [id, onStream, applyModel]);

  useEffect(() => {
    setMessages([]);
    setIsSending(false);
    setIsStreaming(false);
    setIsCancelling(false);
    flushed.current = false;
    sending.current = false;
    setInvokeID("");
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
          <ChatView messages={messages} sessionID={id} isStreaming={isStreaming} />
        </div>
        <div className="shrink-0 p-8 pt-0">
          <ChatComposer
            key={id}
            onSubmit={handleSubmit}
            onCancel={handleCancel}
            onModelChange={handleModelChange}
            disabled={isSending || isStreaming}
            isStreaming={isStreaming && invokeID !== ""}
            isCancelling={isCancelling}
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

import { ConversationMessage } from "@/types/conversation-message";
import { useCallback, useEffect, useRef, useState } from "react";

interface StreamBuffer {
  messageID: string;
  invokeID: string;
  type: ConversationMessage["type"];
  role?: string;
  text: string;
  revealed: number;
}

function streamContent(message: ConversationMessage): string | null {
  if (message.type === "text" && message.role === "agent") {
    return message.content;
  }
  if (message.type === "Reasoning") {
    return message.content;
  }
  return null;
}

function revealStep(remaining: number): number {
  return Math.min(200, Math.max(1, Math.ceil(remaining * 0.08)));
}

const endTypes: ReadonlySet<ConversationMessage["type"]> = new Set([
  "AgentEnded",
  "AgentInvocationError",
  "ResponseFailed",
]);

export function useConversation() {
  const [messages, setMessages] = useState<ConversationMessage[]>([]);
  const bufferRef = useRef<StreamBuffer | null>(null);
  const rafRef = useRef<number | null>(null);

  const revealFrame = useCallback(() => {
    const buffer = bufferRef.current;
    if (!buffer) return;

    const remaining = buffer.text.length - buffer.revealed;
    if (remaining <= 0) return;

    buffer.revealed += Math.min(remaining, revealStep(remaining));
    const content = buffer.text.slice(0, buffer.revealed);
    const messageID = buffer.messageID;
    setMessages((current) =>
      current.map((message) =>
        message.id === messageID
          ? ({ ...message, content } as ConversationMessage)
          : message,
      ),
    );

    if (buffer.revealed < buffer.text.length) {
      rafRef.current = requestAnimationFrame(revealFrame);
    }
  }, []);

  const scheduleReveal = useCallback(() => {
    if (rafRef.current !== null) return;
    rafRef.current = requestAnimationFrame(() => {
      rafRef.current = null;
      revealFrame();
    });
  }, [revealFrame]);

  const flushBuffer = useCallback(() => {
    const buffer = bufferRef.current;
    if (rafRef.current !== null) {
      cancelAnimationFrame(rafRef.current);
      rafRef.current = null;
    }
    if (!buffer) return;
    bufferRef.current = null;
    if (buffer.revealed >= buffer.text.length) return;

    const { messageID, text } = buffer;
    setMessages((current) =>
      current.map((message) =>
        message.id === messageID
          ? ({ ...message, content: text } as ConversationMessage)
          : message,
      ),
    );
  }, []);

  const addMessage = useCallback(
    (message: ConversationMessage) => {
      const content = streamContent(message);
      const buffer = bufferRef.current;
      const role = message.type === "text" ? message.role : undefined;

      if (
        content !== null &&
        buffer &&
        buffer.invokeID === message.invoke_id &&
        buffer.type === message.type &&
        buffer.role === role
      ) {
        buffer.text += content;
        scheduleReveal();
        return;
      }

      if (!endTypes.has(message.type)) {
        flushBuffer();
      }

      if (content !== null) {
        const first = content.slice(0, revealStep(content.length));
        bufferRef.current = {
          messageID: message.id,
          invokeID: message.invoke_id,
          type: message.type,
          role,
          text: content,
          revealed: first.length,
        };
        setMessages((current) => [
          ...current,
          { ...message, content: first } as ConversationMessage,
        ]);
        if (first.length < content.length) {
          scheduleReveal();
        }
        return;
      }

      setMessages((current) => [...current, message]);
    },
    [flushBuffer, scheduleReveal],
  );

  useEffect(() => {
    return () => {
      if (rafRef.current !== null) {
        cancelAnimationFrame(rafRef.current);
        rafRef.current = null;
      }
      bufferRef.current = null;
    };
  }, []);

  return {
    messages,
    addMessage,
    setMessages,
  };
}

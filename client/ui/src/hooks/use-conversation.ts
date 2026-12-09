import { ConversationMessage } from "@/types/conversation-message";
import { useCallback, useState } from "react";

export function useConversation() {
  const [messages, setMessages] = useState<ConversationMessage[]>([]);

  const addMessage = useCallback((message: ConversationMessage) => {
    setMessages((current) => {
      const last = current[current.length - 1];
      if (
        last &&
        last.invoke_id === message.invoke_id &&
        last.type === message.type
      ) {
        const fields = message as unknown as Record<string, unknown>;
        const lastFields = last as unknown as Record<string, unknown>;

        if (
          typeof fields.content === "string" &&
          typeof lastFields.content === "string"
        ) {
          const sameRole =
            message.type !== "text" || fields.role === lastFields.role;
          if (sameRole) {
            return [
              ...current.slice(0, -1),
              {
                ...last,
                content: `${lastFields.content}${fields.content}`,
              } as ConversationMessage,
            ];
          }
        }
      }

      return [...current, message];
    });
  }, []);

  return {
    messages,
    addMessage,
    setMessages,
  };
}

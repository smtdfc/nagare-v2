import { motion } from "motion/react";
import { MessageScrollerItem } from "./ui/message-scroller";
import { TextMessage } from "@nagare-app/message";
import { MESSAGE_ANIMATIONS } from "@/lib/message-animations";
import { Message, MessageContent } from "./ui/message";
import { Bubble, BubbleContent } from "./ui/bubble";

const MotionMessageScrollerItem = motion.create(MessageScrollerItem);

type ChatUserMessageProps = {
  message: TextMessage;
  shouldReduceMotion: boolean | null;
};

export function ChatUserTextMessage({
  message,
  shouldReduceMotion,
}: ChatUserMessageProps) {
  return (
    <MotionMessageScrollerItem
      key={message.id}
      messageId={message.id}
      scrollAnchor
      variants={MESSAGE_ANIMATIONS["slide-up"].variants}
      initial={shouldReduceMotion ? false : "initial"}
      animate="animate"
    >
      <Message align="end">
        <MessageContent>
          <Bubble align="end" variant="muted">
            <BubbleContent>{message.content}</BubbleContent>
          </Bubble>
        </MessageContent>
      </Message>
    </MotionMessageScrollerItem>
  );
}

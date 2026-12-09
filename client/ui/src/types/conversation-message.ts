import type {
  AgentEndedMessage,
  AgentInvocationErrorMessage,
  AgentStartedMessage,
  CronJobCreatedMessage,
  HumanApprovalRequestMessage,
  MessageType,
  ReasoningMessage,
  ResponseFailedMessage,
  Role,
  TextMessage,
  ToolCallMessage,
  ToolCallResultMessage,
  ToolPromoteMessage,
} from "@nagare-app/message";

export type { MessageType, Role };

export type ConversationMessage = {
  type: MessageType;
  invoke_id: string;
} & (
  | TextMessage
  | ReasoningMessage
  | ToolCallMessage
  | ToolCallResultMessage
  | ToolPromoteMessage
  | AgentStartedMessage
  | AgentEndedMessage
  | AgentInvocationErrorMessage
  | ResponseFailedMessage
  | HumanApprovalRequestMessage
  | CronJobCreatedMessage
);

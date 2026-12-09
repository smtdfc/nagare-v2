import {
  AgentEndedMessage,
  AgentInvocationErrorMessage,
  AgentStartedMessage,
  CronJobCreatedMessage,
  HumanApprovalRequestMessage,
  ReasoningMessage,
  ResponseFailedMessage,
  TextMessage,
  ToolCallMessage,
  ToolCallResultMessage,
  ToolPromoteMessage,
} from "@nagare-app/message";

export type MessageType =
  | "text"
  | "Reasoning"
  | "reasoning"
  | "AgentStarted"
  | "AgentEnded"
  | "AgentInvocationError"
  | "ToolCall"
  | "ToolCallResult"
  | "ToolPromote"
  | "ResponseFailed"
  | "HumanApprovalRequest"
  | "CronJobCreated";

export type Role = "user" | "agent" | "system";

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

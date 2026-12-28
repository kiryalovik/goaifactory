export type CellValue = 0 | 1;

export type BorderMode = "toroid" | "death";

export type RequestType =
  | "step"
  | "set_rule"
  | "set_border"
  | "set_size"
  | "set_pattern";

export interface StepRequest {
  type: "step";
}

export interface SetRuleRequest {
  type: "set_rule";
  rule: string;
}

export interface SetBorderRequest {
  type: "set_border";
  border: BorderMode;
}

export interface SetSizeRequest {
  type: "set_size";
  width: number;
  height: number;
}

export interface SetPatternRequest {
  type: "set_pattern";
  pattern: string;
}

export type ClientMessage =
  | StepRequest
  | SetRuleRequest
  | SetBorderRequest
  | SetSizeRequest
  | SetPatternRequest;

export interface StateMessage {
  type: "state";
  rule: string;
  border: BorderMode;
  width: number;
  height: number;
  pattern: string;
  generation: number;
  cells: CellValue[];
}

export interface ErrorMessage {
  type: "error";
  message: string;
}

export type ServerMessage = StateMessage | ErrorMessage;

export type ConnectionStatus =
  | "connecting"
  | "connected"
  | "reconnecting"
  | "disconnected";

export interface RuleOption {
  name: string;
  code: string;
}

export interface PatternOption {
  key: string;
  name: string;
}

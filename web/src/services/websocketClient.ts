import type {
  ClientMessage,
  ConnectionStatus,
  ServerMessage,
} from "../types/messages";
import { logger } from "../utils/logger";

const WS_OPEN = 1;

export type WebSocketFactory = (url: string) => WebSocket;

export interface WebSocketClientOptions {
  url: string;
  onMessage: (message: ServerMessage) => void;
  onStatusChange?: (status: ConnectionStatus) => void;
  onError?: (error: Error) => void;
  reconnect?: boolean;
  reconnectBaseDelayMs?: number;
  reconnectMaxDelayMs?: number;
  webSocketFactory?: WebSocketFactory;
}

function isServerMessage(value: unknown): value is ServerMessage {
  if (!value || typeof value !== "object") {
    return false;
  }
  const candidate = value as Record<string, unknown>;
  if (candidate.type === "error") {
    return typeof candidate.message === "string";
  }
  if (candidate.type === "state") {
    return (
      Array.isArray(candidate.cells) &&
      typeof candidate.rule === "string" &&
      typeof candidate.border === "string" &&
      typeof candidate.width === "number" &&
      typeof candidate.height === "number" &&
      typeof candidate.pattern === "string" &&
      typeof candidate.generation === "number"
    );
  }
  return false;
}

export class WebSocketClient {
  private readonly options: WebSocketClientOptions;
  private socket: WebSocket | null = null;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private reconnectAttempt = 0;
  private closedByUser = false;
  private status: ConnectionStatus = "disconnected";

  constructor(options: WebSocketClientOptions) {
    this.options = options;
  }

  connect(): void {
    if (this.socket && this.socket.readyState !== 3) {
      logger.debug("[ws] connect ignored; socket already active", {
        url: this.options.url,
        readyState: this.socket.readyState,
      });
      return;
    }
    this.closedByUser = false;
    this.clearReconnectTimer();
    this.openSocket(true);
  }

  send(message: ClientMessage): boolean {
    if (!this.socket || this.socket.readyState !== WS_OPEN) {
      const error = new Error(
        `Cannot send ${message.type}: WebSocket is not connected`,
      );
      logger.error("[ws] send failed", {
        type: message.type,
        reason: error.message,
      });
      this.reportError(error);
      return false;
    }

    try {
      this.socket.send(JSON.stringify(message));
      logger.debug("[ws] message sent", { type: message.type });
      return true;
    } catch (error) {
      logger.error("[ws] send failed", { type: message.type, error });
      this.reportError(
        error instanceof Error ? error : new Error(String(error)),
      );
      return false;
    }
  }

  close(): void {
    this.closedByUser = true;
    this.clearReconnectTimer();

    const socket = this.socket;
    this.socket = null;
    if (socket) {
      socket.close();
    }

    logger.debug("[ws] connection closed by client", { url: this.options.url });
    this.setStatus("disconnected");
  }

  getStatus(): ConnectionStatus {
    return this.status;
  }

  private openSocket(initialAttempt: boolean): void {
    const factory =
      this.options.webSocketFactory ?? ((url: string) => new WebSocket(url));

    this.setStatus(initialAttempt ? "connecting" : "reconnecting");
    logger.debug(
      initialAttempt ? "[ws] connecting" : "[ws] reconnecting",
      {
        url: this.options.url,
        attempt: this.reconnectAttempt,
      },
    );

    let socket: WebSocket;
    try {
      socket = factory(this.options.url);
    } catch (error) {
      logger.error("[ws] failed to create socket", { error });
      this.reportError(
        error instanceof Error ? error : new Error(String(error)),
      );
      this.scheduleReconnect();
      return;
    }
    this.socket = socket;

    socket.onopen = () => {
      if (this.socket !== socket) {
        return;
      }
      this.reconnectAttempt = 0;
      logger.debug("[ws] connected", { url: this.options.url });
      this.setStatus("connected");
    };

    socket.onmessage = (event: MessageEvent) => {
      if (this.socket !== socket) {
        return;
      }
      this.handleIncomingData(event.data);
    };

    socket.onerror = () => {
      if (this.socket !== socket) {
        return;
      }
      logger.error("[ws] socket error", { url: this.options.url });
      this.reportError(new Error("WebSocket transport error"));
    };

    socket.onclose = (event: CloseEvent) => {
      if (this.socket !== socket) {
        return;
      }
      this.socket = null;
      logger.debug("[ws] disconnected", {
        url: this.options.url,
        code: event.code,
        reason: event.reason,
        wasClean: event.wasClean,
      });

      if (this.closedByUser) {
        this.setStatus("disconnected");
        return;
      }
      this.scheduleReconnect();
    };
  }

  private handleIncomingData(data: unknown): void {
    try {
      const text = typeof data === "string" ? data : String(data);
      const parsed: unknown = JSON.parse(text);
      if (!isServerMessage(parsed)) {
        throw new Error("Unexpected server message shape");
      }
      logger.debug("[ws] message received", { type: parsed.type });
      this.options.onMessage(parsed);
    } catch (error) {
      logger.error("[ws] failed to parse message", { error });
      this.reportError(
        error instanceof Error ? error : new Error(String(error)),
      );
    }
  }

  private scheduleReconnect(): void {
    if (this.options.reconnect === false) {
      this.setStatus("disconnected");
      return;
    }

    this.setStatus("reconnecting");
    const baseDelay = this.options.reconnectBaseDelayMs ?? 500;
    const maxDelay = this.options.reconnectMaxDelayMs ?? 5000;
    const delay = Math.min(maxDelay, baseDelay * 2 ** this.reconnectAttempt);
    const attempt = this.reconnectAttempt;
    this.reconnectAttempt += 1;

    logger.debug("[ws] scheduling reconnect", {
      url: this.options.url,
      attempt,
      delayMs: delay,
    });

    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      if (!this.closedByUser) {
        this.openSocket(false);
      }
    }, delay);
  }

  private clearReconnectTimer(): void {
    if (this.reconnectTimer !== null) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
  }

  private setStatus(next: ConnectionStatus): void {
    if (this.status === next) {
      return;
    }
    this.status = next;
    logger.debug("[ws] connection status changed", {
      status: next,
      url: this.options.url,
    });
    this.options.onStatusChange?.(next);
  }

  private reportError(error: Error): void {
    this.options.onError?.(error);
  }
}

import { useCallback, useEffect, useRef, useState } from "react";

import { WebSocketClient } from "../services/websocketClient";
import type {
  ClientMessage,
  ConnectionStatus,
  ServerMessage,
} from "../types/messages";
import { logger } from "../utils/logger";

export function resolveWebSocketUrl(override?: string): string {
  if (override) {
    return override;
  }
  const env = import.meta.env as Record<string, string | undefined>;
  if (env.VITE_WS_URL) {
    return env.VITE_WS_URL;
  }
  if (typeof window === "undefined") {
    return "ws://localhost/ws";
  }
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  return `${protocol}//${window.location.host}/ws`;
}

export interface UseWebSocketResult {
  status: ConnectionStatus;
  lastMessage: ServerMessage | null;
  error: string | null;
  send: (message: ClientMessage) => boolean;
}

export function useWebSocket(
  url?: string,
  onMessage?: (message: ServerMessage) => void,
): UseWebSocketResult {
  const [status, setStatus] = useState<ConnectionStatus>("connecting");
  const [lastMessage, setLastMessage] = useState<ServerMessage | null>(null);
  const [error, setError] = useState<string | null>(null);
  const clientRef = useRef<WebSocketClient | null>(null);
  const onMessageRef = useRef(onMessage);

  useEffect(() => {
    onMessageRef.current = onMessage;
  }, [onMessage]);

  useEffect(() => {
    const client = new WebSocketClient({
      url: resolveWebSocketUrl(url),
      onMessage: (message) => {
        setLastMessage(message);
        onMessageRef.current?.(message);
      },
      onStatusChange: (nextStatus) => {
        logger.debug("[hook] connection status updated", {
          status: nextStatus,
        });
        setStatus(nextStatus);
        if (nextStatus === "connected") {
          setError(null);
        }
      },
      onError: (nextError) => {
        setError(nextError.message);
      },
    });

    clientRef.current = client;
    client.connect();

    return () => {
      client.close();
      clientRef.current = null;
    };
  }, [url]);

  const send = useCallback((message: ClientMessage): boolean => {
    const client = clientRef.current;
    if (!client) {
      logger.error("[hook] send attempted before client initialization", {
        type: message.type,
      });
      return false;
    }
    return client.send(message);
  }, []);

  return { status, lastMessage, error, send };
}

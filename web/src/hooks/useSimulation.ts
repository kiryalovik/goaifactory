import { useCallback, useEffect, useRef, useState } from "react";

import type {
  BorderMode,
  ConnectionStatus,
  ServerMessage,
  StateMessage,
} from "../types/messages";
import { logger } from "../utils/logger";
import { useWebSocket } from "./useWebSocket";

export const DEFAULT_SPEED = 10;
export const MIN_SPEED = 1;
export const MAX_SPEED = 30;
export const DEFAULT_FIELD_SIZE = 60;

export interface SimulationController {
  state: StateMessage | null;
  connectionStatus: ConnectionStatus;
  error: string | null;
  running: boolean;
  speed: number;
  toggleRunning: () => void;
  setRunning: (running: boolean) => void;
  setSpeed: (speed: number) => void;
  selectRule: (code: string) => void;
  selectBorder: (border: BorderMode) => void;
  selectSize: (size: number) => void;
  selectPattern: (pattern: string) => void;
  refill: () => void;
}

export function useSimulation(wsUrl?: string): SimulationController {
  const [state, setState] = useState<StateMessage | null>(null);
  const [running, setRunningState] = useState(false);
  const [speed, setSpeedState] = useState(DEFAULT_SPEED);
  const [serverError, setServerError] = useState<string | null>(null);
  const awaitingStepRef = useRef(false);

  const handleMessage = useCallback((message: ServerMessage) => {
    awaitingStepRef.current = false;
    if (message.type === "state") {
      logger.debug("[simulation] state applied", {
        generation: message.generation,
        rule: message.rule,
        border: message.border,
        width: message.width,
        height: message.height,
        pattern: message.pattern,
        cells: message.cells.length,
      });
      setState(message);
      setServerError(null);
      return;
    }

    logger.error("[simulation] server error frame", {
      message: message.message,
    });
    setServerError(message.message);
  }, []);

  const {
    status: connectionStatus,
    send,
    error: transportError,
  } = useWebSocket(wsUrl, handleMessage);

  useEffect(() => {
    if (connectionStatus === "connected") {
      return;
    }
    awaitingStepRef.current = false;
    if (running) {
      logger.debug("[simulation] connection unavailable; pausing", {
        status: connectionStatus,
      });
      setRunningState(false);
    }
    setState(null);
  }, [connectionStatus, running]);

  const hasState = state !== null;

  useEffect(() => {
    if (!running || connectionStatus !== "connected" || !hasState) {
      return;
    }

    const intervalMs = Math.max(10, Math.round(1000 / speed));
    logger.debug("[simulation] timer started", { speed, intervalMs });

    const timer = window.setInterval(() => {
      if (awaitingStepRef.current) {
        logger.debug(
          "[simulation] tick skipped; previous step response pending",
        );
        return;
      }
      logger.debug("[simulation] timer tick, requesting step", { speed });
      awaitingStepRef.current = true;
      const sent = send({ type: "step" });
      if (!sent) {
        awaitingStepRef.current = false;
        logger.error("[simulation] failed to send step", { speed });
      }
    }, intervalMs);

    return () => {
      window.clearInterval(timer);
      logger.debug("[simulation] timer stopped", { speed });
    };
  }, [running, speed, connectionStatus, hasState, send]);

  const setRunning = useCallback(
    (nextRunning: boolean) => {
      logger.debug("[simulation] setRunning requested", { running: nextRunning });
      if (!nextRunning) {
        setRunningState(false);
        return;
      }
      if (connectionStatus !== "connected" || state === null) {
        logger.warn("[simulation] cannot run without connection and state", {
          status: connectionStatus,
          hasState: state !== null,
        });
        return;
      }
      setRunningState(true);
    },
    [connectionStatus, state],
  );

  const toggleRunning = useCallback(() => {
    if (running) {
      logger.debug("[simulation] pause requested");
      setRunningState(false);
      return;
    }
    if (connectionStatus !== "connected" || state === null) {
      logger.warn("[simulation] cannot run without connection and state", {
        status: connectionStatus,
        hasState: state !== null,
      });
      return;
    }
    logger.debug("[simulation] run requested");
    setRunningState(true);
  }, [running, connectionStatus, state]);

  const setSpeed = useCallback((nextSpeed: number) => {
    const clamped = Math.min(
      MAX_SPEED,
      Math.max(MIN_SPEED, Math.round(nextSpeed)),
    );
    logger.debug("[simulation] speed changed", { speed: clamped });
    setSpeedState(clamped);
  }, []);

  const selectRule = useCallback(
    (code: string) => {
      logger.debug("[simulation] sending set_rule", { rule: code });
      send({ type: "set_rule", rule: code });
    },
    [send],
  );

  const selectBorder = useCallback(
    (border: BorderMode) => {
      logger.debug("[simulation] sending set_border", { border });
      send({ type: "set_border", border });
    },
    [send],
  );

  const selectSize = useCallback(
    (size: number) => {
      logger.debug("[simulation] sending set_size", { size });
      send({ type: "set_size", width: size, height: size });
    },
    [send],
  );

  const selectPattern = useCallback(
    (pattern: string) => {
      logger.debug("[simulation] pattern change: pausing and sending", {
        pattern,
      });
      setRunningState(false);
      send({ type: "set_pattern", pattern });
    },
    [send],
  );

  const refill = useCallback(() => {
    if (!state) {
      logger.warn("[simulation] refill requested without state");
      return;
    }
    logger.debug("[simulation] refill: pausing and re-applying pattern", {
      pattern: state.pattern,
    });
    setRunningState(false);
    send({ type: "set_pattern", pattern: state.pattern });
  }, [send, state]);

  return {
    state,
    connectionStatus,
    error: serverError ?? transportError,
    running,
    speed,
    toggleRunning,
    setRunning,
    setSpeed,
    selectRule,
    selectBorder,
    selectSize,
    selectPattern,
    refill,
  };
}

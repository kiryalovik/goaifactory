import { useEffect, useRef } from "react";

import type { StateMessage } from "../types/messages";
import { logger } from "../utils/logger";

const BACKGROUND_COLOR = "#040804";
const ALIVE_COLOR = "#39ff14";
const RENDER_LOG_INTERVAL = 30;

export interface GameCanvasProps {
  state: StateMessage | null;
}

export function GameCanvas({ state }: GameCanvasProps) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const renderCountRef = useRef(0);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) {
      return;
    }
    const context = canvas.getContext("2d");
    if (!context) {
      logger.error("[canvas] 2d rendering context unavailable");
      return;
    }

    if (!state || state.width <= 0 || state.height <= 0) {
      if (canvas.width !== 1 || canvas.height !== 1) {
        canvas.width = 1;
        canvas.height = 1;
      }
      context.fillStyle = BACKGROUND_COLOR;
      context.fillRect(0, 0, 1, 1);
      return;
    }

    const { width, height, cells } = state;
    if (canvas.width !== width || canvas.height !== height) {
      canvas.width = width;
      canvas.height = height;
    }

    context.fillStyle = BACKGROUND_COLOR;
    context.fillRect(0, 0, width, height);

    context.fillStyle = ALIVE_COLOR;
    for (let y = 0; y < height; y++) {
      const rowOffset = y * width;
      for (let x = 0; x < width; x++) {
        if (cells[rowOffset + x] === 1) {
          context.fillRect(x, y, 1, 1);
        }
      }
    }

    renderCountRef.current += 1;
    if (
      renderCountRef.current === 1 ||
      renderCountRef.current % RENDER_LOG_INTERVAL === 0
    ) {
      logger.debug("[canvas] frame rendered", {
        frame: renderCountRef.current,
        width,
        height,
        generation: state.generation,
      });
    }
  }, [state]);

  return (
    <div className="canvas-wrap">
      <canvas
        ref={canvasRef}
        className="game-canvas"
        data-testid="game-canvas"
        aria-label="Game of Life field"
      />
    </div>
  );
}

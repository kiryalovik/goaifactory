import { render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { StateMessage } from "../types/messages";
import { GameCanvas } from "./GameCanvas";

function makeState(
  width: number,
  height: number,
  cells: Array<0 | 1>,
  generation = 0,
): StateMessage {
  return {
    type: "state",
    rule: "B3/S23",
    border: "toroid",
    width,
    height,
    pattern: "random",
    generation,
    cells,
  };
}

describe("GameCanvas", () => {
  let fillRect: ReturnType<typeof vi.fn>;
  let context: CanvasRenderingContext2D;

  beforeEach(() => {
    fillRect = vi.fn();
    context = {
      fillStyle: "",
      fillRect,
    } as unknown as CanvasRenderingContext2D;
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(
      context as unknown as RenderingContext,
    );
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("draws background and alive cells for the full grid", () => {
    const state = makeState(3, 3, [0, 1, 0, 1, 0, 1, 0, 1, 0]);
    render(<GameCanvas state={state} />);

    const canvas = screen.getByTestId("game-canvas") as HTMLCanvasElement;
    expect(canvas.width).toBe(3);
    expect(canvas.height).toBe(3);
    expect(fillRect).toHaveBeenCalledTimes(5);
    expect(fillRect).toHaveBeenNthCalledWith(1, 0, 0, 3, 3);
    expect(fillRect).toHaveBeenNthCalledWith(2, 1, 0, 1, 1);
    expect(fillRect).toHaveBeenNthCalledWith(3, 0, 1, 1, 1);
    expect(fillRect).toHaveBeenNthCalledWith(4, 2, 1, 1, 1);
    expect(fillRect).toHaveBeenNthCalledWith(5, 1, 2, 1, 1);
    expect(context.fillStyle).toBe("#39ff14");
  });

  it("redraws when the state changes and resizes the canvas", () => {
    const first = makeState(2, 2, [1, 0, 0, 0], 0);
    const { rerender } = render(<GameCanvas state={first} />);
    const canvas = screen.getByTestId("game-canvas") as HTMLCanvasElement;
    expect(canvas.width).toBe(2);
    expect(canvas.height).toBe(2);
    expect(fillRect).toHaveBeenCalledTimes(2);

    fillRect.mockClear();
    const second = makeState(4, 2, [0, 0, 1, 0, 0, 1, 0, 1], 1);
    rerender(<GameCanvas state={second} />);
    expect(canvas.width).toBe(4);
    expect(canvas.height).toBe(2);
    expect(fillRect).toHaveBeenCalledTimes(4);
    expect(fillRect).toHaveBeenNthCalledWith(1, 0, 0, 4, 2);
    expect(fillRect).toHaveBeenNthCalledWith(2, 2, 0, 1, 1);
    expect(fillRect).toHaveBeenNthCalledWith(3, 1, 1, 1, 1);
    expect(fillRect).toHaveBeenNthCalledWith(4, 3, 1, 1, 1);
  });

  it("draws an empty frame when state is null", () => {
    render(<GameCanvas state={null} />);
    const canvas = screen.getByTestId("game-canvas") as HTMLCanvasElement;
    expect(canvas.width).toBe(1);
    expect(canvas.height).toBe(1);
    expect(fillRect).toHaveBeenCalledTimes(1);
    expect(fillRect).toHaveBeenCalledWith(0, 0, 1, 1);
    expect(context.fillStyle).toBe("#040804");
  });
});

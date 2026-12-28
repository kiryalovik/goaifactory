import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  FakeWebSocket,
  parseSent,
} from "../test/fakeWebSocket";
import type { StateMessage } from "../types/messages";
import { useSimulation } from "./useSimulation";

function makeState(overrides: Partial<StateMessage> = {}): StateMessage {
  return {
    type: "state",
    rule: "B3/S23",
    border: "toroid",
    width: 60,
    height: 60,
    pattern: "random",
    generation: 0,
    cells: new Array<0 | 1>(60 * 60).fill(0),
    ...overrides,
  };
}

type AnySent = { type: string; [key: string]: unknown };

function stepCount(socket: FakeWebSocket): number {
  return parseSent<AnySent>(socket).filter((m) => m.type === "step").length;
}

describe("useSimulation", () => {
  beforeEach(() => {
    FakeWebSocket.reset();
    vi.useFakeTimers();
    vi.stubGlobal("WebSocket", FakeWebSocket);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.useRealTimers();
  });

  it("tracks connection status and applies server state frames", () => {
    const { result } = renderHook(() =>
      useSimulation("ws://test.local/ws"),
    );

    expect(result.current.connectionStatus).toBe("connecting");
    expect(result.current.state).toBeNull();
    expect(FakeWebSocket.instances[0].url).toBe("ws://test.local/ws");

    const socket = FakeWebSocket.instances[0];
    act(() => {
      socket.open();
    });
    expect(result.current.connectionStatus).toBe("connected");

    const initial = makeState({ generation: 0 });
    act(() => {
      socket.receive(initial);
    });
    expect(result.current.state).toEqual(initial);
    expect(result.current.error).toBeNull();

    act(() => {
      socket.receive({ type: "error", message: "something failed" });
    });
    expect(result.current.error).toBe("something failed");

    const next = makeState({ generation: 1 });
    act(() => {
      socket.receive(next);
    });
    expect(result.current.state).toEqual(next);
    expect(result.current.error).toBeNull();
  });

  it("paces step requests without overlap while running", () => {
    const { result } = renderHook(() =>
      useSimulation("ws://test.local/ws"),
    );
    const socket = FakeWebSocket.instances[0];
    act(() => {
      socket.open();
      socket.receive(makeState({ generation: 0 }));
    });

    act(() => {
      result.current.setRunning(true);
    });
    expect(result.current.running).toBe(true);

    // Default speed 10 => 100ms tick; first tick sends one step.
    act(() => {
      vi.advanceTimersByTime(100);
    });
    expect(stepCount(socket)).toBe(1);

    // No response yet: subsequent ticks must not send overlapping steps.
    act(() => {
      vi.advanceTimersByTime(500);
    });
    expect(stepCount(socket)).toBe(1);

    // Response clears the in-flight marker; next tick sends again.
    act(() => {
      socket.receive(makeState({ generation: 1 }));
    });
    expect(result.current.state?.generation).toBe(1);
    act(() => {
      vi.advanceTimersByTime(100);
    });
    expect(stepCount(socket)).toBe(2);

    // Pause stops advancing.
    act(() => {
      result.current.setRunning(false);
    });
    act(() => {
      socket.receive(makeState({ generation: 2 }));
      vi.advanceTimersByTime(1000);
    });
    expect(stepCount(socket)).toBe(2);

    // Resume preserves state and continues stepping.
    act(() => {
      result.current.setRunning(true);
    });
    expect(result.current.state?.generation).toBe(2);
    act(() => {
      vi.advanceTimersByTime(100);
    });
    expect(stepCount(socket)).toBe(3);
  });

  it("applies speed changes immediately and clamps the range", () => {
    const { result } = renderHook(() =>
      useSimulation("ws://test.local/ws"),
    );
    const socket = FakeWebSocket.instances[0];
    act(() => {
      socket.open();
      socket.receive(makeState());
    });

    act(() => {
      result.current.setSpeed(20);
      result.current.setRunning(true);
    });
    expect(result.current.speed).toBe(20);

    act(() => {
      vi.advanceTimersByTime(49);
    });
    expect(stepCount(socket)).toBe(0);
    act(() => {
      vi.advanceTimersByTime(1);
    });
    expect(stepCount(socket)).toBe(1);

    act(() => {
      result.current.setSpeed(500);
    });
    expect(result.current.speed).toBe(30);
    act(() => {
      result.current.setSpeed(-10);
    });
    expect(result.current.speed).toBe(1);
  });

  it("sends control commands and pauses only on pattern changes", () => {
    const { result } = renderHook(() =>
      useSimulation("ws://test.local/ws"),
    );
    const socket = FakeWebSocket.instances[0];
    act(() => {
      socket.open();
      socket.receive(makeState());
    });

    act(() => {
      result.current.setRunning(true);
    });

    act(() => {
      result.current.selectRule("B36/S23");
    });
    expect(result.current.running).toBe(true);

    act(() => {
      result.current.selectBorder("death");
    });
    expect(result.current.running).toBe(true);

    act(() => {
      result.current.selectSize(40);
    });
    expect(result.current.running).toBe(true);

    act(() => {
      result.current.selectPattern("glider");
    });
    expect(result.current.running).toBe(false);

    const sent = parseSent<AnySent>(socket).filter((m) => m.type !== "step");
    expect(sent).toEqual([
      { type: "set_rule", rule: "B36/S23" },
      { type: "set_border", border: "death" },
      { type: "set_size", width: 40, height: 40 },
      { type: "set_pattern", pattern: "glider" },
    ]);

    act(() => {
      socket.receive(
        makeState({ pattern: "glider", width: 40, height: 40 }),
      );
    });
    act(() => {
      result.current.setRunning(true);
      result.current.refill();
    });
    expect(result.current.running).toBe(false);
    const afterRefill = parseSent<AnySent>(socket).filter(
      (m) => m.type === "set_pattern",
    );
    expect(afterRefill).toHaveLength(2);
    expect(afterRefill[1]).toEqual({
      type: "set_pattern",
      pattern: "glider",
    });
  });

  it("pauses and clears state on disconnect, then reconnects fresh", () => {
    const { result } = renderHook(() =>
      useSimulation("ws://test.local/ws"),
    );
    const first = FakeWebSocket.instances[0];
    act(() => {
      first.open();
      first.receive(makeState({ generation: 5 }));
    });
    act(() => {
      result.current.setRunning(true);
    });
    expect(result.current.running).toBe(true);

    act(() => {
      first.serverClose();
    });
    expect(result.current.connectionStatus).toBe("reconnecting");
    expect(result.current.running).toBe(false);
    expect(result.current.state).toBeNull();

    act(() => {
      vi.advanceTimersByTime(500);
    });
    expect(FakeWebSocket.instances).toHaveLength(2);
    const second = FakeWebSocket.instances[1];
    act(() => {
      second.open();
      second.receive(makeState({ generation: 0 }));
    });
    expect(result.current.connectionStatus).toBe("connected");
    expect(result.current.state?.generation).toBe(0);
    expect(result.current.running).toBe(false);
  });
});

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { ServerMessage, StateMessage } from "../types/messages";
import {
  FakeWebSocket,
  fakeWebSocketFactory,
  parseSent,
} from "../test/fakeWebSocket";
import { WebSocketClient } from "./websocketClient";

function makeState(overrides: Partial<StateMessage> = {}): StateMessage {
  return {
    type: "state",
    rule: "B3/S23",
    border: "toroid",
    width: 2,
    height: 2,
    pattern: "random",
    generation: 0,
    cells: [0, 1, 0, 1],
    ...overrides,
  };
}

describe("WebSocketClient", () => {
  beforeEach(() => {
    FakeWebSocket.reset();
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("connects, reports status transitions, sends and receives messages", () => {
    const onMessage = vi.fn<(message: ServerMessage) => void>();
    const onStatusChange = vi.fn();
    const onError = vi.fn();

    const client = new WebSocketClient({
      url: "ws://localhost/ws",
      onMessage,
      onStatusChange,
      onError,
      webSocketFactory: fakeWebSocketFactory(),
    });

    client.connect();
    expect(client.getStatus()).toBe("connecting");
    expect(onStatusChange).toHaveBeenLastCalledWith("connecting");

    const socket = FakeWebSocket.instances[0];
    expect(socket.url).toBe("ws://localhost/ws");

    socket.open();
    expect(client.getStatus()).toBe("connected");
    expect(onStatusChange).toHaveBeenLastCalledWith("connected");

    const state = makeState();
    socket.receive(state);
    expect(onMessage).toHaveBeenCalledWith(state);

    expect(client.send({ type: "step" })).toBe(true);
    expect(parseSent(socket)).toEqual([{ type: "step" }]);

    client.close();
    expect(client.getStatus()).toBe("disconnected");
    expect(onStatusChange).toHaveBeenLastCalledWith("disconnected");
    expect(onError).not.toHaveBeenCalled();
  });

  it("reports send failures when the socket is not open", () => {
    const onError = vi.fn();
    const client = new WebSocketClient({
      url: "ws://localhost/ws",
      onMessage: vi.fn(),
      onError,
      webSocketFactory: fakeWebSocketFactory(),
    });

    client.connect();
    const socket = FakeWebSocket.instances[0];
    expect(client.send({ type: "step" })).toBe(false);
    expect(onError).toHaveBeenCalledTimes(1);
    expect(socket.sent).toHaveLength(0);

    socket.open();
    socket.readyState = 2; // closing
    expect(client.send({ type: "step" })).toBe(false);
    expect(onError).toHaveBeenCalledTimes(2);
  });

  it("reports parse and shape errors without dropping the connection", () => {
    const onMessage = vi.fn();
    const onError = vi.fn();
    const client = new WebSocketClient({
      url: "ws://localhost/ws",
      onMessage,
      onError,
      webSocketFactory: fakeWebSocketFactory(),
    });

    client.connect();
    const socket = FakeWebSocket.instances[0];
    socket.open();

    socket.receiveRaw("{not-json");
    expect(onError).toHaveBeenCalledTimes(1);
    expect(onMessage).not.toHaveBeenCalled();
    expect(client.getStatus()).toBe("connected");

    socket.receive({ type: "unexpected" });
    expect(onError).toHaveBeenCalledTimes(2);
    expect(onMessage).not.toHaveBeenCalled();

    const valid = makeState({ generation: 3 });
    socket.receive(valid);
    expect(onMessage).toHaveBeenCalledWith(valid);
  });

  it("reconnects after an unexpected close and stops after close()", () => {
    const onStatusChange = vi.fn();
    const client = new WebSocketClient({
      url: "ws://localhost/ws",
      onMessage: vi.fn(),
      onStatusChange,
      reconnect: true,
      reconnectBaseDelayMs: 100,
      reconnectMaxDelayMs: 1000,
      webSocketFactory: fakeWebSocketFactory(),
    });

    client.connect();
    const first = FakeWebSocket.instances[0];
    first.open();

    first.serverClose();
    expect(client.getStatus()).toBe("reconnecting");
    expect(onStatusChange).toHaveBeenLastCalledWith("reconnecting");

    vi.advanceTimersByTime(99);
    expect(FakeWebSocket.instances).toHaveLength(1);

    vi.advanceTimersByTime(1);
    expect(FakeWebSocket.instances).toHaveLength(2);
    const second = FakeWebSocket.instances[1];
    expect(second.url).toBe("ws://localhost/ws");

    second.open();
    expect(client.getStatus()).toBe("connected");

    second.serverClose();
    vi.advanceTimersByTime(100);
    expect(FakeWebSocket.instances).toHaveLength(3);

    client.close();
    const countAfterClose = FakeWebSocket.instances.length;
    vi.advanceTimersByTime(10_000);
    expect(FakeWebSocket.instances).toHaveLength(countAfterClose);
    expect(client.getStatus()).toBe("disconnected");
  });

  it("backs off exponentially across consecutive failed reconnects", () => {
    const client = new WebSocketClient({
      url: "ws://localhost/ws",
      onMessage: vi.fn(),
      reconnect: true,
      reconnectBaseDelayMs: 100,
      reconnectMaxDelayMs: 250,
      webSocketFactory: fakeWebSocketFactory(),
    });

    client.connect();
    const first = FakeWebSocket.instances[0];
    first.open();
    first.serverClose();

    vi.advanceTimersByTime(100);
    const second = FakeWebSocket.instances[1];
    second.serverClose();

    vi.advanceTimersByTime(199);
    expect(FakeWebSocket.instances).toHaveLength(2);
    vi.advanceTimersByTime(1);
    expect(FakeWebSocket.instances).toHaveLength(3);

    const third = FakeWebSocket.instances[2];
    third.serverClose();

    // Capped at reconnectMaxDelayMs (250ms), not 400ms.
    vi.advanceTimersByTime(249);
    expect(FakeWebSocket.instances).toHaveLength(3);
    vi.advanceTimersByTime(1);
    expect(FakeWebSocket.instances).toHaveLength(4);

    client.close();
  });

  it("does not reconnect when reconnect is disabled", () => {
    const client = new WebSocketClient({
      url: "ws://localhost/ws",
      onMessage: vi.fn(),
      reconnect: false,
      webSocketFactory: fakeWebSocketFactory(),
    });

    client.connect();
    FakeWebSocket.instances[0].open();
    FakeWebSocket.instances[0].serverClose();
    expect(client.getStatus()).toBe("disconnected");
    vi.advanceTimersByTime(10_000);
    expect(FakeWebSocket.instances).toHaveLength(1);
  });
});

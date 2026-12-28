export class FakeWebSocket {
  static instances: FakeWebSocket[] = [];

  static reset(): void {
    FakeWebSocket.instances = [];
  }

  readonly url: string;
  readyState = 0;
  sent: string[] = [];
  onopen: ((event: Event) => void) | null = null;
  onmessage: ((event: MessageEvent) => void) | null = null;
  onerror: ((event: Event) => void) | null = null;
  onclose: ((event: CloseEvent) => void) | null = null;

  constructor(url: string) {
    this.url = url;
    FakeWebSocket.instances.push(this);
  }

  send(data: string): void {
    this.sent.push(data);
  }

  close(): void {
    this.readyState = 3;
    this.onclose?.({
      code: 1000,
      reason: "",
      wasClean: true,
    } as CloseEvent);
  }

  open(): void {
    this.readyState = 1;
    this.onopen?.({} as Event);
  }

  receive(payload: unknown): void {
    this.receiveRaw(JSON.stringify(payload));
  }

  receiveRaw(data: string): void {
    this.onmessage?.({ data } as MessageEvent);
  }

  serverClose(): void {
    this.readyState = 3;
    this.onclose?.({
      code: 1006,
      reason: "connection lost",
      wasClean: false,
    } as CloseEvent);
  }
}

export function fakeWebSocketFactory(): (url: string) => WebSocket {
  return (url: string) => new FakeWebSocket(url) as unknown as WebSocket;
}

export function parseSent<T = Record<string, unknown>>(
  socket: FakeWebSocket,
): T[] {
  return socket.sent.map((payload) => JSON.parse(payload) as T);
}

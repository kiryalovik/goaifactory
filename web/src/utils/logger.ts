type LogLevel = "debug" | "info" | "warn" | "error" | "silent";

const LEVEL_PRIORITY: Record<LogLevel, number> = {
  debug: 10,
  info: 20,
  warn: 30,
  error: 40,
  silent: 100,
};

function resolveLogLevel(): LogLevel {
  const env = import.meta.env as Record<string, string | boolean | undefined>;
  const configured = String(env.VITE_LOG_LEVEL ?? "").toLowerCase();
  if (configured in LEVEL_PRIORITY) {
    return configured as LogLevel;
  }
  return env.DEV ? "debug" : "info";
}

const activeLevel = resolveLogLevel();

export const logger = {
  debug(message: string, ...args: unknown[]): void {
    if (LEVEL_PRIORITY[activeLevel] <= LEVEL_PRIORITY.debug) {
      console.debug(`[debug] ${message}`, ...args);
    }
  },
  info(message: string, ...args: unknown[]): void {
    if (LEVEL_PRIORITY[activeLevel] <= LEVEL_PRIORITY.info) {
      console.info(`[info] ${message}`, ...args);
    }
  },
  warn(message: string, ...args: unknown[]): void {
    if (LEVEL_PRIORITY[activeLevel] <= LEVEL_PRIORITY.warn) {
      console.warn(`[warn] ${message}`, ...args);
    }
  },
  error(message: string, ...args: unknown[]): void {
    if (LEVEL_PRIORITY[activeLevel] <= LEVEL_PRIORITY.error) {
      console.error(`[error] ${message}`, ...args);
    }
  },
};

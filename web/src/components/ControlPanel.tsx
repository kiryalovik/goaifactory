import {
  BORDER_OPTIONS,
  DEFAULT_BORDER,
  DEFAULT_PATTERN,
  DEFAULT_RULE_CODE,
  FIELD_SIZES,
  PATTERN_CATALOG,
  RULE_CATALOG,
} from "../constants/simulation";
import { MAX_SPEED, MIN_SPEED } from "../hooks/useSimulation";
import type {
  BorderMode,
  ConnectionStatus,
  StateMessage,
} from "../types/messages";
import { logger } from "../utils/logger";

export interface ControlPanelProps {
  state: StateMessage | null;
  connectionStatus: ConnectionStatus;
  error: string | null;
  running: boolean;
  speed: number;
  onToggleRunning: () => void;
  onSpeedChange: (speed: number) => void;
  onRuleChange: (code: string) => void;
  onBorderChange: (border: BorderMode) => void;
  onSizeChange: (size: number) => void;
  onPatternChange: (pattern: string) => void;
  onRefill: () => void;
}

export function ControlPanel({
  state,
  connectionStatus,
  error,
  running,
  speed,
  onToggleRunning,
  onSpeedChange,
  onRuleChange,
  onBorderChange,
  onSizeChange,
  onPatternChange,
  onRefill,
}: ControlPanelProps) {
  const connected = connectionStatus === "connected";
  const controlsDisabled = !connected || state === null;

  const ruleValue = state?.rule ?? DEFAULT_RULE_CODE;
  const borderValue = state?.border ?? DEFAULT_BORDER;
  const patternValue = state?.pattern ?? DEFAULT_PATTERN;
  const sizeValue = state ? `${state.width}` : "60";

  const sizeValues: number[] = [...FIELD_SIZES];
  if (state && !sizeValues.includes(state.width)) {
    sizeValues.push(state.width);
    sizeValues.sort((a, b) => a - b);
  }

  let statusLabel = connectionStatus.toUpperCase();
  if (connected) {
    statusLabel = running ? "RUNNING" : "PAUSED";
  }

  const handleToggleRunning = () => {
    logger.info("[controls] toggle run", { running: !running });
    onToggleRunning();
  };

  const handleRefill = () => {
    logger.info("[controls] refill pattern", { pattern: patternValue });
    onRefill();
  };

  const handleRuleChange = (value: string) => {
    logger.info("[controls] change rule", { rule: value, command: "set_rule" });
    onRuleChange(value);
  };

  const handleBorderChange = (value: string) => {
    logger.info("[controls] change border", {
      border: value,
      command: "set_border",
    });
    onBorderChange(value as BorderMode);
  };

  const handleSizeChange = (value: string) => {
    const size = Number.parseInt(value, 10);
    logger.info("[controls] change size", { size, command: "set_size" });
    onSizeChange(size);
  };

  const handlePatternChange = (value: string) => {
    logger.info("[controls] change pattern", {
      pattern: value,
      command: "set_pattern",
    });
    onPatternChange(value);
  };

  const handleSpeedChange = (value: string) => {
    const nextSpeed = Number.parseInt(value, 10);
    logger.info("[controls] change speed", { speed: nextSpeed });
    onSpeedChange(nextSpeed);
  };

  return (
    <aside className="panel">
      <h2>Simulation</h2>
      <div className="group">
        <div className="row">
          <button
            type="button"
            className={running ? undefined : "primary"}
            onClick={handleToggleRunning}
            disabled={controlsDisabled}
            aria-pressed={running}
          >
            {running ? "❚❚ Pause" : "▶ Run"}
          </button>
          <button type="button" onClick={handleRefill} disabled={controlsDisabled}>
            Refill
          </button>
        </div>
      </div>

      <h2>Rule</h2>
      <div className="group">
        <select
          id="rule-select"
          aria-label="Rule"
          value={ruleValue}
          onChange={(event) => handleRuleChange(event.target.value)}
          disabled={controlsDisabled}
        >
          {RULE_CATALOG.map((rule) => (
            <option key={rule.code} value={rule.code}>
              {rule.name} ({rule.code})
            </option>
          ))}
        </select>
      </div>

      <h2>Speed</h2>
      <div className="group">
        <div className="row">
          <input
            id="speed-range"
            aria-label="Speed"
            type="range"
            min={MIN_SPEED}
            max={MAX_SPEED}
            step={1}
            value={speed}
            onChange={(event) => handleSpeedChange(event.target.value)}
            disabled={!connected}
          />
          <span className="speed-val">{speed}</span>
        </div>
      </div>

      <h2>Border</h2>
      <div className="group">
        <select
          id="border-select"
          aria-label="Border"
          value={borderValue}
          onChange={(event) => handleBorderChange(event.target.value)}
          disabled={controlsDisabled}
        >
          {BORDER_OPTIONS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      </div>

      <h2>Field size</h2>
      <div className="group">
        <select
          id="size-select"
          aria-label="Field size"
          value={sizeValue}
          onChange={(event) => handleSizeChange(event.target.value)}
          disabled={controlsDisabled}
        >
          {sizeValues.map((size) => (
            <option key={size} value={`${size}`}>
              {size} × {size}
            </option>
          ))}
        </select>
      </div>

      <h2>Pattern</h2>
      <div className="group">
        <select
          id="pattern-select"
          aria-label="Pattern"
          value={patternValue}
          onChange={(event) => handlePatternChange(event.target.value)}
          disabled={controlsDisabled}
        >
          {PATTERN_CATALOG.map((pattern) => (
            <option key={pattern.key} value={pattern.key}>
              {pattern.name}
            </option>
          ))}
        </select>
      </div>

      <div className="status">
        <div>
          STATUS:{" "}
          <span className={connected ? "ok" : undefined}>{statusLabel}</span>
        </div>
        <div>PROTOCOL: WS /ws · full-grid state</div>
        {error ? <div className="status-error">ERROR: {error}</div> : null}
      </div>
    </aside>
  );
}

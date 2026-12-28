import { useMemo } from "react";

import { ControlPanel } from "./components/ControlPanel";
import { GameCanvas } from "./components/GameCanvas";
import { patternNameForKey, ruleNameForCode } from "./constants/simulation";
import { useSimulation } from "./hooks/useSimulation";

export default function App() {
  const simulation = useSimulation();
  const { state } = simulation;

  const population = useMemo(() => {
    if (!state) {
      return 0;
    }
    return state.cells.reduce<number>((total, cell) => total + cell, 0);
  }, [state]);

  return (
    <div className="app">
      <header className="titlebar">
        <div className="dots" aria-hidden="true">
          <span className="dot red" />
          <span className="dot yellow" />
          <span className="dot green" />
        </div>
        <span className="title">GAME OF LIFE — CONSOLE</span>
        <span className="tag">WS /ws · backend-computed</span>
      </header>

      <main className="main">
        <section className="field">
          <div className="field-header">
            <span className="stat">
              GEN <b>{state ? state.generation : "—"}</b>
            </span>
            <span className="stat">
              POP <b>{state ? population : "—"}</b>
            </span>
            <span className="stat">
              RULE <b>{state ? ruleNameForCode(state.rule) : "—"}</b>
            </span>
            <span className="stat">
              BORDER <b>{state ? state.border : "—"}</b>
            </span>
            <span className="stat">
              SIZE <b>{state ? `${state.width}×${state.height}` : "—"}</b>
            </span>
            <span className="stat">
              PATTERN <b>{state ? patternNameForKey(state.pattern) : "—"}</b>
            </span>
          </div>
          <GameCanvas state={state} />
        </section>

        <ControlPanel
          state={state}
          connectionStatus={simulation.connectionStatus}
          error={simulation.error}
          running={simulation.running}
          speed={simulation.speed}
          onToggleRunning={simulation.toggleRunning}
          onSpeedChange={simulation.setSpeed}
          onRuleChange={simulation.selectRule}
          onBorderChange={simulation.selectBorder}
          onSizeChange={simulation.selectSize}
          onPatternChange={simulation.selectPattern}
          onRefill={simulation.refill}
        />
      </main>
    </div>
  );
}

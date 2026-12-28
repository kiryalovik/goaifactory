import type { BorderMode, PatternOption, RuleOption } from "../types/messages";

export const RULE_CATALOG: RuleOption[] = [
  { name: "Conway's Life", code: "B3/S23" },
  { name: "HighLife", code: "B36/S23" },
  { name: "Day & Night", code: "B3678/S34678" },
  { name: "Seeds", code: "B2/S" },
  { name: "Life without Death", code: "B3/S012345678" },
  { name: "Replicator", code: "B1357/S1357" },
];

export const PATTERN_CATALOG: PatternOption[] = [
  { key: "random", name: "Random (~30%)" },
  { key: "glider", name: "Glider" },
  { key: "gosper", name: "Gosper Glider Gun" },
  { key: "pulsar", name: "Pulsar" },
  { key: "lwss", name: "Lightweight Spaceship" },
  { key: "pentadecathlon", name: "Pentadecathlon" },
  { key: "rpentomino", name: "R-pentomino" },
];

export const FIELD_SIZES = [20, 30, 40, 50, 60, 80, 100] as const;

export const BORDER_OPTIONS: Array<{ value: BorderMode; label: string }> = [
  { value: "toroid", label: "Toroid (wrap)" },
  { value: "death", label: "Death (edge)" },
];

export const DEFAULT_RULE_CODE = "B3/S23";
export const DEFAULT_BORDER: BorderMode = "toroid";
export const DEFAULT_PATTERN = "random";

export function ruleNameForCode(code: string): string {
  return RULE_CATALOG.find((rule) => rule.code === code)?.name ?? code;
}

export function patternNameForKey(key: string): string {
  return PATTERN_CATALOG.find((pattern) => pattern.key === key)?.name ?? key;
}

export type MicroNutrientStat = {
  consumed: number;
  target: number;
  unit: string;
};

export type MicroDayStat = {
  date: string;
  day: string;
  nutrients: Record<string, MicroNutrientStat>;
};

export type MicroTarget = {
  value: number;
  unit: string;
};

export type MicroStatsSummary = {
  from: string;
  to: string;
  targets: Record<string, MicroTarget>;
  daily: MicroDayStat[];
};

export type DailyAdvice = {
  day: string;
  body: string;
  lang: string;
  created_at: string;
};

export type AdviceResponse = {
  advice: DailyAdvice | null;
};

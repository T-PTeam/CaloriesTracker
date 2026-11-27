export type ActivityLevel = 'sedentary' | 'light' | 'moderate' | 'active' | 'very_active';

export type Sex = 'male' | 'female';

export type Goal = 'cut' | 'lean_bulk' | 'maintain' | 'aggressive_bulk';

export type DailyTargets = {
  calories: number;
  protein: number;
  fat: number;
  carbs: number;
  bmr: number;
  tdee: number;
};

export type MicroTarget = {
  value: number;
  unit: string;
};

export type UserProfile = {
  weight_kg: number | null;
  height_cm: number | null;
  age: number | null;
  sex: Sex | '';
  activity_level: ActivityLevel | '';
  goal: Goal | '';
  goal_weight_kg: number | null;
  body_fat_pct: number | null;
  training_days_per_week: number | null;
  reminders_enabled: boolean;
  micro_targets: Record<string, MicroTarget>;
  daily_targets: DailyTargets | null;
};

export type ProfileInput = {
  weight_kg: number;
  height_cm: number;
  age: number;
  sex: Sex;
  activity_level: ActivityLevel;
  goal: Goal;
  goal_weight_kg: number | null;
  body_fat_pct: number | null;
  training_days_per_week: number | null;
  reminders_enabled: boolean;
};

export const ACTIVITY_OPTIONS: { value: ActivityLevel; label: string }[] = [
  { value: 'sedentary', label: 'Сидячий спосіб життя' },
  { value: 'light', label: 'Легка активність (1–3 р/тиж)' },
  { value: 'moderate', label: 'Помірна активність (3–5 р/тиж)' },
  { value: 'active', label: 'Висока активність (6–7 р/тиж)' },
  { value: 'very_active', label: 'Дуже висока / фізична робота' },
];

export const SEX_OPTIONS: { value: Sex; label: string }[] = [
  { value: 'male', label: 'Чоловік' },
  { value: 'female', label: 'Жінка' },
];

export const GOAL_OPTIONS: Goal[] = ['cut', 'lean_bulk', 'maintain', 'aggressive_bulk'];

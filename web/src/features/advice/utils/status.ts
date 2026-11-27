import type { MicroDayStat, MicroNutrientStat } from './types';
import { NUTRIENT_ORDER } from './nutrients';

export type MicroStatus = 'low' | 'ok' | 'high' | 'empty';

export type NutrientGroup = 'vitamins' | 'minerals' | 'other';

export const VITAMIN_KEYS = new Set([
  'vitamin_a',
  'vitamin_c',
  'vitamin_d',
  'vitamin_e',
  'vitamin_k',
  'vitamin_b1',
  'vitamin_b2',
  'vitamin_b3',
  'vitamin_b6',
  'vitamin_b9',
  'vitamin_b12',
]);

export const MINERAL_KEYS = new Set([
  'iron',
  'calcium',
  'magnesium',
  'zinc',
  'potassium',
  'sodium',
  'selenium',
  'iodine',
  'copper',
]);

export function nutrientGroup(key: string): NutrientGroup {
  if (VITAMIN_KEYS.has(key)) return 'vitamins';
  if (MINERAL_KEYS.has(key)) return 'minerals';
  return 'other';
}

export function microStatus(stat: MicroNutrientStat): MicroStatus {
  if (stat.target <= 0) {
    return stat.consumed > 0 ? 'ok' : 'empty';
  }
  const ratio = stat.consumed / stat.target;
  if (ratio < 0.7) return 'low';
  if (ratio <= 1.25) return 'ok';
  return 'high';
}

export function microRatio(stat: MicroNutrientStat): number {
  if (stat.target <= 0) return stat.consumed > 0 ? 1 : 0;
  return Math.min(stat.consumed / stat.target, 1.5);
}

export function daySummary(day: MicroDayStat) {
  let low = 0;
  let ok = 0;
  let high = 0;
  for (const key of NUTRIENT_ORDER) {
    const stat = day.nutrients[key];
    if (!stat) continue;
    const status = microStatus(stat);
    if (status === 'low') low += 1;
    else if (status === 'ok') ok += 1;
    else if (status === 'high') high += 1;
  }
  return { low, ok, high };
}

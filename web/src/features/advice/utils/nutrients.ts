import type { Locale } from '../../../i18n/messages';

export const NUTRIENT_ORDER = [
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
  'iron',
  'calcium',
  'magnesium',
  'zinc',
  'potassium',
  'sodium',
  'selenium',
  'iodine',
  'copper',
  'omega3',
  'fiber',
] as const;

type NutrientKey = (typeof NUTRIENT_ORDER)[number];

const shortLabels: Record<Locale, Record<NutrientKey, string>> = {
  uk: {
    vitamin_a: 'A',
    vitamin_c: 'C',
    vitamin_d: 'D',
    vitamin_e: 'E',
    vitamin_k: 'K',
    vitamin_b1: 'B1',
    vitamin_b2: 'B2',
    vitamin_b3: 'B3',
    vitamin_b6: 'B6',
    vitamin_b9: 'B9',
    vitamin_b12: 'B12',
    iron: 'Fe',
    calcium: 'Ca',
    magnesium: 'Mg',
    zinc: 'Zn',
    potassium: 'K+',
    sodium: 'Na',
    selenium: 'Se',
    iodine: 'I',
    copper: 'Cu',
    omega3: 'Ω-3',
    fiber: 'Клітк.',
  },
  en: {
    vitamin_a: 'A',
    vitamin_c: 'C',
    vitamin_d: 'D',
    vitamin_e: 'E',
    vitamin_k: 'K',
    vitamin_b1: 'B1',
    vitamin_b2: 'B2',
    vitamin_b3: 'B3',
    vitamin_b6: 'B6',
    vitamin_b9: 'B9',
    vitamin_b12: 'B12',
    iron: 'Fe',
    calcium: 'Ca',
    magnesium: 'Mg',
    zinc: 'Zn',
    potassium: 'K+',
    sodium: 'Na',
    selenium: 'Se',
    iodine: 'I',
    copper: 'Cu',
    omega3: 'Ω-3',
    fiber: 'Fiber',
  },
};

const fullLabels: Record<Locale, Record<NutrientKey, string>> = {
  uk: {
    vitamin_a: 'Вітамін A',
    vitamin_c: 'Вітамін C',
    vitamin_d: 'Вітамін D',
    vitamin_e: 'Вітамін E',
    vitamin_k: 'Вітамін K',
    vitamin_b1: 'Вітамін B1',
    vitamin_b2: 'Вітамін B2',
    vitamin_b3: 'Вітамін B3',
    vitamin_b6: 'Вітамін B6',
    vitamin_b9: 'Фолат (B9)',
    vitamin_b12: 'Вітамін B12',
    iron: 'Залізо',
    calcium: 'Кальцій',
    magnesium: 'Магній',
    zinc: 'Цинк',
    potassium: 'Калій',
    sodium: 'Натрій',
    selenium: 'Селен',
    iodine: 'Йод',
    copper: 'Мідь',
    omega3: 'Омега-3',
    fiber: 'Клітковина',
  },
  en: {
    vitamin_a: 'Vitamin A',
    vitamin_c: 'Vitamin C',
    vitamin_d: 'Vitamin D',
    vitamin_e: 'Vitamin E',
    vitamin_k: 'Vitamin K',
    vitamin_b1: 'Vitamin B1',
    vitamin_b2: 'Vitamin B2',
    vitamin_b3: 'Vitamin B3',
    vitamin_b6: 'Vitamin B6',
    vitamin_b9: 'Folate (B9)',
    vitamin_b12: 'Vitamin B12',
    iron: 'Iron',
    calcium: 'Calcium',
    magnesium: 'Magnesium',
    zinc: 'Zinc',
    potassium: 'Potassium',
    sodium: 'Sodium',
    selenium: 'Selenium',
    iodine: 'Iodine',
    copper: 'Copper',
    omega3: 'Omega-3',
    fiber: 'Fiber',
  },
};

export function nutrientLabel(key: string, locale: Locale): string {
  const dict = shortLabels[locale];
  if (key in dict) {
    return dict[key as NutrientKey];
  }
  return key;
}

export function nutrientLabelFull(key: string, locale: Locale): string {
  const dict = fullLabels[locale];
  if (key in dict) {
    return dict[key as NutrientKey];
  }
  return key;
}

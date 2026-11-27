export type BodyMeasurement = {
  id: number;
  user_id: number;
  recorded_at: string;
  weight_kg?: number;
  body_fat_pct?: number;
  muscle_mass_kg?: number;
  water_pct?: number;
  bmi?: number;
  source: 'manual' | 'google_fit' | 'apple_health';
  external_id: string;
  created_at: string;
};

export type HealthProviderStatus = {
  configured: boolean;
  connected: boolean;
  connected_at?: string;
  last_sync_at?: string;
  webhook_url?: string;
  webhook_token?: string;
};

export type BodyStatus = {
  google_fit: HealthProviderStatus;
  apple_health: HealthProviderStatus;
};

export type BodyMeasurementInput = {
  recorded_at?: string;
  weight_kg?: number;
  body_fat_pct?: number;
  muscle_mass_kg?: number;
  water_pct?: number;
  bmi?: number;
};

import { useEffect, useState, type FormEvent } from 'react';
import { useI18n } from '../../../i18n/I18nProvider';
import {
  ActionRow,
  FormField,
  FormInput,
  FormPanel,
  FormSelect,
  SmallButton,
  StatusText,
} from '../../analytics/styled-components/analytics.styles';
import { fetchProfile, updateProfile } from '../apiService/profileApi';
import { ProfileFieldsGrid } from '../styled-components/profile.styles';
import {
  ACTIVITY_OPTIONS,
  GOAL_OPTIONS,
  SEX_OPTIONS,
  type ActivityLevel,
  type Goal,
  type DailyTargets,
  type Sex,
} from '../utils/types';

type ProfileFormProps = {
  onUnauthorized: () => void;
  onTargetsChange?: (targets: DailyTargets | null) => void;
};

const SEX_LABEL_KEYS: Record<Sex, 'sexMale' | 'sexFemale'> = {
  male: 'sexMale',
  female: 'sexFemale',
};

const ACTIVITY_LABEL_KEYS: Record<
  ActivityLevel,
  'actSedentary' | 'actLight' | 'actModerate' | 'actActive' | 'actVeryActive'
> = {
  sedentary: 'actSedentary',
  light: 'actLight',
  moderate: 'actModerate',
  active: 'actActive',
  very_active: 'actVeryActive',
};

const GOAL_LABEL_KEYS: Record<
  Goal,
  'goalCut' | 'goalLeanBulk' | 'goalMaintain' | 'goalAggressiveBulk'
> = {
  cut: 'goalCut',
  lean_bulk: 'goalLeanBulk',
  maintain: 'goalMaintain',
  aggressive_bulk: 'goalAggressiveBulk',
};

export function ProfileForm({ onUnauthorized, onTargetsChange }: ProfileFormProps) {
  const { t } = useI18n();
  const [weight, setWeight] = useState('');
  const [height, setHeight] = useState('');
  const [age, setAge] = useState('');
  const [sex, setSex] = useState<Sex | ''>('');
  const [activity, setActivity] = useState<ActivityLevel | ''>('');
  const [goal, setGoal] = useState<Goal>('maintain');
  const [goalWeight, setGoalWeight] = useState('');
  const [bodyFat, setBodyFat] = useState('');
  const [trainingDays, setTrainingDays] = useState('');
  const [reminders, setReminders] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      try {
        const data = await fetchProfile();
        if (cancelled) {
          return;
        }
        onTargetsChange?.(data.daily_targets);
        setWeight(data.weight_kg != null ? String(data.weight_kg) : '');
        setHeight(data.height_cm != null ? String(data.height_cm) : '');
        setAge(data.age != null ? String(data.age) : '');
        setSex(data.sex || '');
        setActivity(data.activity_level || '');
        setGoal(data.goal || 'maintain');
        setGoalWeight(data.goal_weight_kg != null ? String(data.goal_weight_kg) : '');
        setBodyFat(data.body_fat_pct != null ? String(data.body_fat_pct) : '');
        setTrainingDays(
          data.training_days_per_week != null ? String(data.training_days_per_week) : '',
        );
        setReminders(data.reminders_enabled !== false);
      } catch (err) {
        if (cancelled) {
          return;
        }
        const message = err instanceof Error ? err.message : t('profileLoadFailed');
        setError(message);
        if (message.includes('unauthorized')) {
          onUnauthorized();
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [onUnauthorized, onTargetsChange, t]);

  async function handleSubmit(event: FormEvent) {
    event.preventDefault();
    setError(null);

    const weightKg = Number(weight);
    const heightCm = Number(height);
    const ageValue = Number(age);

    if (!sex || !activity) {
      setError(t('needSexActivity'));
      return;
    }
    if (!Number.isFinite(weightKg) || !Number.isFinite(heightCm) || !Number.isFinite(ageValue)) {
      setError(t('checkMetrics'));
      return;
    }

    const goalWeightKg = goalWeight.trim() === '' ? null : Number(goalWeight);
    const bodyFatPct = bodyFat.trim() === '' ? null : Number(bodyFat);
    const trainingDaysValue = trainingDays.trim() === '' ? null : Number(trainingDays);
    if (goalWeightKg != null && !Number.isFinite(goalWeightKg)) {
      setError(t('checkMetrics'));
      return;
    }
    if (bodyFatPct != null && !Number.isFinite(bodyFatPct)) {
      setError(t('checkMetrics'));
      return;
    }
    if (trainingDaysValue != null && !Number.isFinite(trainingDaysValue)) {
      setError(t('checkMetrics'));
      return;
    }

    setSaving(true);
    try {
      const updated = await updateProfile({
        weight_kg: weightKg,
        height_cm: heightCm,
        age: Math.round(ageValue),
        sex,
        activity_level: activity,
        goal,
        goal_weight_kg: goalWeightKg,
        body_fat_pct: bodyFatPct,
        training_days_per_week: trainingDaysValue == null ? null : Math.round(trainingDaysValue),
        reminders_enabled: reminders,
      });
      onTargetsChange?.(updated.daily_targets);
    } catch (err) {
      const message = err instanceof Error ? err.message : t('profileSaveFailed');
      setError(message);
      if (message.includes('unauthorized')) {
        onUnauthorized();
      }
    } finally {
      setSaving(false);
    }
  }

  if (loading) {
    return <StatusText>{t('profileLoading')}</StatusText>;
  }

  return (
    <>
      <FormPanel as="form" onSubmit={handleSubmit}>
        <ProfileFieldsGrid>
          <FormField>
            {t('weightKg')}
            <FormInput
              type="number"
              min={1}
              max={499}
              step="0.1"
              value={weight}
              onChange={(e) => setWeight(e.target.value)}
              required
            />
          </FormField>
          <FormField>
            {t('heightCm')}
            <FormInput
              type="number"
              min={1}
              max={299}
              step="0.1"
              value={height}
              onChange={(e) => setHeight(e.target.value)}
              required
            />
          </FormField>
          <FormField>
            {t('age')}
            <FormInput
              type="number"
              min={10}
              max={120}
              step="1"
              value={age}
              onChange={(e) => setAge(e.target.value)}
              required
            />
          </FormField>
          <FormField>
            {t('sex')}
            <FormSelect value={sex} onChange={(e) => setSex(e.target.value as Sex | '')} required>
              <option value="">{t('choose')}</option>
              {SEX_OPTIONS.map((option) => (
                <option key={option.value} value={option.value}>
                  {t(SEX_LABEL_KEYS[option.value])}
                </option>
              ))}
            </FormSelect>
          </FormField>
          <FormField>
            {t('activity')}
            <FormSelect
              value={activity}
              onChange={(e) => setActivity(e.target.value as ActivityLevel | '')}
              required
            >
              <option value="">{t('choose')}</option>
              {ACTIVITY_OPTIONS.map((option) => (
                <option key={option.value} value={option.value}>
                  {t(ACTIVITY_LABEL_KEYS[option.value])}
                </option>
              ))}
            </FormSelect>
          </FormField>
          <FormField>
            {t('goalPlan')}
            <FormSelect value={goal} onChange={(e) => setGoal(e.target.value as Goal)} required>
              {GOAL_OPTIONS.map((option) => (
                <option key={option} value={option}>
                  {t(GOAL_LABEL_KEYS[option])}
                </option>
              ))}
            </FormSelect>
          </FormField>
          <FormField>
            {t('goalWeightKg')}
            <FormInput
              type="number"
              min={1}
              max={499}
              step="0.1"
              value={goalWeight}
              onChange={(e) => setGoalWeight(e.target.value)}
            />
          </FormField>
          <FormField>
            {t('bodyFatPct')}
            <FormInput
              type="number"
              min={1}
              max={69}
              step="0.1"
              value={bodyFat}
              onChange={(e) => setBodyFat(e.target.value)}
            />
          </FormField>
          <FormField>
            {t('trainingDays')}
            <FormInput
              type="number"
              min={0}
              max={7}
              step="1"
              value={trainingDays}
              onChange={(e) => setTrainingDays(e.target.value)}
            />
          </FormField>
          <FormField>
            {t('remindersEnabled')}
            <FormSelect
              value={reminders ? 'on' : 'off'}
              onChange={(e) => setReminders(e.target.value === 'on')}
            >
              <option value="on">{t('remindersOn')}</option>
              <option value="off">{t('remindersOff')}</option>
            </FormSelect>
          </FormField>
        </ProfileFieldsGrid>
        {error ? <StatusText $error>{error}</StatusText> : null}
        <ActionRow>
          <SmallButton type="submit" disabled={saving}>
            {saving ? t('saving') : t('calculateNorm')}
          </SmallButton>
        </ActionRow>
      </FormPanel>
    </>
  );
}

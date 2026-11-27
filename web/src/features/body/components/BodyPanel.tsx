import { useCallback, useEffect, useMemo, useState } from 'react';
import { StatusText } from '../../analytics/styled-components/analytics.styles';
import { useI18n } from '../../../i18n/I18nProvider';
import type { TranslationKey } from '../../../i18n/messages';
import {
  createBodyMeasurement,
  deleteBodyMeasurement,
  disconnectAppleHealth,
  disconnectGoogleFit,
  enableAppleHealth,
  fetchBodyMeasurements,
  fetchBodyStatus,
  getGoogleConnectUrl,
  syncGoogleFit,
} from '../apiService/bodyApi';
import {
  ActionRow,
  Badge,
  BodyGrid,
  CodeBlock,
  DangerButton,
  Field,
  FormGrid,
  Input,
  List,
  ListItem,
  PrimaryButton,
  ProviderCard,
  ProviderMeta,
  ProviderRow,
  ProviderTitle,
  SecondaryButton,
} from '../styled-components/body.styles';
import type { BodyMeasurement, BodyStatus } from '../utils/types';
import { BodyChart } from './BodyChart';

type BodyPanelProps = {
  from: string;
  to: string;
  onUnauthorized: () => void;
};

function sourceLabel(
  source: BodyMeasurement['source'],
  t: (key: TranslationKey) => string,
): string {
  if (source === 'google_fit') {
    return t('bodySrcGoogle');
  }
  if (source === 'apple_health') {
    return t('bodySrcApple');
  }
  return t('bodySrcManual');
}

export function BodyPanel({ from, to, onUnauthorized }: BodyPanelProps) {
  const { t } = useI18n();
  const [status, setStatus] = useState<BodyStatus | null>(null);
  const [measurements, setMeasurements] = useState<BodyMeasurement[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [weight, setWeight] = useState('');
  const [fat, setFat] = useState('');
  const [recordedAt, setRecordedAt] = useState(() => new Date().toISOString().slice(0, 16));

  const load = useCallback(async () => {
    setError(null);
    try {
      const fromISO = `${from}T00:00:00.000Z`;
      const toDate = new Date(`${to}T00:00:00.000Z`);
      toDate.setUTCDate(toDate.getUTCDate() + 1);
      const [nextStatus, nextMeasurements] = await Promise.all([
        fetchBodyStatus(),
        fetchBodyMeasurements(fromISO, toDate.toISOString()),
      ]);
      setStatus(nextStatus);
      setMeasurements(nextMeasurements);
    } catch (err) {
      const message = err instanceof Error ? err.message : t('bodyLoadFailed');
      setError(message);
      if (message.includes('unauthorized')) {
        onUnauthorized();
      }
    }
  }, [from, to, onUnauthorized, t]);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const health = params.get('health');
    if (!health) {
      return;
    }
    if (health === 'google_connected') {
      setNotice(t('bodyGoogleConnected'));
    } else if (health === 'google_error') {
      setError(t('bodyGoogleFailed'));
    }
    params.delete('health');
    const next = `${window.location.pathname}${params.toString() ? `?${params}` : ''}${window.location.hash}`;
    window.history.replaceState({}, '', next);
  }, [t]);

  const appleShortcutHint = useMemo(() => {
    if (!status?.apple_health.webhook_url || !status.apple_health.webhook_token) {
      return '';
    }
    return JSON.stringify(
      {
        url: status.apple_health.webhook_url,
        method: 'POST',
        headers: {
          Authorization: `Bearer ${status.apple_health.webhook_token}`,
          'Content-Type': 'application/json',
        },
        body: {
          weight_kg: 74.5,
          body_fat_pct: 18.2,
          recorded_at: '2026-10-29T07:00:00Z',
        },
      },
      null,
      2,
    );
  }, [status]);

  async function run(action: () => Promise<void>) {
    setBusy(true);
    setError(null);
    setNotice(null);
    try {
      await action();
      await load();
    } catch (err) {
      const message = err instanceof Error ? err.message : t('operationFailed');
      setError(message);
      if (message.includes('unauthorized')) {
        onUnauthorized();
      }
    } finally {
      setBusy(false);
    }
  }

  return (
    <BodyGrid>
      <ProviderRow>
        <ProviderCard>
          <ProviderTitle>{t('bodyGoogleTitle')}</ProviderTitle>
          <ProviderMeta>{t('bodyGoogleLead')}</ProviderMeta>
          <Badge $ok={Boolean(status?.google_fit.connected)}>
            {status?.google_fit.connected ? t('bodyConnected') : t('bodyNotConnected')}
          </Badge>
          <ActionRow>
            {!status?.google_fit.connected ? (
              <PrimaryButton
                type="button"
                disabled={busy || !status?.google_fit.configured}
                onClick={() =>
                  void run(async () => {
                    const url = await getGoogleConnectUrl();
                    window.location.href = url;
                  })
                }
              >
                {t('bodyConnectGoogle')}
              </PrimaryButton>
            ) : (
              <>
                <PrimaryButton
                  type="button"
                  disabled={busy}
                  onClick={() =>
                    void run(async () => {
                      const imported = await syncGoogleFit();
                      setNotice(t('bodySynced').replace('{count}', String(imported)));
                    })
                  }
                >
                  {t('bodySyncNow')}
                </PrimaryButton>
                <DangerButton
                  type="button"
                  disabled={busy}
                  onClick={() =>
                    void run(async () => {
                      await disconnectGoogleFit();
                      setNotice(t('bodyDisconnected'));
                    })
                  }
                >
                  {t('bodyDisconnect')}
                </DangerButton>
              </>
            )}
          </ActionRow>
          {!status?.google_fit.configured ? (
            <ProviderMeta>{t('bodyGoogleNotConfigured')}</ProviderMeta>
          ) : null}
        </ProviderCard>

        <ProviderCard>
          <ProviderTitle>{t('bodyAppleTitle')}</ProviderTitle>
          <ProviderMeta>{t('bodyAppleLead')}</ProviderMeta>
          <Badge $ok={Boolean(status?.apple_health.connected)}>
            {status?.apple_health.connected ? t('bodyConnected') : t('bodyNotConnected')}
          </Badge>
          <ActionRow>
            {!status?.apple_health.connected ? (
              <PrimaryButton
                type="button"
                disabled={busy}
                onClick={() =>
                  void run(async () => {
                    await enableAppleHealth();
                    setNotice(t('bodyAppleEnabled'));
                  })
                }
              >
                {t('bodyEnableApple')}
              </PrimaryButton>
            ) : (
              <DangerButton
                type="button"
                disabled={busy}
                onClick={() =>
                  void run(async () => {
                    await disconnectAppleHealth();
                    setNotice(t('bodyDisconnected'));
                  })
                }
              >
                {t('bodyDisconnect')}
              </DangerButton>
            )}
          </ActionRow>
          {status?.apple_health.connected ? (
            <>
              <ProviderMeta>{t('bodyAppleShortcut')}</ProviderMeta>
              <CodeBlock>{appleShortcutHint}</CodeBlock>
            </>
          ) : null}
        </ProviderCard>
      </ProviderRow>

      <FormGrid
        onSubmit={(event) => {
          event.preventDefault();
          void run(async () => {
            const weightKg = weight.trim() ? Number(weight) : undefined;
            const bodyFatPct = fat.trim() ? Number(fat) : undefined;
            if (weightKg === undefined && bodyFatPct === undefined) {
              throw new Error(t('bodyNeedValue'));
            }
            await createBodyMeasurement({
              recorded_at: new Date(recordedAt).toISOString(),
              weight_kg: weightKg,
              body_fat_pct: bodyFatPct,
            });
            setWeight('');
            setFat('');
            setNotice(t('bodySaved'));
          });
        }}
      >
        <Field>
          {t('dateTime')}
          <Input
            type="datetime-local"
            value={recordedAt}
            onChange={(event) => setRecordedAt(event.target.value)}
          />
        </Field>
        <Field>
          {t('weightKg')}
          <Input
            type="number"
            step="0.1"
            min="1"
            value={weight}
            onChange={(event) => setWeight(event.target.value)}
          />
        </Field>
        <Field>
          {t('bodyFatPct')}
          <Input
            type="number"
            step="0.1"
            min="1"
            max="69"
            value={fat}
            onChange={(event) => setFat(event.target.value)}
          />
        </Field>
        <PrimaryButton type="submit" disabled={busy}>
          {t('bodyAddManual')}
        </PrimaryButton>
      </FormGrid>

      {error ? <StatusText $error>{error}</StatusText> : null}
      {notice ? <StatusText>{notice}</StatusText> : null}

      {measurements.length > 0 ? (
        <>
          <BodyChart
            measurements={measurements}
            weightLabel={t('weightKg')}
            fatLabel={t('bodyFatPct')}
          />
          <List>
            {[...measurements].reverse().map((item) => (
              <ListItem key={item.id}>
                <span>
                  {item.recorded_at.slice(0, 16).replace('T', ' ')} · {sourceLabel(item.source, t)}
                  {item.weight_kg != null ? ` · ${item.weight_kg} kg` : ''}
                  {item.body_fat_pct != null ? ` · ${item.body_fat_pct}%` : ''}
                </span>
                <SecondaryButton
                  type="button"
                  disabled={busy}
                  onClick={() =>
                    void run(async () => {
                      await deleteBodyMeasurement(item.id);
                    })
                  }
                >
                  {t('delete')}
                </SecondaryButton>
              </ListItem>
            ))}
          </List>
        </>
      ) : (
        <ProviderMeta>{t('bodyEmpty')}</ProviderMeta>
      )}
    </BodyGrid>
  );
}

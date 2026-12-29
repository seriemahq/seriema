import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type General } from '../api'
import { languages } from '../i18n'
import { ErrorText, Field } from './Field'
import { Select } from './Select'

const zones = Intl.supportedValuesOf('timeZone')

export function GeneralSettings() {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [general, setGeneral] = useState<General>()
  const [saved, setSaved] = useState(false)
  const [version, setVersion] = useState('')
  useEffect(() => {
    void run(async () => {
      setGeneral(await api<General>('GET', '/settings'))
      setVersion((await api<{ version: string }>('GET', '/status')).version)
    })
  }, [])
  if (!general) return <ErrorText code={error} />

  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setSaved(false)
    const form = Object.fromEntries(new FormData(e.currentTarget))
    const limits = Object.fromEntries(Object.keys(general!.limits).map((k) => [k, Number(form[`limit.${k}`])]))
    const body = { ...form, limits, autoCloseDays: Number(form.autoCloseDays), cleanupDays: Number(form.cleanupDays) }
    setSaved(await run(() => api('PUT', '/settings', body)))
  }
  return (
    <section className="settings">
      <form onSubmit={(e) => void save(e)}>
        <Field label={t('settings.organization')} name="organization" defaultValue={general.organization} />
        <Field label={t('settings.publicUrl')} hint={t('settings.publicUrlHint')} name="publicUrl" type="url"
          required={false} defaultValue={general.publicUrl} />
        <Select label={t('field.language')} name="language" defaultValue={general.language}
          options={languages.map((l) => ({ value: l.code, label: l.name }))} />
        <Select label={t('field.timezone')} name="timezone" defaultValue={general.timezone}
          options={[...new Set(['UTC', general.timezone, ...zones])].map((z) => ({ value: z, label: z }))} />
        <Select label={t('settings.emailProvider')} name="emailProvider" defaultValue={general.emailProvider}
          options={[{ value: '', label: t('settings.automatic') }, { value: 'smtp', label: 'SMTP' }, { value: 'resend', label: 'Resend' }]} />
        <Field label={t('settings.autoClose')} hint={t('settings.autoCloseHint')} name="autoCloseDays" type="number"
          min={0} max={3650} defaultValue={general.autoCloseDays} />
        <Field label={t('settings.cleanup')} hint={t('settings.cleanupHint')} name="cleanupDays" type="number"
          min={0} max={3650} defaultValue={general.cleanupDays} />
        <Field label={t('settings.requiredLabels')} hint={t('settings.requiredLabelsHint')} name="requiredLabels"
          required={false} placeholder="env, tier" defaultValue={general.requiredLabels} />
        <details>
          <summary>{t('settings.limits')}</summary>
          {Object.entries(general.limits).sort().map(([k, v]) => (
            <Field key={k} label={t(`limits.${k}`)} name={`limit.${k}`} type="number" min={1} max={100000} defaultValue={v} />
          ))}
        </details>
        <p className="hint">{t('settings.version', { version })}</p>
        <ErrorText code={error} />
        {saved && <p role="status">{t('profile.saved')}</p>}
        <button>{t('action.save')}</button>
      </form>
    </section>
  )
}

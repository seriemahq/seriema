import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { Icon } from '../components/Icon'
import { useOverview, type SetupStep } from '../useOverview'

/** Where each step is done, and where one of the things it lists is fixed. */
const places: Record<string, { to: string; item?: (id: string) => string }> = {
  publicUrl: { to: '/settings' },
  providers: { to: '/settings/providers' },
  people: { to: '/people' },
  teams: { to: '/teams' },
  members: { to: '/teams', item: (id) => `/teams/${id}` },
  schedules: { to: '/teams', item: (id) => `/teams/${id}/schedules` },
  services: { to: '/settings/integrations' },
  keys: { to: '/settings/integrations' },
  policies: { to: '/settings/integrations', item: () => '/settings/integrations' },
  contacts: { to: '/profile' },
}

export function Overview() {
  const { t } = useTranslation()
  const steps = useOverview(true)
  if (!steps) return null
  const required = steps.filter((s) => !s.optional)
  const done = required.filter((s) => s.done).length
  return (
    <>
      <header className="page-head">
        <h1>{t('overview.title')}</h1>
      </header>
      <section className="checklist">
        <p>{done === required.length ? t('overview.ready') : t('overview.progress', { done, total: required.length })}</p>
        <progress value={done} max={required.length} aria-label={t('overview.title')} />
        <ul>
          {steps.map((s) => <Step key={s.key} step={s} />)}
        </ul>
      </section>
    </>
  )
}

function Step({ step }: { step: SetupStep }) {
  const { t } = useTranslation()
  const { to, item } = places[step.key]
  return (
    <li className={step.done ? 'done' : undefined} aria-label={t(`overview.${step.key}`)}>
      <span className="box" role="checkbox" aria-checked={step.done} aria-readonly="true" aria-label={t(`overview.${step.key}`)}>
        {step.done && <Icon name="check" />}
      </span>
      <div>
        <h2>
          {t(`overview.${step.key}`)}
          {step.optional && <span className="tag">{t('overview.optional')}</span>}
        </h2>
        {!step.done && (
          <>
            <p>{t(`overview.${step.key}_why`)}</p>
            {step.missing.length > 0 && (
              <p className="missing">
                {t('overview.missing')}{' '}
                {step.missing.map((m, i) => (
                  <span key={m.id}>{i > 0 && ', '}{item ? <Link to={item(m.id)}>{m.name}</Link> : m.name}</span>
                ))}
              </p>
            )}
          </>
        )}
      </div>
      {!step.done && <Link className="go" to={to} aria-label={`${t('overview.go')}: ${t(`overview.${step.key}`)}`}>{t('overview.go')}</Link>}
    </li>
  )
}

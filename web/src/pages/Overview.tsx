import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import type { User } from '../api'
import { AlertReport } from '../components/AlertReport'
import { Icon } from '../components/Icon'
import { OnCallNow } from '../components/OnCallNow'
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

export function Overview({ me }: { me: User }) {
  const { t } = useTranslation()
  const steps = useOverview(me.role === 'admin')
  return (
    <>
      <header className="page-head">
        <h1>{t('overview.title')}</h1>
      </header>
      <div className="overview">
        <AlertReport />
        <div className="aside">
          <OnCallNow me={me} />
          {steps && <Setup steps={steps} />}
        </div>
      </div>
    </>
  )
}

/** What is missing stays in sight; what is done folds away. */
function Setup({ steps }: { steps: SetupStep[] }) {
  const { t } = useTranslation()
  const required = steps.filter((s) => !s.optional)
  const done = required.filter((s) => s.done).length
  const pending = steps.filter((s) => !s.done)
  const complete = steps.filter((s) => s.done)
  return (
    <section className="checklist dash-card" aria-labelledby="setup">
      <div className="section-head">
        <h2 id="setup">{t('overview.setup')}</h2>
        <span>{t('overview.progress', { done, total: required.length })}</span>
      </div>
      <progress value={done} max={required.length} aria-label={t('overview.setup')} />
      {done === required.length && <p className="ready">{t('overview.ready')}</p>}
      {pending.length > 0 && <ul>{pending.map((s) => <Step key={s.key} step={s} />)}</ul>}
      {complete.length > 0 && (
        <details>
          <summary>{t('overview.completed', { count: complete.length })}</summary>
          <ul>{complete.map((s) => <Step key={s.key} step={s} />)}</ul>
        </details>
      )}
    </section>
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
        <h3>
          {t(`overview.${step.key}`)}
          {step.optional && <span className="tag">{t('overview.optional')}</span>}
        </h3>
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
            <Link className="go" to={to} aria-label={`${t('overview.go')}: ${t(`overview.${step.key}`)}`}>{t('overview.go')} →</Link>
          </>
        )}
      </div>
    </li>
  )
}

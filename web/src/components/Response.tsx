import { useTranslation } from 'react-i18next'
import type { Alert } from '../api'
import { alertLinks, type AlertLink } from '../links'
import { Icon } from './Icon'

/** How to fix it and where to look: always on screen, even to say that nothing was sent. */
export function Response({ alert }: { alert: Alert }) {
  const { t } = useTranslation()
  const { playbook, graph } = alertLinks(alert)
  return (
    <div className="response">
      <Links title={t('alerts.playbook')} icon="book" links={playbook} empty={t('alerts.noPlaybook')} />
      <Links title={t('alerts.graphs')} icon="chart" links={graph} empty={t('alerts.noGraphs')} />
    </div>
  )
}

function Links({ title, icon, links, empty }: { title: string; icon: 'book' | 'chart'; links: AlertLink[]; empty: string }) {
  const { t } = useTranslation()
  const name = (l: AlertLink) => (l.label === 'source' ? t('alerts.source') : new URL(l.url).host)
  return (
    <section className={`dash-card ${links.length ? 'has' : 'missing'}`} aria-label={title}>
      <h2><Icon name={icon} />{title}</h2>
      {links.length === 0 && <p className="none">{empty}</p>}
      {links.map((l) => (
        <a key={l.url} href={l.url} target="_blank" rel="noreferrer noopener" title={l.url}>
          <span>{name(l)} ↗</span><small>{l.url}</small>
        </a>
      ))}
    </section>
  )
}

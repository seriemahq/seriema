import { useTranslation } from 'react-i18next'
import { Navigate, NavLink, useParams } from 'react-router-dom'
import type { User } from '../api'
import { GeneralSettings } from '../components/GeneralSettings'
import { Icon } from '../components/Icon'
import { Integrations } from '../components/Integrations'
import { Providers } from '../components/Providers'

export function Settings({ me }: { me: User }) {
  const { t } = useTranslation()
  const { tab } = useParams()
  if (me.role !== 'admin') return <Navigate to="/on-call" replace />
  if (tab && tab !== 'providers' && tab !== 'integrations') return <Navigate to="/settings" replace />
  return (
    <>
      <header className="team-head">
        <h1>{t('nav.settings')}</h1>
        <nav className="tabs" aria-label={t('nav.settings')}>
          <NavLink to="/settings" end><Icon name="settings" />{t('settings.general')}</NavLink>
          <NavLink to="/settings/providers"><Icon name="send" />{t('settings.providers')}</NavLink>
          <NavLink to="/settings/integrations"><Icon name="key" />{t('settings.integrations')}</NavLink>
        </nav>
      </header>
      {tab === 'integrations' ? <Integrations /> : tab === 'providers' ? <Providers /> : <GeneralSettings />}
    </>
  )
}

import { useTranslation } from 'react-i18next'
import { Navigate, NavLink, useParams } from 'react-router-dom'
import type { User } from '../api'
import { Access } from '../components/Access'
import { Messages } from '../components/Messages'
import { GeneralSettings } from '../components/GeneralSettings'
import { Icon } from '../components/Icon'
import { Integrations } from '../components/Integrations'
import { Providers } from '../components/Providers'

export function Settings({ me }: { me: User }) {
  const { t } = useTranslation()
  const { tab } = useParams()
  if (me.role !== 'admin') return <Navigate to="/on-call" replace />
  const pages = { providers: <Providers />, integrations: <Integrations />, access: <Access />, messages: <Messages /> }
  if (tab && !(tab in pages)) return <Navigate to="/settings" replace />
  return (
    <>
      <header className="team-head">
        <h1>{t('nav.settings')}</h1>
        <nav className="tabs" aria-label={t('nav.settings')}>
          <NavLink to="/settings" end><Icon name="settings" />{t('settings.general')}</NavLink>
          <NavLink to="/settings/providers"><Icon name="send" />{t('settings.providers')}</NavLink>
          <NavLink to="/settings/integrations"><Icon name="key" />{t('settings.integrations')}</NavLink>
          <NavLink to="/settings/access"><Icon name="people" />{t('settings.access')}</NavLink>
          <NavLink to="/settings/messages"><Icon name="oncall" />{t('settings.messages')}</NavLink>
        </nav>
      </header>
      {tab ? pages[tab as keyof typeof pages] : <GeneralSettings />}
    </>
  )
}

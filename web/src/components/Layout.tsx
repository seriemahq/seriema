import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { NavLink } from 'react-router-dom'
import type { User } from '../api'
import { useOverview } from '../useOverview'
import { ContactWarning } from './ContactWarning'
import { Icon } from './Icon'
import { Person } from './Person'
import { QuickSettings } from './QuickSettings'

export function Brand() {
  return <div className="brand"><img src="/favicon.svg" alt="" />Seriema</div>
}

export function Layout({ me, children, onLogout, onUser }: {
  me: User; children: ReactNode; onLogout: () => void; onUser: (u: User) => void
}) {
  const { t } = useTranslation()
  const pending = useOverview(me.role === 'admin')?.filter((s) => !s.done && !s.optional).length
  return (
    <div className="shell">
      <header className="rail">
        <Brand />
        <nav aria-label={t('nav.main')}>
          <NavLink to="/overview">
            <Icon name="checklist" />{t('nav.overview')}
            {!!pending && <span className="badge" aria-label={t('overview.pending', { count: pending })}>{pending}</span>}
          </NavLink>
          <NavLink to="/on-call"><Icon name="oncall" />{t('nav.oncall')}</NavLink>
          <NavLink to="/alerts"><Icon name="alert" />{t('nav.alerts')}</NavLink>
          <NavLink to="/teams"><Icon name="teams" />{t('nav.teams')}</NavLink>
          <NavLink to="/people"><Icon name="people" />{t('nav.people')}</NavLink>
          {me.role === 'admin' && <NavLink to="/settings"><Icon name="settings" />{t('nav.settings')}</NavLink>}
        </nav>
        <div className="rail-foot">
          <QuickSettings me={me} onUser={onUser} />
          <div className="account">
            <NavLink to="/profile" aria-label={t('nav.profile')} title={t('nav.profile')}>
              <Person name={me.name} email={t(`role.${me.role}`)} />
            </NavLink>
            <button className="icon-button" onClick={onLogout} aria-label={t('nav.logout')} title={t('nav.logout')}>
              <Icon name="logout" />
            </button>
          </div>
        </div>
      </header>
      <main className="page"><ContactWarning />{children}</main>
    </div>
  )
}

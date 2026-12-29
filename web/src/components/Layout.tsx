import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { NavLink } from 'react-router-dom'
import type { User } from '../api'
import { Person } from './Person'

export function Brand() {
  return <div className="brand"><img src="/favicon.svg" alt="" />Seriema</div>
}

export function Layout({ me, children, onLogout }: { me: User; children: ReactNode; onLogout: () => void }) {
  const { t } = useTranslation()
  return (
    <div className="shell">
      <header className="rail">
        <Brand />
        <nav aria-label={t('nav.main')}>
          <NavLink to="/teams">{t('nav.teams')}</NavLink>
          <NavLink to="/people">{t('nav.people')}</NavLink>
          <NavLink to="/profile">{t('nav.profile')}</NavLink>
        </nav>
        <div className="account">
          <Person name={me.name} email={t(`role.${me.role}`)} />
          <button className="quiet" onClick={onLogout}>{t('nav.logout')}</button>
        </div>
      </header>
      <main className="page">{children}</main>
    </div>
  )
}

import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { NavLink } from 'react-router-dom'

export function Layout({ children, onLogout }: { children: ReactNode; onLogout: () => void }) {
  const { t } = useTranslation()
  return (
    <>
      <header>
        <strong>Seriema</strong>
        <nav>
          <NavLink to="/teams">{t('nav.teams')}</NavLink>
          <NavLink to="/people">{t('nav.people')}</NavLink>
          <NavLink to="/profile">{t('nav.profile')}</NavLink>
        </nav>
        <button onClick={onLogout}>{t('nav.logout')}</button>
      </header>
      <main>{children}</main>
    </>
  )
}

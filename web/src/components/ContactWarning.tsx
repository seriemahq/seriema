import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useLocation } from 'react-router-dom'
import { api, type NotifySettings } from '../api'
import { Icon } from './Icon'

/** Sent by the profile whenever the person's contacts or rules change. */
export const contactsChanged = 'seriema:contacts'

/** Warns, on every screen, someone who has not said how to be reached. */
export function ContactWarning() {
  const { t } = useTranslation()
  const { pathname } = useLocation()
  const [missing, setMissing] = useState<'contact' | 'rule'>()
  useEffect(() => {
    const check = () => void api<NotifySettings>('GET', '/me/notifications')
      .then((s) => setMissing(s.rules.length ? undefined : s.methods.some((m) => m.verified) ? 'rule' : 'contact'))
      .catch(() => setMissing(undefined)) // the screen itself reports what is wrong
    check()
    window.addEventListener(contactsChanged, check)
    return () => window.removeEventListener(contactsChanged, check)
  }, [pathname])
  if (!missing) return null
  return (
    <aside className="contact-warning" aria-label={t('warning.label')}>
      <Icon name="alert" />
      <p><strong>{t(`warning.${missing}`)}</strong> {t('warning.fallback')}</p>
      {pathname !== '/profile' && <Link to="/profile">{t('warning.action')}</Link>}
    </aside>
  )
}

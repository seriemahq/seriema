import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

export function Person({ name, email }: { name: string; email: string }) {
  const initials = name.trim().split(/\s+/).map((w) => [...w][0]).filter((_, i, all) => i === 0 || i === all.length - 1)
  return (
    <div className="who">
      <span className="avatar" aria-hidden="true">{initials.join('').toUpperCase()}</span>
      <div>{name}<small>{email}</small></div>
    </div>
  )
}

function useNow() {
  const [now, setNow] = useState(() => new Date())
  useEffect(() => {
    const timer = setInterval(() => setNow(new Date()), 30_000)
    return () => clearInterval(timer)
  }, [])
  return now
}

/** The time it is now for someone in the given time zone. */
export function LocalTime({ timeZone }: { timeZone: string }) {
  const { i18n } = useTranslation()
  const now = useNow()
  return (
    <span className="time">
      {new Intl.DateTimeFormat(i18n.language, { timeZone, hour: '2-digit', minute: '2-digit' }).format(now)}
      <small>{timeZone}</small>
    </span>
  )
}

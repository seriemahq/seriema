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

/** The current moment on a 24-hour strip, in the given time zone. */
export function DayStrip({ timeZone }: { timeZone: string }) {
  const { t, i18n } = useTranslation()
  const now = useNow()
  const parts = new Intl.DateTimeFormat('en-US', { timeZone, hour: 'numeric', minute: 'numeric', hourCycle: 'h23' })
    .formatToParts(now)
  const part = (type: string) => Number(parts.find((p) => p.type === type)?.value)
  const hour = part('hour')
  const time = new Intl.DateTimeFormat(i18n.language, { timeZone, hour: '2-digit', minute: '2-digit' }).format(now)
  return (
    <div className="day" title={timeZone}>
      <span>{time}<small>{t(hour >= 7 && hour < 19 ? 'time.day' : 'time.night')}</small></span>
      <div className="strip" aria-hidden="true">
        <i className="needle" style={{ left: `${((hour * 60 + part('minute')) / 1440) * 100}%` }} />
      </div>
    </div>
  )
}

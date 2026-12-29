import { useTranslation } from 'react-i18next'
import type { Shift } from '../api'
import { byDay, color } from '../timeline'

export function Timeline({ shifts, from, days }: { shifts: Shift[]; from: Date; days: number }) {
  const { t, i18n } = useTranslation()
  const day = new Intl.DateTimeFormat(i18n.language, { weekday: 'short', day: '2-digit', month: '2-digit' })
  const time = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  const names = (s: Shift) => s.users.map((u) => u.name).join(', ') || t('schedules.nobody')
  return (
    <ol className="timeline">
      {byDay(shifts, from, days).map((row) => (
        <li key={row.day.toISOString()}>
          <span>{day.format(row.day)}</span>
          <div className="track">
            {row.parts.map(({ shift, left, width }) => {
              const label = `${names(shift)} · ${time.format(new Date(shift.start))} – ${time.format(new Date(shift.end))}`
              return (
                <div key={shift.start} className={shift.users.length ? 'slot' : 'slot nobody'} title={label}
                  aria-label={label} role="img"
                  style={{ left: `${left}%`, width: `${width}%`, background: shift.users[0] && color(shift.users[0].id) }}>
                  {names(shift)}
                </div>
              )
            })}
          </div>
        </li>
      ))}
    </ol>
  )
}

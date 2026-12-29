import { useTranslation } from 'react-i18next'
import type { Shift } from '../api'
import { byDay, color } from '../timeline'
import { useShiftText } from './Timeline'

type Props = { shifts: Shift[]; from: Date; days: number }

const sameDay = (a: Date, b: Date) => a.toDateString() === b.toDateString()

/** Seven day columns with the hours running down. */
export function WeekGrid({ shifts, from, days }: Props) {
  const { i18n } = useTranslation()
  const { names, label } = useShiftText()
  const weekday = new Intl.DateTimeFormat(i18n.language, { weekday: 'short' })
  const rows = byDay(shifts, from, days)
  return (
    <div className="week-scroll">
      <div className="week">
        <div />
        {rows.map(({ day }) => (
          <div key={day.toISOString()} className={sameDay(day, new Date()) ? 'week-head today' : 'week-head'}>
            {weekday.format(day)} <strong>{day.getDate()}</strong>
          </div>
        ))}
        <div className="hours" aria-hidden="true">
          {Array.from({ length: 12 }, (_, i) => <span key={i}>{String(i * 2).padStart(2, '0')}:00</span>)}
        </div>
        {rows.map((row) => (
          <div key={row.day.toISOString()} className="week-day">
            {row.parts.map(({ shift, left, width }) => (
              <div key={shift.start} className={shift.users.length ? 'block' : 'block nobody'} role="img"
                aria-label={label(shift)} title={label(shift)}
                style={{ top: `${left}%`, height: `${width}%`, background: shift.users[0] && color(shift.users[0].id) }}>
                {names(shift)}
              </div>
            ))}
          </div>
        ))}
      </div>
    </div>
  )
}

const CHIPS = 4

/** A wall calendar: one cell per day, one chip per shift. */
export function MonthGrid({ shifts, from, days, month }: Props & { month: number }) {
  const { i18n } = useTranslation()
  const { names, label } = useShiftText()
  const weekday = new Intl.DateTimeFormat(i18n.language, { weekday: 'short' })
  const time = new Intl.DateTimeFormat(i18n.language, { hour: '2-digit', minute: '2-digit' })
  const rows = byDay(shifts, from, days)
  return (
    <div className="month">
      {rows.slice(0, 7).map(({ day }) => <div key={day.getDay()} className="month-head">{weekday.format(day)}</div>)}
      {rows.map((row) => (
        <div key={row.day.toISOString()} className={[
          'cell', row.day.getMonth() !== month && 'outside', sameDay(row.day, new Date()) && 'today',
        ].filter(Boolean).join(' ')}>
          <span className="date">{row.day.getDate()}</span>
          {row.parts.slice(0, CHIPS).map(({ shift, left }) => (
            <div key={shift.start} className={shift.users.length ? 'chip' : 'chip nobody'} role="img"
              aria-label={label(shift)} title={label(shift)}
              style={{ background: shift.users[0] && color(shift.users[0].id) }}>
              {left > 0 && <time>{time.format(new Date(shift.start))} </time>}
              {names(shift)}
            </div>
          ))}
          {row.parts.length > CHIPS && <small>+{row.parts.length - CHIPS}</small>}
        </div>
      ))}
    </div>
  )
}

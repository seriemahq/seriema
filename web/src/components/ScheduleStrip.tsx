import { useTranslation } from 'react-i18next'
import type { Shift } from '../api'
import { spread } from '../board'
import { color } from '../timeline'
import { useShiftText } from './Timeline'

/** One schedule on a single track, from today on. */
export function ScheduleStrip({ shifts, from, days }: { shifts: Shift[]; from: Date; days: number }) {
  const { i18n } = useTranslation()
  const { names, label } = useShiftText()
  const weekday = new Intl.DateTimeFormat(i18n.language, { weekday: 'short', day: 'numeric' })
  const dates = Array.from({ length: days + 1 }, (_, i) =>
    new Date(from.getFullYear(), from.getMonth(), from.getDate() + i))
  const until = dates[days]
  const now = ((Date.now() - from.getTime()) / (until.getTime() - from.getTime())) * 100
  return (
    <div className="strip-scroll">
      <div className="schedule-strip" style={{ minWidth: `${days * 5}rem` }}>
        <div className="strip-days" style={{ gridTemplateColumns: `repeat(${days}, minmax(0, 1fr))` }}>
          {dates.slice(0, days).map((d) => <span key={d.toISOString()}>{weekday.format(d)}</span>)}
        </div>
        <div className="strip-track" style={{ backgroundSize: `${100 / days}% 100%` }}>
          {spread(shifts, from, until).map(({ shift, left, width }) => (
            <div key={shift.start} className={shift.users.length ? 'slot' : 'slot nobody'} role="img"
              aria-label={label(shift)} title={label(shift)}
              style={{ left: `${left}%`, width: `${width}%`, background: shift.users[0] && color(shift.users[0].id) }}>
              {names(shift)}
            </div>
          ))}
          <i className="now-line" style={{ left: `${now}%` }} aria-hidden="true" />
        </div>
      </div>
    </div>
  )
}

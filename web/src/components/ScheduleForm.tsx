import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import type { Layer, PersonRef, Schedule, Window } from '../api'
import { ErrorText, Field } from './Field'
import { Icon } from './Icon'
import { Select } from './Select'

export type ScheduleInput = Pick<Schedule, 'name' | 'timezone' | 'layers'>

type Props = {
  members: PersonRef[]
  initial?: ScheduleInput
  timezone: string
  error: string
  onSave: (input: ScheduleInput) => void
  onCancel: () => void
}

// 2027-01-03 is a Sunday, so day n of that week has weekday n.
const weekdayName = (day: number, language: string) =>
  new Intl.DateTimeFormat(language, { weekday: 'short', timeZone: 'UTC' }).format(Date.UTC(2027, 0, 3 + day))

const clock = (m: number) => `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`
const minutes = (s: string) => Number(s.slice(0, 2)) * 60 + Number(s.slice(3))

const newLayer = (): Layer => ({
  participants: [], rotation: { kind: 'weekly' },
  start: `${new Date().toLocaleDateString('en-CA')}T09:00`,
})

export function ScheduleForm({ members, initial, timezone, error, onSave, onCancel }: Props) {
  const { t, i18n } = useTranslation()
  const [name, setName] = useState(initial?.name ?? '')
  const [zone, setZone] = useState(initial?.timezone ?? timezone)
  const [layers, setLayers] = useState<Layer[]>(initial?.layers ?? [newLayer()])
  const names = new Map(members.map((m) => [m.id, m.name]))
  const patch = (i: number, change: Partial<Layer>) =>
    setLayers(layers.map((l, j) => (j === i ? { ...l, ...change } : l)))

  function move(i: number, from: number, by: number) {
    const next = [...layers[i].participants]
    ;[next[from], next[from + by]] = [next[from + by], next[from]]
    patch(i, { participants: next })
  }
  function patchWindow(i: number, w: number, change: Partial<Window>) {
    patch(i, { restrictions: layers[i].restrictions!.map((r, j) => (j === w ? { ...r, ...change } : r)) })
  }
  function submit(e: FormEvent) {
    e.preventDefault()
    onSave({ name, timezone: zone, layers })
  }

  return (
    <form className="schedule-form" onSubmit={submit}>
      <Field label={t('field.name')} value={name} onChange={(e) => setName(e.target.value)} />
      <Select label={t('field.timezone')} value={zone} onChange={setZone}
        options={[...new Set(['UTC', zone, ...Intl.supportedValuesOf('timeZone')])].map((z) => ({ value: z, label: z }))} />
      {layers.map((l, i) => (
        <fieldset key={i} className="layer">
          <legend>{t('schedules.layer', { n: i + 1 })}</legend>
          <div className="row">
            <Field label={t('schedules.start')} type="datetime-local" value={l.start}
              onChange={(e) => patch(i, { start: e.target.value })} />
            <Select label={t('schedules.rotation')} value={l.rotation.kind}
              onChange={(kind) => patch(i, { rotation: kind === 'hours' ? { kind, hours: 12 } : { kind: kind as 'daily' | 'weekly' } })}
              options={(['daily', 'weekly', 'hours'] as const).map((k) => ({ value: k, label: t(`schedules.${k}`) }))} />
            {l.rotation.kind === 'hours' && (
              <Field label={t('schedules.hoursCount')} type="number" min={1} max={720} value={l.rotation.hours}
                onChange={(e) => patch(i, { rotation: { kind: 'hours', hours: Number(e.target.value) } })} />
            )}
          </div>
          <span className="select-label">{t('schedules.participants')}</span>
          <ol className="order">
            {l.participants.map((id, p) => (
              <li key={id}>
                <span>{names.get(id) ?? `#${id}`}</span>
                <button type="button" className="icon-button" disabled={p === 0} onClick={() => move(i, p, -1)}
                  aria-label={t('schedules.moveUp', { name: names.get(id) })}>↑</button>
                <button type="button" className="icon-button" disabled={p === l.participants.length - 1}
                  onClick={() => move(i, p, 1)} aria-label={t('schedules.moveDown', { name: names.get(id) })}>↓</button>
                <button type="button" className="icon-button"
                  onClick={() => patch(i, { participants: l.participants.filter((x) => x !== id) })}
                  aria-label={t('schedules.removePerson', { name: names.get(id) })}><Icon name="close" /></button>
              </li>
            ))}
          </ol>
          <Select label={t('schedules.addPerson')} value=""
            onChange={(v) => v && patch(i, { participants: [...l.participants, Number(v)] })}
            options={[{ value: '', label: t('schedules.addPerson') },
              ...members.filter((m) => !l.participants.includes(m.id)).map((m) => ({ value: String(m.id), label: m.name }))]} />
          {l.restrictions?.map((r, w) => (
            <div key={w} className="window">
              <span className="select-label">{t('schedules.windows')}</span>
              <div className="days">
                {[1, 2, 3, 4, 5, 6, 0].map((day) => (
                  <button key={day} type="button" aria-pressed={r.days.includes(day)} className="day-toggle"
                    onClick={() => patchWindow(i, w, { days: r.days.includes(day) ? r.days.filter((d) => d !== day) : [...r.days, day] })}>
                    {weekdayName(day, i18n.language)}
                  </button>
                ))}
              </div>
              <div className="row">
                <Field label={t('schedules.from')} type="time" value={clock(r.from)}
                  onChange={(e) => patchWindow(i, w, { from: minutes(e.target.value) })} />
                <Field label={t('schedules.to')} type="time" value={clock(r.to)}
                  onChange={(e) => patchWindow(i, w, { to: minutes(e.target.value) })} />
              </div>
              <button type="button" className="quiet"
                onClick={() => patch(i, { restrictions: l.restrictions!.filter((_, j) => j !== w) })}>
                {t('schedules.removeWindow')}
              </button>
            </div>
          ))}
          <div className="row">
            <button type="button" className="quiet"
              onClick={() => patch(i, { restrictions: [...(l.restrictions ?? []), { days: [1, 2, 3, 4, 5], from: 540, to: 1080 }] })}>
              {t('schedules.addWindow')}
            </button>
            {layers.length > 1 && (
              <button type="button" className="quiet" onClick={() => setLayers(layers.filter((_, j) => j !== i))}>
                {t('schedules.removeLayer')}
              </button>
            )}
          </div>
        </fieldset>
      ))}
      <button type="button" className="quiet" onClick={() => setLayers([...layers, newLayer()])}>
        <Icon name="plus" />{t('schedules.addLayer')}
      </button>
      <ErrorText code={error} />
      <div className="row end">
        <button type="button" className="quiet" onClick={onCancel}>{t('action.cancel')}</button>
        <button>{t('action.save')}</button>
      </div>
    </form>
  )
}

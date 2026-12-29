import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type PersonRef, type Temporary } from '../api'
import { ErrorText, Field } from './Field'
import { Icon } from './Icon'
import { Modal } from './Modal'
import { Select } from './Select'

type Row = { userId: string; start: string; end: string }
const iso = (local: string) => new Date(local).toISOString()

/** Periods in which explicit shifts take the place of the rotations. */
export function Temporaries({ scheduleId, list, members, canManage, onChange }: {
  scheduleId: string; list: Temporary[]; members: PersonRef[]; canManage: boolean; onChange: () => void
}) {
  const { t, i18n } = useTranslation()
  const { error, run, clear } = useAsync()
  const [open, setOpen] = useState(false)
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const [rows, setRows] = useState<Row[]>([])
  const [gaps, setGaps] = useState(false)
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  const name = (id: string) => members.find((m) => m.id === id)?.name ?? '…'
  const patch = (i: number, p: Partial<Row>) => setRows(rows.map((r, j) => (j === i ? { ...r, ...p } : r)))

  function show() {
    clear(); setFrom(''); setTo(''); setGaps(false)
    setRows([{ userId: members[0]?.id ?? '', start: '', end: '' }])
    setOpen(true)
  }
  async function save(e: FormEvent) {
    e.preventDefault()
    const body = {
      startsAt: iso(from), endsAt: iso(to), allowGaps: gaps,
      shifts: rows.map((r) => ({ userId: r.userId, start: iso(r.start || from), end: iso(r.end || to) })),
    }
    if (await run(() => api('POST', `/schedules/${scheduleId}/temporaries`, body))) {
      setOpen(false)
      onChange()
    }
  }
  return (
    <section className="section" aria-labelledby="temporaries">
      <h2 id="temporaries">{t('temporary.title')}</h2>
      <p className="hint">{t('temporary.about')}</p>
      {canManage && <button className="quiet" onClick={show}><Icon name="plus" />{t('temporary.new')}</button>}
      <ul className="contacts">
        {list.filter((x) => new Date(x.endsAt) > new Date()).map((x) => (
          <li key={x.id}>
            <span><strong>{when.formatRange(new Date(x.startsAt), new Date(x.endsAt))}</strong>
              <small> {[...new Set(x.shifts.map((s) => name(s.userId)))].join(', ')}</small></span>
            {canManage && (
              <button className="danger" onClick={() => void run(() => api('DELETE', `/schedules/${scheduleId}/temporaries/${x.id}`)).then(onChange)}>
                {t('action.remove')}
              </button>
            )}
          </li>
        ))}
      </ul>
      {open && (
        <Modal title={t('temporary.new')} onClose={() => setOpen(false)}>
          <form onSubmit={(e) => void save(e)}>
            <div className="row">
              <Field label={t('overrides.starts')} type="datetime-local" value={from} onChange={(e) => setFrom(e.target.value)} />
              <Field label={t('overrides.ends')} type="datetime-local" value={to} onChange={(e) => setTo(e.target.value)} />
            </div>
            {rows.map((r, i) => (
              <fieldset key={i} className="layer">
                <legend>{t('temporary.shift', { n: i + 1 })}</legend>
                <Select label={t('overrides.person')} value={r.userId} onChange={(userId) => patch(i, { userId })}
                  options={members.map((m) => ({ value: m.id, label: m.name }))} />
                <div className="row">
                  <Field label={t('temporary.from')} type="datetime-local" required={false} value={r.start}
                    onChange={(e) => patch(i, { start: e.target.value })} />
                  <Field label={t('temporary.to')} type="datetime-local" required={false} value={r.end}
                    onChange={(e) => patch(i, { end: e.target.value })} />
                </div>
                {rows.length > 1 && (
                  <button type="button" className="quiet" onClick={() => setRows(rows.filter((_, j) => j !== i))}>{t('action.remove')}</button>
                )}
              </fieldset>
            ))}
            <button type="button" className="quiet" onClick={() => setRows([...rows, { userId: members[0]?.id ?? '', start: '', end: '' }])}>
              <Icon name="plus" />{t('temporary.addShift')}
            </button>
            <p className="hint">{t('temporary.blank')}</p>
            <label className="switch">
              {t('temporary.gaps')}
              <input type="checkbox" role="switch" checked={gaps} onChange={(e) => setGaps(e.target.checked)} />
            </label>
            <ErrorText code={error} />
            <div className="form-actions">
              <button type="button" className="quiet" onClick={() => setOpen(false)}>{t('action.cancel')}</button>
              <button>{t('action.add')}</button>
            </div>
          </form>
        </Modal>
      )}
    </section>
  )
}

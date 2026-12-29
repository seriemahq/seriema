import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, NavLink, useNavigate, useParams } from 'react-router-dom'
import { api, useAsync, type Override, type PersonRef, type Schedule, type Shift, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { Icon } from '../components/Icon'
import { Modal } from '../components/Modal'
import { ScheduleForm, type ScheduleInput } from '../components/ScheduleForm'
import { Select } from '../components/Select'
import { Timeline } from '../components/Timeline'

type Detail = { schedule: Schedule; overrides: Override[] | null; members: PersonRef[]; canManage: boolean; canOverride: boolean }

const DAYS = 14
const midnight = (offset: number) => {
  const d = new Date()
  return new Date(d.getFullYear(), d.getMonth(), d.getDate() + offset)
}

export function ScheduleDetail({ me }: { me: User }) {
  const { t, i18n } = useTranslation()
  const { id, tab } = useParams()
  const navigate = useNavigate()
  const { error, run, clear } = useAsync()
  const [detail, setDetail] = useState<Detail>()
  const [shifts, setShifts] = useState<Shift[]>([])
  const [offset, setOffset] = useState(0)
  const [adding, setAdding] = useState(false)
  const [kind, setKind] = useState<Override['kind']>('replace')
  const from = midnight(offset)

  const load = () => run(async () => {
    setDetail(await api<Detail>('GET', `/schedules/${id}`))
    const query = new URLSearchParams({ from: from.toISOString(), to: midnight(offset + DAYS).toISOString() })
    setShifts(await api<Shift[]>('GET', `/schedules/${id}/shifts?${query}`))
  })
  useEffect(() => { void load() }, [id, offset])

  if (!detail) return <ErrorText code={error} />
  const { schedule, members, canManage, canOverride } = detail
  const overrides = detail.overrides ?? []
  const name = (userId: number) => members.find((m) => m.id === userId)?.name ?? `#${userId}`
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  const options = members.map((m) => ({ value: String(m.id), label: m.name }))

  async function save(input: ScheduleInput) {
    if (await run(() => api('PUT', `/schedules/${id}`, input))) {
      await load()
      navigate(`/schedules/${id}`)
    }
  }
  async function remove() {
    if (!window.confirm(t('schedules.confirmDelete', { name: schedule.name }))) return
    if (await run(() => api('DELETE', `/schedules/${id}`))) navigate(`/teams/${schedule.teamId}/schedules`)
  }
  async function addOverride(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const data = new FormData(e.currentTarget)
    const body = {
      kind, userId: Number(data.get('userId')),
      replacedUserId: kind === 'replace' ? Number(data.get('replacedUserId')) : null,
      startsAt: new Date(String(data.get('startsAt'))).toISOString(),
      endsAt: new Date(String(data.get('endsAt'))).toISOString(),
    }
    if (await run(() => api('POST', `/schedules/${id}/overrides`, body))) {
      setAdding(false)
      await load()
    }
  }
  const close = () => { clear(); setAdding(false) }

  return (
    <>
      <header className="team-head">
        <Link className="back" to={`/teams/${schedule.teamId}/schedules`}>{schedule.teamName} /</Link>
        <div className="team-title">
          <span className="team-mark" aria-hidden="true"><Icon name="calendar" /></span>
          <div><h1>{schedule.name}</h1><p>{schedule.timezone}</p></div>
        </div>
        <nav className="tabs" aria-label={schedule.name}>
          <NavLink to={`/schedules/${id}`} end>{t('schedules.calendar')}</NavLink>
          <NavLink to={`/schedules/${id}/overrides`}>{t('overrides.title')}</NavLink>
          {canManage && <NavLink to={`/schedules/${id}/layers`}>{t('schedules.layers')}</NavLink>}
        </nav>
      </header>
      {!adding && tab !== 'layers' && <ErrorText code={error} />}

      {!tab && (
        <>
          <div className="tools">
            <button className="quiet" onClick={() => setOffset(offset - DAYS)} aria-label={t('schedules.previous')}>←</button>
            <button className="quiet" onClick={() => setOffset(0)}>{t('schedules.today')}</button>
            <button className="quiet" onClick={() => setOffset(offset + DAYS)} aria-label={t('schedules.next')}>→</button>
            <span className="count">{t('schedules.shownIn', { zone: Intl.DateTimeFormat().resolvedOptions().timeZone })}</span>
          </div>
          <Timeline shifts={shifts} from={from} days={DAYS} />
        </>
      )}

      {tab === 'overrides' && (
        <>
          {canOverride && (
            <div className="tools">
              <button className="end" onClick={() => { clear(); setAdding(true) }}><Icon name="plus" />{t('overrides.new')}</button>
            </div>
          )}
          {overrides.length === 0 && <p className="empty">{t('overrides.empty')}</p>}
          {overrides.length > 0 && (
            <table>
              <thead><tr><th>{t('overrides.kind')}</th><th>{t('overrides.person')}</th><th>{t('overrides.starts')}</th><th>{t('overrides.ends')}</th><th /></tr></thead>
              <tbody>
                {overrides.map((o) => (
                  <tr key={o.id}>
                    <td>{t(`overrides.${o.kind}`)}</td>
                    <td>{name(o.userId)}{o.replacedUserId && ` → ${name(o.replacedUserId)}`}</td>
                    <td>{when.format(new Date(o.startsAt))}</td>
                    <td>{when.format(new Date(o.endsAt))}</td>
                    <td className="actions">{(canManage || o.createdBy === me.id) && (
                      <button className="quiet" onClick={() => void run(() => api('DELETE', `/overrides/${o.id}`)).then(load)}>
                        {t('action.remove')}
                      </button>
                    )}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </>
      )}

      {tab === 'layers' && canManage && (
        <div className="settings">
          <ScheduleForm key={schedule.id} members={members} initial={schedule} timezone={me.timezone} error={error}
            onSave={(i) => void save(i)} onCancel={() => { clear(); navigate(`/schedules/${id}`) }} />
          <button className="danger" onClick={() => void remove()}>{t('action.delete')}</button>
        </div>
      )}

      {adding && (
        <Modal title={t('overrides.new')} onClose={close}>
          <form onSubmit={(e) => void addOverride(e)}>
            <Select label={t('overrides.kind')} value={kind} onChange={(v) => setKind(v as Override['kind'])}
              options={(['replace', 'add', 'remove'] as const).map((k) => ({ value: k, label: t(`overrides.${k}`) }))} />
            <Select label={t('overrides.person')} name="userId" options={options} />
            {kind === 'replace' && <Select label={t('overrides.replaced')} name="replacedUserId" options={options} defaultValue={options[1]?.value} />}
            <Field label={t('overrides.starts')} name="startsAt" type="datetime-local" />
            <Field label={t('overrides.ends')} name="endsAt" type="datetime-local" />
            <ErrorText code={error} />
            <div className="form-actions">
              <button type="button" className="quiet" onClick={close}>{t('action.cancel')}</button>
              <button>{t('action.add')}</button>
            </div>
          </form>
        </Modal>
      )}
    </>
  )
}

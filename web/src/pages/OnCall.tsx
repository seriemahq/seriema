import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { api, useAsync, type OnCallEntry, type Shift } from '../api'
import { arrange, loadBoard, merge, saveBoard, type Board } from '../board'
import { ErrorText } from '../components/Field'
import { Icon } from '../components/Icon'
import { ScheduleStrip } from '../components/ScheduleStrip'
import { Select } from '../components/Select'
import { plain } from '../filter'
import { color } from '../timeline'
import { useSortable } from '../useSortable'

type Entry = OnCallEntry & { id: string; shifts: Shift[] }

const today = () => {
  const d = new Date()
  return new Date(d.getFullYear(), d.getMonth(), d.getDate())
}
const daysFrom = (from: Date, days: number) => new Date(from.getFullYear(), from.getMonth(), from.getDate() + days)
const toggle = (list: string[], id: string) => (list.includes(id) ? list.filter((x) => x !== id) : [...list, id])

export function OnCall() {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [entries, setEntries] = useState<Entry[]>()
  const [board, setBoard] = useState<Board>(loadBoard)
  const [query, setQuery] = useState('')
  const [team, setTeam] = useState('')
  const from = today()

  useEffect(() => {
    const load = () => void run(async () => {
      const list = await api<OnCallEntry[]>('GET', '/oncall')
      const range = new URLSearchParams({ from: from.toISOString(), to: daysFrom(from, board.days).toISOString() })
      setEntries(await Promise.all(list.map(async (e) => ({
        ...e, id: e.scheduleId, shifts: await api<Shift[]>('GET', `/schedules/${e.scheduleId}/shifts?${range}`),
      }))))
    })
    load()
    const timer = setInterval(load, 60_000)
    return () => clearInterval(timer)
  }, [board.days, from.getTime()])

  function change(next: Partial<Board>) {
    const merged = { ...board, ...next }
    saveBoard(merged)
    setBoard(merged)
  }

  const all = arrange(entries ?? [], board.order)
  const matching = all.filter((e) =>
    (!team || e.teamId === team) && plain(`${e.teamName} ${e.scheduleName}`).includes(plain(query.trim())))
  const shown = matching.filter((e) => !board.hidden.includes(e.id))
  const { ref, dragging, handle } = useSortable<HTMLDivElement>(shown.map((e) => e.id),
    (ids) => change({ order: merge(all.map((e) => e.id), ids) }))
  const teams = [...new Map(all.map((e) => [e.teamId, e.teamName]))]
  const collapsedAll = shown.length > 0 && shown.every((e) => board.collapsed.includes(e.id))
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })

  return (
    <>
      <header className="page-head"><h1>{t('nav.oncall')}</h1></header>
      <ErrorText code={error} />
      {entries?.length === 0 && <p className="empty">{t('oncall.empty')}</p>}
      {!!entries?.length && (
        <>
          <div className="tools">
            <div className="search">
              <Icon name="search" />
              <input type="search" value={query} onChange={(e) => setQuery(e.target.value)}
                placeholder={t('oncall.search')} aria-label={t('oncall.search')} />
            </div>
            <Select label={t('oncall.team')} hideLabel value={team} onChange={setTeam}
              options={[{ value: '', label: t('oncall.allTeams') }, ...teams.map(([value, label]) => ({ value, label }))]} />
            <button className="quiet" disabled={shown.length === 0}
              onClick={() => change({ collapsed: collapsedAll ? [] : shown.map((e) => e.id) })}>
              {t(collapsedAll ? 'oncall.expandAll' : 'oncall.collapseAll')}
            </button>
            <div className="segmented" role="group" aria-label={t('schedules.view')}>
              {([[7, 'week'], [14, 'fortnight']] as const).map(([days, name]) => (
                <button key={days} aria-pressed={board.days === days} onClick={() => change({ days })}>
                  {t(`schedules.view_${name}`)}
                </button>
              ))}
            </div>
          </div>
          <div className="shown" role="group" aria-label={t('oncall.shown')}>
            <span className="hint">{t('oncall.shown')}</span>
            {matching.map((e) => (
              <button key={e.id} aria-pressed={!board.hidden.includes(e.id)}
                onClick={() => change({ hidden: toggle(board.hidden, e.id) })}>
                {e.teamName} · {e.scheduleName}
              </button>
            ))}
          </div>
          {shown.length === 0 && <p className="empty">{t('oncall.noneShown')}</p>}
          <div className="board" ref={ref}>
            {shown.map((e) => {
              const open = !board.collapsed.includes(e.id)
              return (
                <article key={e.id} aria-label={e.scheduleName} className={e.id === dragging ? 'dragging' : undefined}>
                  <header>
                    <button className="icon-button grip" {...handle(e.id)}
                      aria-label={t('oncall.reorder', { name: e.scheduleName })}><Icon name="grip" /></button>
                    <div className="title">
                      <Link to={`/schedules/${e.id}`}>{e.scheduleName}</Link>
                      <Link className="team" to={`/teams/${e.teamId}`}>{e.teamName}</Link>
                    </div>
                    <div className="now" role="group" aria-label={t('oncall.who')}>
                      {e.users.length === 0 && <span className="tag">{t('schedules.nobody')}</span>}
                      {e.users.map((u) => (
                        <span key={u.id} className="person">
                          <span className="dot" style={{ background: color(u.id) }} />{u.name}
                          {e.unreachable.includes(u.id) && <span className="tag warn">{t('oncall.noRules')}</span>}
                        </span>
                      ))}
                      {e.until && <small>{t('oncall.until', { time: when.format(new Date(e.until)) })}</small>}
                    </div>
                    <button className="icon-button collapse" aria-expanded={open}
                      aria-label={t(open ? 'oncall.collapse' : 'oncall.expand', { name: e.scheduleName })}
                      onClick={() => change({ collapsed: toggle(board.collapsed, e.id) })}>
                      <Icon name="chevron" />
                    </button>
                  </header>
                  {open && <ScheduleStrip shifts={e.shifts} from={from} days={board.days} />}
                </article>
              )
            })}
          </div>
        </>
      )}
    </>
  )
}

import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router-dom'
import { api, useAsync, type PersonRef, type Schedule } from '../api'
import { ErrorText } from './Field'
import { Icon } from './Icon'
import { LabelList, SearchBox, Star, useOrganize } from './Organize'
import { ScheduleForm, type ScheduleInput } from './ScheduleForm'

type Props = { teamId: string; members: PersonRef[]; canManage: boolean; timezone: string }

export function TeamSchedules({ teamId, members, canManage, timezone }: Props) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { error, run, clear } = useAsync()
  const [list, setList] = useState<Schedule[]>()
  const [creating, setCreating] = useState(false)
  const organize = useOrganize()
  useEffect(() => { void run(async () => setList(await api<Schedule[]>('GET', `/teams/${teamId}/schedules`))) }, [teamId])

  async function create(input: ScheduleInput) {
    await run(async () => {
      const s = await api<Schedule>('POST', `/teams/${teamId}/schedules`, input)
      navigate(`/schedules/${s.id}`)
    })
  }

  if (creating) {
    return (
      <div className="settings">
        <ScheduleForm members={members} timezone={timezone} error={error} onSave={(i) => void create(i)}
          onCancel={() => { clear(); setCreating(false) }} />
      </div>
    )
  }
  return (
    <>
      {canManage && (
        <div className="tools">
          {members.length === 0 && <span className="count">{t('schedules.noMembers')}</span>}
          <button className="end" disabled={members.length === 0} onClick={() => setCreating(true)}>
            <Icon name="plus" />{t('schedules.new')}
          </button>
        </div>
      )}
      <ErrorText code={error} />
      {list?.length === 0 && <p className="empty">{t('schedules.empty')}</p>}
      {!!list?.length && <div className="tools"><SearchBox organize={organize} /></div>}
      <ul className="teams">
        {organize.arrange(list ?? []).map((s) => (
          <li key={s.id} className="starred">
            <Star organize={organize} kind="schedule" id={s.id} name={s.name} />
            <Link to={`/schedules/${s.id}`}><strong>{s.name}</strong><span>{s.timezone}</span></Link>
            <LabelList organize={organize} kind="schedule" id={s.id} name={s.name} canEdit={canManage} />
          </li>
        ))}
      </ul>
    </>
  )
}

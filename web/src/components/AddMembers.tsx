import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, type Member, type Schedule, type User } from '../api'
import { filterPeople } from '../filter'
import { ErrorText } from './Field'
import { Icon } from './Icon'
import { Modal } from './Modal'
import { Person } from './Person'

type Entry = { userId: string; role: Member['role'] }
export type Rotation = { scheduleId: string; layer: number }
type Props = {
  teamId: string
  candidates: User[]
  error: string
  onAdd: (members: Entry[], rotations: Rotation[]) => void
  onClose: () => void
}

/** Picks several people at once, each with their own role in the team. */
export function AddMembers({ teamId, candidates, error, onAdd, onClose }: Props) {
  const { t } = useTranslation()
  const [query, setQuery] = useState('')
  const [picked, setPicked] = useState<Map<string, Member['role']>>(new Map())
  const [schedules, setSchedules] = useState<Schedule[]>([])
  const [joining, setJoining] = useState<string[]>([])
  useEffect(() => {
    // Without the list the option is just not offered.
    api<Schedule[]>('GET', `/teams/${teamId}/schedules`).then(setSchedules, () => {})
  }, [teamId])
  const layers = schedules.flatMap((s) => s.layers.map((_, layer) => ({
    key: `${s.id}:${layer}`, scheduleId: s.id, layer,
    name: s.layers.length > 1 ? `${s.name} · ${t('schedules.layer', { n: layer + 1 })}` : s.name,
  })))
  const shown = filterPeople<User['role'], User>(candidates, query, '')
  const all = shown.length > 0 && shown.every((u) => picked.has(u.id))

  function set(id: string, role?: Member['role']) {
    setPicked((old) => {
      const next = new Map(old)
      if (role) next.set(id, role)
      else next.delete(id)
      return next
    })
  }
  function toggleAll() {
    setPicked((old) => {
      const next = new Map(old)
      for (const u of shown) {
        if (all) next.delete(u.id)
        else if (!next.has(u.id)) next.set(u.id, 'member')
      }
      return next
    })
  }
  function submit(e: FormEvent) {
    e.preventDefault()
    onAdd([...picked].map(([userId, role]) => ({ userId, role })),
      layers.filter((l) => joining.includes(l.key)).map(({ scheduleId, layer }) => ({ scheduleId, layer })))
  }

  return (
    <Modal title={t('teams.addMembers')} subtitle={t('teams.addMembersHint')} onClose={onClose}>
      <form onSubmit={submit}>
        <div className="search">
          <Icon name="search" />
          <input type="search" value={query} onChange={(e) => setQuery(e.target.value)}
            placeholder={t('people.search')} aria-label={t('people.search')}
            onKeyDown={(e) => { if (e.key === 'Enter') e.preventDefault() }} />
        </div>
        <div className="picker">
          <label className="pick all">
            <input type="checkbox" checked={all} onChange={toggleAll} disabled={shown.length === 0} />
            {t('teams.selectAll')}
          </label>
          <ul>
            {shown.map((u) => {
              const role = picked.get(u.id)
              return (
                <li key={u.id} className={role ? 'on' : undefined}>
                  <label className="pick">
                    <input type="checkbox" checked={!!role} onChange={() => set(u.id, role ? undefined : 'member')} />
                    <Person name={u.name} email={u.email} />
                  </label>
                  {role && (
                    <div className="segmented" role="group" aria-label={`${t('field.role')}: ${u.name}`}>
                      {(['member', 'manager'] as const).map((r) => (
                        <button key={r} type="button" aria-pressed={r === role} onClick={() => set(u.id, r)}>
                          {t(`role.${r}`)}
                        </button>
                      ))}
                    </div>
                  )}
                </li>
              )
            })}
          </ul>
          {shown.length === 0 && <p>{t('people.noMatch')}</p>}
        </div>
        {layers.length > 0 && (
          <fieldset className="join">
            <legend>{t('teams.joinRotation')}</legend>
            <p className="hint">{t('teams.joinRotationHint')}</p>
            {layers.map((l) => (
              <label key={l.key} className="pick">
                <input type="checkbox" checked={joining.includes(l.key)}
                  onChange={() => setJoining((old) => old.includes(l.key) ? old.filter((k) => k !== l.key) : [...old, l.key])} />
                {l.name}
              </label>
            ))}
          </fieldset>
        )}
        <ErrorText code={error} />
        <div className="form-actions">
          <button type="button" className="quiet" onClick={onClose}>{t('action.cancel')}</button>
          <button disabled={picked.size === 0}>
            {picked.size ? t('teams.addCount', { count: picked.size }) : t('action.add')}
          </button>
        </div>
      </form>
    </Modal>
  )
}

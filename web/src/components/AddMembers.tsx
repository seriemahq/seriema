import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import type { Member, User } from '../api'
import { filterPeople } from '../filter'
import { ErrorText } from './Field'
import { Icon } from './Icon'
import { Modal } from './Modal'
import { Person } from './Person'

type Entry = { userId: string; role: Member['role'] }
type Props = { candidates: User[]; error: string; onAdd: (members: Entry[]) => void; onClose: () => void }

/** Picks several people at once, each with their own role in the team. */
export function AddMembers({ candidates, error, onAdd, onClose }: Props) {
  const { t } = useTranslation()
  const [query, setQuery] = useState('')
  const [picked, setPicked] = useState<Map<string, Member['role']>>(new Map())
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
    onAdd([...picked].map(([userId, role]) => ({ userId, role })))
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

import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, Navigate, NavLink, useNavigate, useParams } from 'react-router-dom'
import { api, useAsync, type Member, type Team, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { Icon } from '../components/Icon'
import { Menu } from '../components/Menu'
import { Modal } from '../components/Modal'
import { Select } from '../components/Select'
import { LocalTime, Person } from '../components/Person'
import { TeamSchedules } from '../components/TeamSchedules'
import { filterPeople } from '../filter'

type Detail = { team: Team; members: Member[]; canManage: boolean }

export function TeamDetail({ me }: { me: User }) {
  const { t } = useTranslation()
  const { id, tab } = useParams()
  const navigate = useNavigate()
  const { error, run, clear } = useAsync()
  const [detail, setDetail] = useState<Detail>()
  const [users, setUsers] = useState<User[]>([])
  const [adding, setAdding] = useState(false)
  const [saved, setSaved] = useState(false)
  const [query, setQuery] = useState('')
  const [role, setRole] = useState<Member['role'] | ''>('')
  const load = () => run(async () => {
    setDetail(await api<Detail>('GET', `/teams/${id}`))
    setUsers(await api<User[]>('GET', '/users'))
  })
  useEffect(() => { void load() }, [id])

  if (!detail) return <ErrorText code={error} />
  const { team, members, canManage } = detail
  if (tab && tab !== 'schedules' && (tab !== 'settings' || !canManage)) return <Navigate to={`/teams/${id}`} replace />

  const byId = new Map(users.map((u) => [u.id, u]))
  const candidates = users.filter((u) => u.active && !members.some((m) => m.userId === u.id))
  const shown = filterPeople(members, query, role)

  async function change(action: () => Promise<unknown>) {
    const ok = await run(action)
    if (ok) await load()
    return ok
  }
  const setMember = (userId: number | string, memberRole: string) =>
    change(() => api('PUT', `/teams/${id}/members/${userId}`, { role: memberRole }))
  function close() {
    clear()
    setAdding(false)
  }
  async function add(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const data = new FormData(e.currentTarget)
    if (await setMember(String(data.get('userId')), String(data.get('role')))) setAdding(false)
  }
  async function rename(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setSaved(false)
    const body = Object.fromEntries(new FormData(e.currentTarget))
    setSaved(await change(() => api('PATCH', `/teams/${id}`, body)))
  }
  async function remove() {
    if (!window.confirm(t('teams.confirmDelete', { name: team.name }))) return
    if (await run(() => api('DELETE', `/teams/${id}`))) navigate('/teams')
  }

  return (
    <>
      <header className="team-head">
        <Link className="back" to="/teams">{t('nav.teams')} /</Link>
        <div className="team-title">
          <span className="team-mark" aria-hidden="true">{[...team.name][0]?.toUpperCase()}</span>
          <div>
            <h1>{team.name}</h1>
            {team.description && <p>{team.description}</p>}
          </div>
        </div>
        <nav className="tabs" aria-label={team.name}>
          <NavLink to={`/teams/${id}`} end onClick={() => setSaved(false)}>
            <Icon name="people" />{t('teams.members')}<span className="badge">{members.length}</span>
          </NavLink>
          <NavLink to={`/teams/${id}/schedules`}><Icon name="calendar" />{t('schedules.title')}</NavLink>
          {canManage && <NavLink to={`/teams/${id}/settings`}><Icon name="settings" />{t('teams.settings')}</NavLink>}
        </nav>
      </header>
      {!adding && <ErrorText code={error} />}

      {!tab && (
        <>
          <div className="tools">
            <div className="search">
              <Icon name="search" />
              <input type="search" value={query} onChange={(e) => setQuery(e.target.value)}
                placeholder={t('people.search')} aria-label={t('people.search')} />
            </div>
            <Select label={t('field.role')} hideLabel value={role} onChange={(v) => setRole(v as Member['role'] | '')}
              options={[{ value: '', label: t('people.roleAll') }, { value: 'manager', label: t('role.manager') },
                { value: 'member', label: t('role.member') }]} />
            {canManage && (
              <button className="end" disabled={candidates.length === 0} onClick={() => { clear(); setAdding(true) }}>
                <Icon name="plus" />{t('teams.addMember')}
              </button>
            )}
          </div>
          <div className="table-panel">
            {shown.length > 0 && (
              <table>
                <thead>
                  <tr><th>{t('field.name')}</th><th>{t('field.role')}</th><th>{t('time.local')}</th><th /></tr>
                </thead>
                <tbody>
                  {shown.map((m) => (
                    <tr key={m.userId}>
                      <td><Person name={m.name} email={m.email} /></td>
                      <td><span className={m.role === 'manager' ? 'tag lead' : 'tag'}>{t(`role.${m.role}`)}</span></td>
                      <td>{byId.has(m.userId) && <LocalTime timeZone={byId.get(m.userId)!.timezone} />}</td>
                      <td className="actions">{canManage && (
                        <Menu label={t('people.actions', { name: m.name })}>
                          <button role="menuitem" onClick={() => void setMember(m.userId, m.role === 'manager' ? 'member' : 'manager')}>
                            {t(m.role === 'manager' ? 'teams.makeMember' : 'teams.makeManager')}
                          </button>
                          <button role="menuitem" onClick={() => void change(() => api('DELETE', `/teams/${id}/members/${m.userId}`))}>
                            {t('action.remove')}
                          </button>
                        </Menu>
                      )}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
            {shown.length === 0 && <p className="empty">{t(members.length ? 'people.noMatch' : 'teams.noMembers')}</p>}
          </div>
        </>
      )}

      {tab === 'schedules' && (
        <TeamSchedules teamId={team.id} canManage={canManage} timezone={me.timezone}
          members={members.filter((m) => byId.get(m.userId)?.active).map((m) => ({ id: m.userId, name: m.name }))} />
      )}

      {tab === 'settings' && (
        <div className="settings">
          {saved && <p role="status" className="saved">{t('profile.saved')}</p>}
          <section className="card">
            <div>
              <h2>{t('teams.details')}</h2>
              <p>{t('teams.detailsHint')}</p>
            </div>
            <form key={team.id} onSubmit={(e) => void rename(e)}>
              <Field label={t('field.name')} name="name" defaultValue={team.name} />
              <Field label={t('field.description')} name="description" defaultValue={team.description} required={false} />
              <button>{t('action.save')}</button>
            </form>
          </section>
          {me.role === 'admin' && (
            <section className="card danger-zone">
              <div>
                <h2>{t('teams.dangerZone')}</h2>
                <p>{t('teams.dangerHint')}</p>
              </div>
              <button className="danger" onClick={() => void remove()}>{t('teams.danger')}</button>
            </section>
          )}
        </div>
      )}

      {adding && (
        <Modal title={t('teams.addMember')} onClose={close}>
          <form onSubmit={(e) => void add(e)}>
            <Select label={t('field.name')} name="userId"
              options={candidates.map((u) => ({ value: String(u.id), label: u.name, hint: u.email }))} />
            <Select label={t('field.role')} name="role" defaultValue="member" options={[
              { value: 'member', label: t('role.member'), hint: t('roleHint.teamMember') },
              { value: 'manager', label: t('role.manager'), hint: t('roleHint.teamManager') },
            ]} />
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

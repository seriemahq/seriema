import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { api, useAsync, type Member, type Team, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { LocalTime, Person } from '../components/Person'

type Detail = { team: Team; members: Member[]; canManage: boolean }

export function TeamDetail({ me }: { me: User }) {
  const { t } = useTranslation()
  const { id } = useParams()
  const navigate = useNavigate()
  const { error, run } = useAsync()
  const [detail, setDetail] = useState<Detail>()
  const [users, setUsers] = useState<User[]>([])
  const load = () => run(async () => {
    setDetail(await api<Detail>('GET', `/teams/${id}`))
    setUsers(await api<User[]>('GET', '/users'))
  })
  useEffect(() => { void load() }, [id])

  if (!detail) return <ErrorText code={error} />
  const { team, members, canManage } = detail

  async function change(action: () => Promise<unknown>) {
    if (await run(action)) await load()
  }
  function add(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const data = new FormData(e.currentTarget)
    void change(() => api('PUT', `/teams/${id}/members/${data.get('userId')}`, { role: data.get('role') }))
  }
  function rename(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const body = Object.fromEntries(new FormData(e.currentTarget))
    void change(() => api('PATCH', `/teams/${id}`, body))
  }
  async function remove() {
    if (!window.confirm(t('teams.confirmDelete', { name: team.name }))) return
    if (await run(() => api('DELETE', `/teams/${id}`))) navigate('/teams')
  }

  const byId = new Map(users.map((u) => [u.id, u]))
  const candidates = users.filter((u) => u.active && !members.some((m) => m.userId === u.id))

  return (
    <>
      <header className="page-head">
        <div>
          <Link className="back" to="/teams">{t('nav.teams')} /</Link>
          <h1>{team.name}</h1>
          {team.description && <p>{team.description}</p>}
        </div>
      </header>
      <ErrorText code={error} />
      <div className="table-panel">
        {members.length === 0 && <p className="empty">{t('teams.noMembers')}</p>}
        {members.length > 0 && (
          <table>
            <thead>
              <tr><th>{t('teams.members')}</th><th>{t('field.role')}</th><th>{t('time.local')}</th><th /></tr>
            </thead>
            <tbody>
              {members.map((m) => (
                <tr key={m.userId}>
                  <td><Person name={m.name} email={m.email} /></td>
                  <td><span className={m.role === 'manager' ? 'tag lead' : 'tag'}>{t(`role.${m.role}`)}</span></td>
                  <td>{byId.has(m.userId) && <LocalTime timeZone={byId.get(m.userId)!.timezone} />}</td>
                  <td className="actions">{canManage && (
                    <button className="quiet" onClick={() => void change(() => api('DELETE', `/teams/${id}/members/${m.userId}`))}>
                      {t('action.remove')}
                    </button>
                  )}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
      {canManage && candidates.length > 0 && (
        <section className="section">
          <h2>{t('teams.addMember')}</h2>
          <form onSubmit={add}>
            <label>{t('field.name')}
              <select name="userId" required>
                {candidates.map((u) => <option key={u.id} value={u.id}>{u.name}</option>)}
              </select>
            </label>
            <label>{t('field.role')}
              <select name="role" defaultValue="member">
                <option value="member">{t('role.member')}</option>
                <option value="manager">{t('role.manager')}</option>
              </select>
            </label>
            <button>{t('action.add')}</button>
          </form>
        </section>
      )}
      {canManage && (
        <section className="section">
          <h2>{t('teams.details')}</h2>
          <form key={team.id} onSubmit={rename}>
            <Field label={t('field.name')} name="name" defaultValue={team.name} />
            <Field label={t('field.description')} name="description" defaultValue={team.description} required={false} />
            <button>{t('action.save')}</button>
          </form>
        </section>
      )}
      {me.role === 'admin' && (
        <div className="section"><button className="danger" onClick={() => void remove()}>{t('teams.danger')}</button></div>
      )}
    </>
  )
}

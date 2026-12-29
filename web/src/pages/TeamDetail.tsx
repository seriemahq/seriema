import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate, useParams } from 'react-router-dom'
import { api, useAsync, type Member, type Team, type User } from '../api'
import { ErrorText, Field } from '../components/Field'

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

  return (
    <>
      <h1>{team.name}</h1>
      <p>{team.description}</p>
      <ErrorText code={error} />
      {canManage && (
        <form key={team.id} onSubmit={rename}>
          <Field label={t('field.name')} name="name" defaultValue={team.name} />
          <Field label={t('field.description')} name="description" defaultValue={team.description} required={false} />
          <button>{t('action.save')}</button>
        </form>
      )}
      <h2>{t('teams.members')}</h2>
      <table><tbody>
        {members.map((m) => (
          <tr key={m.userId}>
            <td>{m.name}</td><td>{m.email}</td><td>{t(`role.${m.role}`)}</td>
            <td>{canManage && (
              <button onClick={() => void change(() => api('DELETE', `/teams/${id}/members/${m.userId}`))}>
                {t('action.remove')}
              </button>
            )}</td>
          </tr>
        ))}
      </tbody></table>
      {canManage && (
        <form onSubmit={add}>
          <label>{t('teams.addMember')}
            <select name="userId" required>
              {users.filter((u) => u.active).map((u) => <option key={u.id} value={u.id}>{u.name}</option>)}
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
      )}
      {me.role === 'admin' && <button onClick={() => void remove()}>{t('action.delete')}</button>}
    </>
  )
}

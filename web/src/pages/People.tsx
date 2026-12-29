import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { ErrorText, Field } from '../components/Field'

export function People({ me }: { me: User }) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [users, setUsers] = useState<User[]>([])
  const [editing, setEditing] = useState<User>()
  const load = () => run(async () => setUsers(await api<User[]>('GET', '/users')))
  useEffect(() => { void load() }, [])
  const isAdmin = me.role === 'admin'

  async function create(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = e.currentTarget
    const body = { ...Object.fromEntries(new FormData(form)), timezone: me.timezone, language: me.language }
    if (await run(() => api('POST', '/users', body))) {
      form.reset()
      await load()
    }
  }
  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const { password, ...body } = Object.fromEntries(new FormData(e.currentTarget))
    if (await run(() => api('PATCH', `/users/${editing!.id}`, password ? { ...body, password } : body))) {
      setEditing(undefined)
      await load()
    }
  }
  async function toggle(u: User) {
    if (await run(() => api('PATCH', `/users/${u.id}`, { active: !u.active }))) await load()
  }

  return (
    <>
      <h1>{t('nav.people')}</h1>
      <ErrorText code={error} />
      <table>
        <thead><tr><th>{t('field.name')}</th><th>{t('field.email')}</th><th>{t('field.role')}</th><th /></tr></thead>
        <tbody>
          {users.map((u) => (
            <tr key={u.id}>
              <td>{u.name}{!u.active && ` (${t('people.inactive')})`}</td>
              <td>{u.email}</td>
              <td>{t(`role.${u.role}`)}</td>
              <td>{isAdmin && u.id !== me.id && (
                <>
                  <button onClick={() => setEditing(u)}>{t('action.edit')}</button>{' '}
                  <button onClick={() => void toggle(u)}>{t(u.active ? 'action.deactivate' : 'action.activate')}</button>
                </>
              )}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {editing && (
        <form key={editing.id} onSubmit={(e) => void save(e)}>
          <h2>{editing.email}</h2>
          <Field label={t('field.name')} name="name" defaultValue={editing.name} />
          <label>{t('field.role')}
            <select name="role" defaultValue={editing.role}>
              <option value="member">{t('role.member')}</option>
              <option value="admin">{t('role.admin')}</option>
            </select>
          </label>
          <Field label={t('field.newPassword')} name="password" type="password" minLength={10} required={false} autoComplete="new-password" />
          <button>{t('action.save')}</button>
          <button type="button" onClick={() => setEditing(undefined)}>{t('action.cancel')}</button>
        </form>
      )}
      {isAdmin && !editing && (
        <form onSubmit={(e) => void create(e)}>
          <h2>{t('people.new')}</h2>
          <Field label={t('field.name')} name="name" />
          <Field label={t('field.email')} name="email" type="email" />
          <Field label={t('field.password')} name="password" type="password" minLength={10} autoComplete="new-password" />
          <label>{t('field.role')}
            <select name="role" defaultValue="member">
              <option value="member">{t('role.member')}</option>
              <option value="admin">{t('role.admin')}</option>
            </select>
          </label>
          <button>{t('action.add')}</button>
        </form>
      )}
    </>
  )
}

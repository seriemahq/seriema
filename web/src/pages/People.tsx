import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { Modal } from '../components/Modal'
import { DayStrip, Person } from '../components/Person'

export function People({ me }: { me: User }) {
  const { t } = useTranslation()
  const { error, run, clear } = useAsync()
  const [users, setUsers] = useState<User[]>([])
  const [dialog, setDialog] = useState<User | 'new'>()
  const load = () => run(async () => setUsers(await api<User[]>('GET', '/users')))
  useEffect(() => { void load() }, [])
  const isAdmin = me.role === 'admin'
  const editing = dialog === 'new' ? undefined : dialog

  function close() {
    clear()
    setDialog(undefined)
  }
  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const { password, ...fields } = Object.fromEntries(new FormData(e.currentTarget))
    const ok = await run(() => editing
      ? api('PATCH', `/users/${editing.id}`, password ? { ...fields, password } : fields)
      : api('POST', '/users', { ...fields, password, timezone: me.timezone, language: me.language }))
    if (ok) {
      setDialog(undefined)
      await load()
    }
  }
  async function toggle(u: User) {
    if (await run(() => api('PATCH', `/users/${u.id}`, { active: !u.active }))) await load()
  }

  return (
    <>
      <div className="page-head">
        <h1>{t('nav.people')}</h1>
        <span className="count">{users.length}</span>
        {isAdmin && <button onClick={() => { clear(); setDialog('new') }}>{t('people.new')}</button>}
      </div>
      {!dialog && <ErrorText code={error} />}
      <div className="panel table-panel">
        <table>
          <thead>
            <tr><th>{t('field.name')}</th><th>{t('field.role')}</th><th>{t('time.local')}</th><th /></tr>
          </thead>
          <tbody>
            {users.map((u) => (
              <tr key={u.id} className={u.active ? undefined : 'inactive'}>
                <td><Person name={u.name} email={u.email} /></td>
                <td>
                  <span className={u.role === 'admin' ? 'tag lead' : 'tag'}>{t(`role.${u.role}`)}</span>{' '}
                  {!u.active && <span className="tag">{t('people.inactive')}</span>}
                </td>
                <td><DayStrip timeZone={u.timezone} /></td>
                <td className="actions">{isAdmin && u.id !== me.id && (
                  <>
                    <button className="quiet" onClick={() => { clear(); setDialog(u) }}>{t('action.edit')}</button>
                    <button className="quiet" onClick={() => void toggle(u)}>
                      {t(u.active ? 'action.deactivate' : 'action.activate')}
                    </button>
                  </>
                )}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {dialog && (
        <Modal title={editing ? editing.email : t('people.new')} onClose={close}>
          <form onSubmit={(e) => void save(e)}>
            <Field label={t('field.name')} name="name" defaultValue={editing?.name} />
            {!editing && <Field label={t('field.email')} name="email" type="email" />}
            <Field label={t(editing ? 'field.newPassword' : 'field.password')} name="password" type="password"
              minLength={10} required={!editing} autoComplete="new-password" />
            <label>{t('field.role')}
              <select name="role" defaultValue={editing?.role ?? 'member'}>
                <option value="member">{t('role.member')}</option>
                <option value="admin">{t('role.admin')}</option>
              </select>
            </label>
            <ErrorText code={error} />
            <div className="form-actions">
              <button type="button" className="quiet" onClick={close}>{t('action.cancel')}</button>
              <button>{t(editing ? 'action.save' : 'people.create')}</button>
            </div>
          </form>
        </Modal>
      )}
    </>
  )
}

import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { Icon } from '../components/Icon'
import { Menu } from '../components/Menu'
import { Modal } from '../components/Modal'
import { Select } from '../components/Select'
import { LocalTime, Person } from '../components/Person'
import { filterPeople } from '../filter'

export function People({ me }: { me: User }) {
  const { t } = useTranslation()
  const { error, run, clear } = useAsync()
  const [users, setUsers] = useState<User[]>([])
  const [dialog, setDialog] = useState<User | 'new'>()
  const [query, setQuery] = useState('')
  const [role, setRole] = useState<User['role'] | ''>('')
  const load = () => run(async () => setUsers(await api<User[]>('GET', '/users')))
  useEffect(() => { void load() }, [])
  const isAdmin = me.role === 'admin'
  const editing = dialog === 'new' ? undefined : dialog
  const shown = filterPeople(users, query, role)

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
      <header className="page-head">
        <h1>{t('nav.people')}</h1>
        {isAdmin && (
          <button onClick={() => { clear(); setDialog('new') }}><Icon name="plus" />{t('people.new')}</button>
        )}
      </header>
      <div className="tools">
        <div className="search">
          <Icon name="search" />
          <input type="search" value={query} onChange={(e) => setQuery(e.target.value)}
            placeholder={t('people.search')} aria-label={t('people.search')} />
        </div>
        <Select label={t('field.role')} hideLabel value={role} onChange={(v) => setRole(v as User['role'] | '')}
          options={[{ value: '', label: t('people.roleAll') }, { value: 'admin', label: t('role.admin') },
            { value: 'member', label: t('role.member') }]} />
        <span className="count" role="status">{t('people.count', { count: shown.length })}</span>
      </div>
      {!dialog && <ErrorText code={error} />}
      <div className="table-panel">
        <table>
          <thead>
            <tr><th>{t('field.name')}</th><th>{t('field.role')}</th><th>{t('nav.teams')}</th><th>{t('time.local')}</th><th /></tr>
          </thead>
          <tbody>
            {shown.map((u) => (
              <tr key={u.id} className={u.active ? undefined : 'inactive'}>
                <td><Person name={u.name} email={u.email} /></td>
                <td>
                  <span className={u.role === 'admin' ? 'tag lead' : 'tag'}>{t(`role.${u.role}`)}</span>{' '}
                  {!u.active && <span className="tag">{t('people.inactive')}</span>}
                </td>
                <td>{u.teams?.join(', ')}</td>
                <td><LocalTime timeZone={u.timezone} /></td>
                <td className="actions">{isAdmin && u.id !== me.id && (
                  <Menu label={t('people.actions', { name: u.name })}>
                    <button role="menuitem" onClick={() => { clear(); setDialog(u) }}>{t('action.edit')}</button>
                    <button role="menuitem" onClick={() => void toggle(u)}>
                      {t(u.active ? 'action.deactivate' : 'action.activate')}
                    </button>
                  </Menu>
                )}</td>
              </tr>
            ))}
          </tbody>
        </table>
        {users.length > 0 && shown.length === 0 && <p className="empty">{t('people.noMatch')}</p>}
      </div>
      {dialog && (
        <Modal title={editing ? editing.name : t('people.new')} subtitle={editing ? editing.email : t('people.newHint')} onClose={close}>
          <form onSubmit={(e) => void save(e)}>
            <Field label={t('field.name')} name="name" defaultValue={editing?.name} />
            {!editing && <Field label={t('field.email')} name="email" type="email" />}
            <Field label={t(editing ? 'field.newPassword' : 'field.password')} name="password" type="password"
              minLength={10} required={!editing} hint={t('field.passwordHint')} autoComplete="new-password" />
            <Select label={t('field.role')} name="role" defaultValue={editing?.role ?? 'member'}
              options={(['member', 'admin'] as const).map((r) => ({ value: r, label: t(`role.${r}`), hint: t(`roleHint.${r}`) }))} />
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

import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { api, useAsync, type Team, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { Icon } from '../components/Icon'
import { Modal } from '../components/Modal'
import { SearchBox, Star, useOrganize } from '../components/Organize'

export function Teams({ me }: { me: User }) {
  const { t } = useTranslation()
  const { error, run, clear } = useAsync()
  const [teams, setTeams] = useState<Team[]>()
  const [creating, setCreating] = useState(false)
  const organize = useOrganize()
  const load = () => run(async () => setTeams(await api<Team[]>('GET', '/teams')))
  useEffect(() => { void load() }, [])

  function close() {
    clear()
    setCreating(false)
  }
  async function create(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (await run(() => api('POST', '/teams', Object.fromEntries(new FormData(e.currentTarget))))) {
      setCreating(false)
      await load()
    }
  }

  return (
    <>
      <header className="page-head">
        <h1>{t('nav.teams')}</h1>
        {me.role === 'admin' && (
          <button onClick={() => { clear(); setCreating(true) }}><Icon name="plus" />{t('teams.new')}</button>
        )}
      </header>
      {!creating && <ErrorText code={error} />}
      {teams?.length === 0 && <p className="empty">{t('teams.empty')}</p>}
      {!!teams?.length && <div className="tools"><SearchBox organize={organize} /></div>}
      {!!teams?.length && (
        <ul className="teams">
          {organize.arrange(teams).map((team) => (
            <li key={team.id} className="starred">
              <Star organize={organize} kind="team" id={team.id} name={team.name} />
              <Link to={`/teams/${team.id}`}><strong>{team.name}</strong><span>{team.description}</span></Link>
            </li>
          ))}
        </ul>
      )}
      {creating && (
        <Modal title={t('teams.new')} onClose={close}>
          <form onSubmit={(e) => void create(e)}>
            <Field label={t('field.name')} name="name" />
            <Field label={t('field.description')} name="description" required={false} />
            <ErrorText code={error} />
            <div className="form-actions">
              <button type="button" className="quiet" onClick={close}>{t('action.cancel')}</button>
              <button>{t('teams.create')}</button>
            </div>
          </form>
        </Modal>
      )}
    </>
  )
}

import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { api, useAsync, type Team, type User } from '../api'
import { ErrorText, Field } from '../components/Field'

export function Teams({ me }: { me: User }) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [teams, setTeams] = useState<Team[]>([])
  const load = () => run(async () => setTeams(await api<Team[]>('GET', '/teams')))
  useEffect(() => { void load() }, [])

  async function create(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = e.currentTarget
    if (await run(() => api('POST', '/teams', Object.fromEntries(new FormData(form))))) {
      form.reset()
      await load()
    }
  }

  return (
    <>
      <h1>{t('nav.teams')}</h1>
      <ErrorText code={error} />
      <table><tbody>
        {teams.map((team) => (
          <tr key={team.id}><td><Link to={`/teams/${team.id}`}>{team.name}</Link></td><td>{team.description}</td></tr>
        ))}
      </tbody></table>
      {me.role === 'admin' && (
        <form onSubmit={(e) => void create(e)}>
          <h2>{t('teams.new')}</h2>
          <Field label={t('field.name')} name="name" />
          <Field label={t('field.description')} name="description" required={false} />
          <button>{t('action.add')}</button>
        </form>
      )}
    </>
  )
}

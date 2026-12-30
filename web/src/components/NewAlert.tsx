import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router-dom'
import { api, useAsync } from '../api'
import { ErrorText, Field } from './Field'
import { Modal } from './Modal'
import { Select } from './Select'

export function NewAlert({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { error, run } = useAsync()
  const [services, setServices] = useState<{ id: string; name: string; teamName: string }[]>([])
  const [chosen, setChosen] = useState<string[]>([])
  const [priority, setPriority] = useState('2')
  useEffect(() => { void run(async () => setServices(await api<typeof services>('GET', '/services/names'))) }, [])
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    await run(async () => {
      // One alert per service, each escalating on its own.
      const ids: string[] = []
      for (const serviceId of chosen) {
        const { id } = await api<{ id: string }>('POST', '/alerts', {
          serviceId, priority: Number(priority), title: form.get('title'), details: form.get('details'),
          playbookUrl: form.get('playbookUrl'), graphUrl: form.get('graphUrl'),
        })
        ids.push(id)
      }
      if (ids.length === 1) navigate(`/alerts/${ids[0]}`)
      else onClose()
    })
  }
  return (
    <Modal title={t('alerts.new')} onClose={onClose}>
      <form onSubmit={(e) => void submit(e)}>
        <fieldset className="choices">
          <legend>{t('alerts.services')}</legend>
          {services.length === 0 && <p className="hint">{t('alerts.choose')}</p>}
          {services.map((s) => (
            <label key={s.id}>
              <input type="checkbox" checked={chosen.includes(s.id)}
                onChange={(e) => setChosen(e.target.checked ? [...chosen, s.id] : chosen.filter((x) => x !== s.id))} />
              <span>{s.name} <small>{s.teamName || t('services.allTeams')}</small></span>
            </label>
          ))}
        </fieldset>
        <Field label={t('alerts.titleField')} name="title" maxLength={200} />
        <Field label={t('alerts.details')} name="details" required={false} maxLength={4000} />
        <Field label={t('alerts.playbookUrl')} name="playbookUrl" type="url" required={false} placeholder="https://…" maxLength={2000} />
        <Field label={t('alerts.graphUrl')} name="graphUrl" type="url" required={false} placeholder="https://…" maxLength={2000} />
        <Select label={t('alerts.priority')} value={priority} onChange={setPriority}
          options={[1, 2, 3, 4, 5].map((n) => ({ value: String(n), label: `P${n}` }))} />
        <ErrorText code={error} />
        <div className="form-actions">
          <button type="button" className="quiet" onClick={onClose}>{t('action.cancel')}</button>
          <button disabled={chosen.length === 0}>{t('alerts.open_new')}</button>
        </div>
      </form>
    </Modal>
  )
}

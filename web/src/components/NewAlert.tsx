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
  const [serviceId, setService] = useState('')
  const [priority, setPriority] = useState('2')
  useEffect(() => { void run(async () => setServices(await api<typeof services>('GET', '/services/names'))) }, [])
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    await run(async () => {
      const { id } = await api<{ id: string }>('POST', '/alerts', {
        serviceId, priority: Number(priority), title: form.get('title'), details: form.get('details'),
        playbookUrl: form.get('playbookUrl'), graphUrl: form.get('graphUrl'),
      })
      navigate(`/alerts/${id}`)
    })
  }
  return (
    <Modal title={t('alerts.new')} onClose={onClose}>
      <form onSubmit={(e) => void submit(e)}>
        <Select label={t('alerts.service')} value={serviceId} onChange={setService}
          options={[{ value: '', label: t('alerts.choose') }, ...services.map((s) => ({ value: s.id, label: `${s.name} · ${s.teamName}` }))]} />
        <Field label={t('alerts.titleField')} name="title" maxLength={200} />
        <Field label={t('alerts.details')} name="details" required={false} maxLength={4000} />
        <Field label={t('alerts.playbookUrl')} name="playbookUrl" type="url" required={false} placeholder="https://…" maxLength={2000} />
        <Field label={t('alerts.graphUrl')} name="graphUrl" type="url" required={false} placeholder="https://…" maxLength={2000} />
        <Select label={t('alerts.priority')} value={priority} onChange={setPriority}
          options={[1, 2, 3, 4, 5].map((n) => ({ value: String(n), label: `P${n}` }))} />
        <ErrorText code={error} />
        <div className="form-actions">
          <button type="button" className="quiet" onClick={onClose}>{t('action.cancel')}</button>
          <button disabled={!serviceId}>{t('alerts.open_new')}</button>
        </div>
      </form>
    </Modal>
  )
}

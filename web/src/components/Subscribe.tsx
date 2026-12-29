import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync } from '../api'
import { ErrorText, Field } from './Field'
import { Modal } from './Modal'
import { Select } from './Select'

/** A calendar address for one schedule. */
export function Subscribe({ scheduleId, scheduleName, onClose }: { scheduleId: string; scheduleName: string; onClose: () => void }) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [link, setLink] = useState('')
  const [reminder, setReminder] = useState('30')
  const [full, setFull] = useState(false)
  async function create(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const name = String(new FormData(e.currentTarget).get('name'))
    await run(async () => {
      const res = await api<{ path: string }>('POST', `/schedules/${scheduleId}/subscriptions`,
        { name, full, reminders: reminder ? [Number(reminder)] : [] })
      setLink(location.origin + res.path)
    })
  }
  return (
    <Modal title={t('subscribe.title')} subtitle={scheduleName} onClose={onClose}>
      {link ? (
        <>
          <p>{t('subscribe.copyNow')}</p>
          <code className="secret">{link}</code>
          <div className="form-actions">
            <button type="button" className="quiet" onClick={() => void navigator.clipboard.writeText(link)}>{t('keys.copy')}</button>
          </div>
        </>
      ) : (
        <form onSubmit={(e) => void create(e)}>
          <Field label={t('field.name')} name="name" defaultValue={scheduleName} maxLength={100} />
          <Select label={t('subscribe.reminder')} value={reminder} onChange={setReminder}
            options={[{ value: '', label: t('subscribe.none') }, ...[10, 30, 60, 1440].map((n) => ({ value: String(n), label: t(`subscribe.m${n}`) }))]} />
          <label className="switch">
            {t('subscribe.full')}
            <input type="checkbox" role="switch" checked={full} onChange={(e) => setFull(e.target.checked)} />
          </label>
          <ErrorText code={error} />
          <div className="form-actions"><button>{t('subscribe.create')}</button></div>
        </form>
      )}
    </Modal>
  )
}

import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync } from '../api'
import { ErrorText, Field } from './Field'
import { Select } from './Select'

type Notice = { id: string; provider: string; address: string; at: string; days: number[] }
const addressed = ['slack', 'telegram', 'email']
// 2027-01-03 is a Sunday, so day n of that week has weekday n.
const weekday = (day: number, language: string) =>
  new Intl.DateTimeFormat(language, { weekday: 'short', timeZone: 'UTC' }).format(Date.UTC(2027, 0, 3 + day))

/** Where to announce who is on call, and the Slack group that follows it. */
export function ScheduleNotices({ scheduleId }: { scheduleId: string }) {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [data, setData] = useState<{ notices: Notice[]; slackGroup: string }>()
  const [channels, setChannels] = useState<string[]>([])
  const [provider, setProvider] = useState('')
  const [when, setWhen] = useState('change')
  const [days, setDays] = useState([1, 2, 3, 4, 5])
  const [saved, setSaved] = useState(false)
  const load = () => run(async () => setData(await api('GET', `/schedules/${scheduleId}/notices`)))
  useEffect(() => {
    void load()
    void run(async () => {
      const list = [...new Set((await api<string[]>('GET', '/channels')).map((c) => (c === 'smtp' || c === 'resend' ? 'email' : c)))]
      setChannels(list.filter((c) => c !== 'twilio'))
      setProvider(list[0] ?? '')
    })
  }, [scheduleId])
  if (!data) return <ErrorText code={error} />

  async function add(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = e.currentTarget
    const values = new FormData(form)
    const body = { provider, address: String(values.get('address') ?? ''), at: when === 'time' ? String(values.get('at')) : '', days: when === 'time' ? days : [] }
    if (await run(() => api('POST', `/schedules/${scheduleId}/notices`, body))) {
      form.reset()
      await load()
    }
  }
  async function group(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setSaved(false)
    const value = String(new FormData(e.currentTarget).get('group'))
    setSaved(await run(() => api('PUT', `/schedules/${scheduleId}/slack-group`, { group: value })))
  }
  return (
    <>
      <section className="section" aria-labelledby="notices">
        <h2 id="notices">{t('handover.title')}</h2>
        <ErrorText code={error} />
        <ul className="contacts">
          {data.notices.map((n) => (
            <li key={n.id}>
              <span><strong>{t(`policy.channel_${n.provider}`)}</strong> {n.address}
                <small> {n.at ? `${n.days.map((d) => weekday(d, i18n.language)).join(', ')} · ${n.at}` : t('handover.change')}</small></span>
              <button className="danger" onClick={() => void run(() => api('DELETE', `/schedules/${scheduleId}/notices/${n.id}`)).then(load)}>
                {t('action.remove')}
              </button>
            </li>
          ))}
        </ul>
        {channels.length === 0 ? <p className="hint">{t('handover.noChannels')}</p> : (
          <form onSubmit={(e) => void add(e)}>
            <Select label={t('notify.channel')} value={provider} onChange={setProvider}
              options={channels.map((c) => ({ value: c, label: t(`policy.channel_${c}`) }))} />
            {addressed.includes(provider) && <Field label={t(`policy.address_${provider}`)} name="address" />}
            <Select label={t('handover.when')} value={when} onChange={setWhen}
              options={[{ value: 'change', label: t('handover.change') }, { value: 'time', label: t('handover.time') }]} />
            {when === 'time' && (
              <>
                <div className="days">
                  {[1, 2, 3, 4, 5, 6, 0].map((day) => (
                    <button key={day} type="button" className="day-toggle" aria-pressed={days.includes(day)}
                      onClick={() => setDays(days.includes(day) ? days.filter((d) => d !== day) : [...days, day])}>
                      {weekday(day, i18n.language)}
                    </button>
                  ))}
                </div>
                <Field label={t('handover.at')} name="at" type="time" defaultValue="09:00" />
              </>
            )}
            <button>{t('handover.add')}</button>
          </form>
        )}
      </section>
      <section className="section" aria-labelledby="group">
        <h2 id="group">{t('handover.group')}</h2>
        <p className="hint">{t('handover.groupHint')}</p>
        <form onSubmit={(e) => void group(e)}>
          <Field label={t('handover.groupId')} name="group" required={false} placeholder="S01ABC2DEF3" defaultValue={data.slackGroup} />
          {saved && <p role="status">{t('profile.saved')}</p>}
          <button>{t('action.save')}</button>
        </form>
      </section>
    </>
  )
}

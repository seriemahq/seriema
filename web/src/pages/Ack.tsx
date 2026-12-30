import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type AlertStatus } from '../api'
import { ErrorText } from '../components/Field'
import { Gate } from '../components/Gate'

type Linked = { title: string; serviceName: string; teamName: string; priority: number; status: AlertStatus; language: string }

export function Ack({ token }: { token: string }) {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [alert, setAlert] = useState<Linked>()
  const load = () => run(async () => {
    const a = await api<Linked>('GET', `/ack/${token}`)
    await i18n.changeLanguage(a.language)
    setAlert(a)
  })
  useEffect(() => { void load() }, [token])
  const act = async (action: 'ack' | 'close') => {
    if (await run(() => api('POST', `/ack/${token}/${action}`))) await load()
  }
  return (
    <Gate title={alert?.title ?? t('ack.title')}>
      <ErrorText code={error} />
      {alert && (
        <>
          <p><span className={`priority p${alert.priority}`}>P{alert.priority}</span> {alert.serviceName} · {alert.teamName || t('services.allTeams')}</p>
          <p><span className={`tag ${alert.status}`}>{t(`alerts.${alert.status}`)}</span></p>
          <div className="buttons">
            {alert.status === 'open' && <button onClick={() => void act('ack')}>{t('alerts.ack')}</button>}
            {alert.status !== 'closed' && <button className="quiet" onClick={() => void act('close')}>{t('alerts.close')}</button>}
          </div>
        </>
      )}
    </Gate>
  )
}

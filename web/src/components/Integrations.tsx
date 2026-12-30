import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type ApiKey, type General, type Policy, type Service, type Team } from '../api'
import { snippet, type KeyKind } from '../snippet'
import { ErrorText, Field } from './Field'
import { HeartbeatList, NewHeartbeat } from './Heartbeats'
import { Icon } from './Icon'
import { Modal } from './Modal'
import { LabelList, SearchBox, Star, useOrganize } from './Organize'
import { Select } from './Select'

const kinds: Record<KeyKind, string> = { alertmanager: 'Alertmanager', grafana: 'Grafana', generic: 'Webhook' }
type Open = { kind: 'service'; service?: Service } | { kind: 'key'; service: Service } | { kind: 'heartbeat'; service: Service }

export function Integrations() {
  const { t, i18n } = useTranslation()
  const { error, run, clear } = useAsync()
  const [services, setServices] = useState<Service[]>()
  const [teams, setTeams] = useState<Team[]>([])
  const [base, setBase] = useState(location.origin)
  const [policies, setPolicies] = useState<Policy[]>([])
  const [open, setOpen] = useState<Open>()
  const organize = useOrganize()
  const [required, setRequired] = useState<string[]>([])
  const [created, setCreated] = useState<{ key: string; kind: KeyKind }>()
  const load = () => run(async () => {
    setServices(await api<Service[]>('GET', '/services'))
    const list = await api<Team[]>('GET', '/teams')
    setTeams(list)
    setPolicies((await Promise.all(list.map((x) => api<Policy[]>('GET', `/teams/${x.id}/policies`)))).flat())
    const general = await api<General>('GET', '/settings')
    setBase(general.publicUrl || location.origin)
    setRequired(general.requiredLabels.split(',').filter(Boolean))
  })
  useEffect(() => { void load() }, [])
  if (!services) return <ErrorText code={error} />

  function show(next?: Open) {
    clear()
    setCreated(undefined)
    setOpen(next)
  }
  async function change(action: () => Promise<unknown>) {
    const ok = await run(action)
    if (ok) await load()
    return ok
  }
  async function saveService(e: FormEvent<HTMLFormElement>, service?: Service) {
    e.preventDefault()
    const form = Object.fromEntries(new FormData(e.currentTarget))
    const body = { ...form, labels: Object.fromEntries(required.map((k) => [k, String(form[`label.${k}`] ?? '')])) }
    if (await change(() => service ? api('PATCH', `/services/${service.id}`, body) : api('POST', '/services', body))) show()
  }
  async function createKey(e: FormEvent<HTMLFormElement>, service: Service) {
    e.preventDefault()
    const body = Object.fromEntries(new FormData(e.currentTarget)) as { name: string; kind: KeyKind }
    await change(async () => {
      const res = await api<{ key: string }>('POST', `/services/${service.id}/keys`, body)
      setCreated({ key: res.key, kind: body.kind })
    })
  }
  function revoke(k: ApiKey) {
    if (window.confirm(t('keys.confirmRevoke', { name: k.name }))) void change(() => api('DELETE', `/keys/${k.id}`))
  }
  function remove(s: Service) {
    if (window.confirm(t('services.confirmDelete', { name: s.name }))) void change(() => api('DELETE', `/services/${s.id}`))
  }
  const day = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })

  return (
    <>
      <div className="tools">
        <button disabled={teams.length === 0} onClick={() => show({ kind: 'service' })}>
          <Icon name="plus" />{t('services.new')}
        </button>
        {services.length > 0 && <SearchBox organize={organize} />}
      </div>
      {!open && <ErrorText code={error} />}
      {services.length === 0 && <p className="empty">{t('services.empty')}</p>}
      <div className="services">
        {organize.arrange(services).map((s) => (
          <article key={s.id} aria-label={s.name}>
            <header>
              <Star organize={organize} kind="service" id={s.id} name={s.name} />
              <div className="grow"><h2>{s.name}</h2><p className="hint">{s.teamName || t('services.allTeams')}</p></div>
              <div className="buttons">
                <button className="quiet" onClick={() => show({ kind: 'key', service: s })}>{t('keys.new')}</button>
                <button className="quiet" onClick={() => show({ kind: 'heartbeat', service: s })}>{t('heartbeat.new')}</button>
                <button className="quiet" onClick={() => show({ kind: 'service', service: s })}>{t('services.edit')}</button>
                <button className="quiet" onClick={() => remove(s)}>{t('services.delete')}</button>
              </div>
            </header>
            <LabelList organize={organize} kind="service" id={s.id} name={s.name} canEdit />
            {s.keys.length === 0 && s.heartbeats.length === 0 && <p className="warning">{t('notices.noSource')}</p>}
            {s.brokenPolicy && <p className="warning">{t('notices.brokenPolicy')}</p>}
            <div className="service-policy">
              <Select label={t('policy.of')} value={s.policyId ?? ''}
                onChange={(v) => void run(() => api('PUT', `/services/${s.id}/policy`, { policyId: v })).then(load)}
                options={[{ value: '', label: t(!s.hasSchedule ? 'policy.noneOption' : s.teamId ? 'policy.defaultOption' : 'policy.sharedDefaultOption') },
                  // A shared service may use the policy of any team, so the team is named.
                  ...policies.filter((p) => !s.teamId || p.teamId === s.teamId).map((p) => ({ value: p.id,
                    label: s.teamId ? p.name : `${teams.find((x) => x.id === p.teamId)?.name} · ${p.name}` }))]} />
              {!s.policyId && (s.hasSchedule
                ? <p>{t(s.teamId ? 'policy.default' : 'policy.sharedDefault')}</p>
                : <p className="warning">{t('policy.silent')}</p>)}
            </div>
            <div className="service-policy">
              <Select label={t('maintenance.title')} value={s.maintenanceUntil ? 'on' : '0'}
                onChange={(v) => { if (v !== 'on') void change(() => api('PUT', `/services/${s.id}/maintenance`, { hours: Number(v) })) }}
                options={[
                  ...(s.maintenanceUntil ? [{ value: 'on', label: t('maintenance.until', { time: day.format(new Date(s.maintenanceUntil)) }) }] : []),
                  { value: '0', label: t('maintenance.off') },
                  ...[1, 2, 4].map((n) => ({ value: String(n), label: t('maintenance.hours', { count: n }) }))]} />
              {s.maintenanceUntil && <p className="warning">{t('maintenance.on')}</p>}
            </div>
            <HeartbeatList service={s} onChange={() => void load()} />
            <ul>
              {s.keys.map((k) => (
                <li key={k.id}>
                  <strong>{k.name}</strong>
                  <span className="tag">{kinds[k.kind]}</span>
                  <code>srm_…{k.last4}</code>
                  <small>{k.lastUsedAt ? t('keys.lastUsed', { time: day.format(new Date(k.lastUsedAt)) }) : t('keys.neverUsed')}</small>
                  <button className="quiet" onClick={() => revoke(k)}>{t('keys.revoke')}</button>
                </li>
              ))}
            </ul>
          </article>
        ))}
      </div>

      {open?.kind === 'heartbeat' && (
        <NewHeartbeat service={open.service} base={base} onClose={() => show()} onCreated={() => void load()} />
      )}

      {open?.kind === 'service' && (
        <Modal title={open.service ? t('services.edit') : t('services.new')} onClose={() => show()}>
          <form onSubmit={(e) => void saveService(e, open.service)}>
            <Field label={t('field.name')} name="name" defaultValue={open.service?.name} />
            <Field label={t('field.description')} name="description" required={false} defaultValue={open.service?.description} />
            {!open.service && required.map((k) => <Field key={k} label={t('organize.required', { key: k })} name={`label.${k}`} />)}
            {!open.service && (
              <Select label={t('oncall.team')} name="teamId" defaultValue={teams[0]?.id}
                options={[...teams.map((team) => ({ value: team.id, label: team.name })),
                  { value: 'all', label: t('services.allTeams') }]} />
            )}
            <ErrorText code={error} />
            <div className="form-actions">
              <button type="button" className="quiet" onClick={() => show()}>{t('action.cancel')}</button>
              <button>{t('action.save')}</button>
            </div>
          </form>
        </Modal>
      )}

      {open?.kind === 'key' && (
        <Modal title={t('keys.new')} subtitle={open.service.name} onClose={() => show()}>
          {created ? (
            <>
              <p>{t('keys.copyNow')}</p>
              <code className="secret" data-testid="new-key">{created.key}</code>
              <pre className="snippet">{snippet(created.kind, base, created.key)}</pre>
              <div className="form-actions">
                <button type="button" className="quiet"
                  onClick={() => void navigator.clipboard.writeText(snippet(created.kind, base, created.key))}>
                  {t('keys.copy')}
                </button>
              </div>
            </>
          ) : (
            <form onSubmit={(e) => void createKey(e, open.service)}>
              <Field label={t('field.name')} name="name" />
              <Select label={t('keys.kind')} name="kind" defaultValue="alertmanager"
                options={Object.entries(kinds).map(([value, label]) => ({ value, label }))} />
              <ErrorText code={error} />
              <div className="form-actions"><button>{t('keys.create')}</button></div>
            </form>
          )}
        </Modal>
      )}
    </>
  )
}

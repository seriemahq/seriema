import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, type PersonRef, type Policy, type Schedule, type Step, type Target, type User } from '../api'
import { useSortable } from '../useSortable'
import { Field } from './Field'
import { Icon } from './Icon'
import { Select } from './Select'

type Row = Step & { key: string }
const addressed = ['slack', 'telegram', 'email']
const newRow = (): Row => ({ key: crypto.randomUUID(), waitMinutes: 15, targets: [] })

export function PolicyForm({ teamId, policy, onSave, onCancel }: {
  teamId: string; policy?: Policy; onSave: (p: Omit<Policy, 'id' | 'teamId'>) => void; onCancel: () => void
}) {
  const { t } = useTranslation()
  const [pending, setPending] = useState<{ key: string; provider: string; address: string }>()
  const [rows, setRows] = useState<Row[]>(() => policy?.steps.map((s) => ({ ...s, key: crypto.randomUUID() })) ?? [newRow()])
  const [schedules, setSchedules] = useState<Schedule[]>([])
  const [people, setPeople] = useState<PersonRef[]>([])
  const [channels, setChannels] = useState<string[]>([])
  useEffect(() => {
    void api<Schedule[]>('GET', `/teams/${teamId}/schedules`).then((list) => {
      setSchedules(list)
      // A new policy starts by calling whoever is on call.
      if (!policy && list[0]) {
        setRows((all) => (all.length === 1 && !all[0].targets.length ? [{ ...all[0], targets: [{ kind: 'schedule', id: list[0].id }] }] : all))
      }
    })
    void api<User[]>('GET', '/users').then((u) => setPeople(u.filter((x) => x.active)))
    void api<string[]>('GET', '/channels').then(setChannels)
  }, [teamId, policy])
  const sort = useSortable<HTMLOListElement>(rows.map((r) => r.key), (keys) => setRows(keys.map((k) => rows.find((r) => r.key === k)!)))
  const patch = (key: string, p: Partial<Row>) => setRows((all) => all.map((r) => (r.key === key ? { ...r, ...p } : r)))

  // One rotation alone: a layer of a schedule with more than one.
  const rotations = schedules.flatMap((s) => (s.layers.length < 2 ? [] : s.layers.map((l, i) => ({
    value: `rotation:${s.id}/${l.id}`, label: t('policy.rotation', { schedule: s.name, n: i + 1 }),
  }))))
  const label = (x: Target) =>
    x.kind === 'schedule' ? schedules.find((s) => s.id === x.id)?.name ?? '…'
      : x.kind === 'rotation' ? rotations.find((r) => r.value === `rotation:${x.id}`)?.label ?? '…'
      : x.kind === 'user' ? people.find((p) => p.id === x.id)?.name ?? '…'
        : `${t(`policy.channel_${x.provider}`)}${x.address ? ` ${x.address}` : ''}`
  const options = [
    ...schedules.map((s) => ({ value: `schedule:${s.id}`, label: `${t('policy.schedule')}: ${s.name}` })),
    ...rotations,
    ...people.map((p) => ({ value: `user:${p.id}`, label: p.name })),
    ...channels.map((c) => (c === 'smtp' || c === 'resend' ? 'email' : c))
      .filter((c, i, all) => all.indexOf(c) === i)
      .map((c) => ({ value: `channel:${c}`, label: t(`policy.channel_${c}`) })),
  ]
  const append = (row: Row, target: Target) => patch(row.key, { targets: [...row.targets, target] })
  function addTarget(row: Row, value: string) {
    const [kind, id] = value.split(':')
    if (!id) return
    if (kind !== 'channel') append(row, { kind: kind as Target['kind'], id })
    else if (addressed.includes(id)) setPending({ key: row.key, provider: id, address: '' })
    else append(row, { kind: 'channel', provider: id })
  }
  function addChannel(row: Row) {
    if (!pending?.address.trim()) return
    append(row, { kind: 'channel', provider: pending.provider, address: pending.address.trim() })
    setPending(undefined)
  }
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    onSave({ name: String(form.get('name')), repeat: Number(form.get('repeat')), steps: rows.map(({ targets, waitMinutes }) => ({ targets, waitMinutes })) })
  }

  return (
    <form onSubmit={submit}>
      <Field label={t('field.name')} name="name" defaultValue={policy?.name} />
      <ol className="steps" ref={sort.ref}>
        {rows.map((row, i) => (
          <li key={row.key}>
            <div className="step-head">
              <button type="button" className="icon-button grip" {...sort.handle(row.key)} aria-label={t('policy.move', { n: i + 1 })}><Icon name="grip" /></button>
              <strong>{t('policy.step', { n: i + 1 })}</strong>
            </div>
            <ul className="chips">
              {row.targets.map((x, j) => (
                <li key={j}>{label(x)}
                  <button type="button" className="icon-button" aria-label={t('action.remove')} onClick={() => patch(row.key, { targets: row.targets.filter((_, k) => k !== j) })}><Icon name="close" /></button>
                </li>
              ))}
            </ul>
            <Select label={t('policy.addTarget')} value="" onChange={(v) => addTarget(row, v)}
              options={[{ value: '', label: t('policy.choose') }, ...options]} />
            {pending?.key === row.key && (
              <div className="row">
                <Field label={t(`policy.address_${pending.provider}`)} value={pending.address} required={false} autoFocus
                  onChange={(e) => setPending({ ...pending, address: e.target.value })}
                  onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); addChannel(row) } }} />
                <button type="button" onClick={() => addChannel(row)}>{t('policy.addChannel')}</button>
                <button type="button" className="quiet" onClick={() => setPending(undefined)}>{t('action.cancel')}</button>
              </div>
            )}
            <Field label={t('policy.wait')} type="number" min={1} max={1440} value={row.waitMinutes}
              onChange={(e) => patch(row.key, { waitMinutes: Number(e.target.value) })} />
            {rows.length > 1 && <button type="button" className="danger" onClick={() => setRows(rows.filter((r) => r.key !== row.key))}>{t('policy.removeStep')}</button>}
          </li>
        ))}
      </ol>
      <button type="button" className="quiet" disabled={rows.length >= 10} onClick={() => setRows([...rows, newRow()])}>{t('policy.addStep')}</button>
      <Field label={t('policy.repeat')} name="repeat" type="number" min={0} max={9} defaultValue={policy?.repeat ?? 0} />
      <div className="form-actions">
        <button type="button" className="quiet" onClick={onCancel}>{t('action.cancel')}</button>
        <button>{t('action.save')}</button>
      </div>
    </form>
  )
}

import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type Policy } from '../api'
import { ErrorText } from './Field'
import { Icon } from './Icon'
import { Modal } from './Modal'
import { LabelList, SearchBox, Star, useOrganize } from './Organize'
import { PolicyForm } from './PolicyForm'

export function TeamPolicies({ teamId, canManage }: { teamId: string; canManage: boolean }) {
  const { t } = useTranslation()
  const { error, run, clear } = useAsync()
  const [list, setList] = useState<Policy[]>()
  const [open, setOpen] = useState<{ policy?: Policy }>()
  const organize = useOrganize()
  const load = () => run(async () => setList(await api<Policy[]>('GET', `/teams/${teamId}/policies`)))
  useEffect(() => { void load() }, [teamId])
  const done = async (action: () => Promise<unknown>) => {
    if (await run(action)) { setOpen(undefined); await load() }
  }
  return (
    <>
      <div className="tools">
        {!!list?.length && <SearchBox organize={organize} />}
        {canManage && <button className="end" onClick={() => { clear(); setOpen({}) }}><Icon name="plus" />{t('policy.new')}</button>}
      </div>
      {!open && <ErrorText code={error} />}
      {list?.length === 0 && <p className="empty">{t('policy.none')}</p>}
      <ul className="contacts">
        {organize.arrange(list ?? []).map((p) => (
          <li key={p.id}>
            <Star organize={organize} kind="policy" id={p.id} name={p.name} />
            <span><strong>{p.name}</strong> {t('policy.summary', { count: p.steps.length, repeat: p.repeat })}</span>
            <LabelList organize={organize} kind="policy" id={p.id} name={p.name} canEdit={canManage} />
            {canManage && <button className="quiet" onClick={() => { clear(); setOpen({ policy: p }) }}>{t('policy.edit')}</button>}
            {canManage && <button className="danger" onClick={() => window.confirm(t('policy.confirmDelete', { name: p.name })) && void done(() => api('DELETE', `/policies/${p.id}`))}>{t('action.delete')}</button>}
          </li>
        ))}
      </ul>
      {open && (
        <Modal title={open.policy ? open.policy.name : t('policy.new')} onClose={() => setOpen(undefined)}>
          <ErrorText code={error} />
          <PolicyForm teamId={teamId} policy={open.policy} onCancel={() => setOpen(undefined)}
            onSave={(body) => void done(() => open.policy
              ? api('PUT', `/policies/${open.policy.id}`, body)
              : api('POST', `/teams/${teamId}/policies`, body))} />
        </Modal>
      )}
    </>
  )
}

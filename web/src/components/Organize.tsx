import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync } from '../api'
import { plain } from '../filter'
import { parseLabels, printLabels, type Labels } from '../labels'
import { ErrorText } from './Field'
import { Modal } from './Modal'

type All = { favorites: string[]; labels: Record<string, Labels> }
export type Kind = 'team' | 'service' | 'schedule' | 'policy'

/** Favorites, labels and the search that uses both, for one list of things. */
export function useOrganize() {
  const { run } = useAsync()
  const [all, setAll] = useState<All>({ favorites: [], labels: {} })
  const [query, setQuery] = useState('')
  const reload = () => void run(async () => setAll(await api<All>('GET', '/organize')))
  useEffect(reload, [])
  const is = (id: string) => all.favorites.includes(id)
  return {
    query, setQuery, reload,
    isFavorite: is,
    labels: (id: string): Labels => all.labels[id] ?? {},
    toggle: (kind: Kind, id: string) =>
      void run(() => api('PUT', '/favorites', { kind, id, favorite: !is(id) })).then(reload),
    /** Keeps what matches the search by name or label, favorites first. */
    arrange<T extends { id: string; name: string }>(list: T[]): T[] {
      const wanted = plain(query.trim())
      return list
        .filter((x) => plain([x.name, ...Object.entries(all.labels[x.id] ?? {}).map(([k, v]) => `${k}=${v}`)].join(' ')).includes(wanted))
        .sort((a, b) => Number(is(b.id)) - Number(is(a.id)))
    },
  }
}
export type Organizer = ReturnType<typeof useOrganize>

export function SearchBox({ organize }: { organize: Organizer }) {
  const { t } = useTranslation()
  return (
    <input type="search" className="search" value={organize.query} aria-label={t('organize.search')}
      placeholder={t('organize.search')} onChange={(e) => organize.setQuery(e.target.value)} />
  )
}

export function Star({ organize, kind, id, name }: { organize: Organizer; kind: Kind; id: string; name: string }) {
  const { t } = useTranslation()
  const on = organize.isFavorite(id)
  return (
    <button type="button" className="icon-button star" aria-pressed={on} title={t(on ? 'organize.unfavorite' : 'organize.favorite', { name })}
      aria-label={t(on ? 'organize.unfavorite' : 'organize.favorite', { name })} onClick={() => organize.toggle(kind, id)}>
      {on ? '★' : '☆'}
    </button>
  )
}

/** The labels of one thing, with a way to change them when allowed. */
export function LabelList({ organize, kind, id, name, canEdit }: {
  organize: Organizer; kind: Exclude<Kind, 'team'>; id: string; name: string; canEdit: boolean
}) {
  const { t } = useTranslation()
  const { error, run, clear } = useAsync()
  const [editing, setEditing] = useState(false)
  const labels = organize.labels(id)
  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const next = parseLabels(String(new FormData(e.currentTarget).get('labels')))
    if (await run(() => api('PUT', `/labels/${kind}/${id}`, { labels: next }))) {
      setEditing(false)
      organize.reload()
    }
  }
  return (
    <div className="marks">
      <ul className="label-chips">{Object.entries(labels).map(([k, v]) => <li key={k}><span>{k}</span>{v}</li>)}</ul>
      {canEdit && (
        <button type="button" className="quiet small" onClick={() => { clear(); setEditing(true) }}>{t('organize.labels')}</button>
      )}
      {editing && (
        <Modal title={t('organize.labels')} subtitle={name} onClose={() => setEditing(false)}>
          <form onSubmit={(e) => void save(e)}>
            <label className="area">
              {t('organize.labelsHint')}
              <textarea name="labels" rows={5} defaultValue={printLabels(labels)} placeholder={'env=prod\ntier=1'} />
            </label>
            <ErrorText code={error} />
            <div className="form-actions">
              <button type="button" className="quiet" onClick={() => setEditing(false)}>{t('action.cancel')}</button>
              <button>{t('action.save')}</button>
            </div>
          </form>
        </Modal>
      )}
    </div>
  )
}

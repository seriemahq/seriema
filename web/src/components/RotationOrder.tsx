import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { PersonRef } from '../api'
import { plain } from '../filter'
import { color } from '../timeline'
import { useSortable } from '../useSortable'
import { Icon } from './Icon'

type Props = { members: PersonRef[]; value: string[]; onChange: (ids: string[]) => void }

/** Who takes turns, in order: drag to sort, one click to add. */
export function RotationOrder({ members, value, onChange }: Props) {
  const { t } = useTranslation()
  const [query, setQuery] = useState('')
  const { ref: list, dragging, handle } = useSortable<HTMLOListElement>(value, onChange)

  const names = new Map(members.map((m) => [m.id, m.name]))
  const available = members.filter((m) => !value.includes(m.id))
  const shown = available.filter((m) => plain(m.name).includes(plain(query.trim())))

  return (
    <div className="rotation">
      <span className="select-label">{t('schedules.participants')}</span>
      {value.length > 0 && <p className="hint">{t('schedules.dragHint')}</p>}
      <ol ref={list} aria-label={t('schedules.participants')}>
        {value.map((id, i) => {
          const name = names.get(id) ?? `#${id.slice(-4)}`
          return (
            <li key={id} className={id === dragging ? 'dragging' : undefined}>
              <button type="button" className="handle" {...handle(id)}
                aria-label={t('schedules.reorder', { name, n: i + 1, total: value.length })}>
                <Icon name="grip" />
                <span className="position">{i + 1}</span>
                <span className="dot" style={{ background: color(id) }} />
                <span className="name">{name}</span>
                {i === 0 && <span className="tag lead">{t('schedules.first')}</span>}
              </button>
              <button type="button" className="icon-button" onClick={() => onChange(value.filter((x) => x !== id))}
                aria-label={t('schedules.removePerson', { name })}><Icon name="close" /></button>
            </li>
          )
        })}
      </ol>
      {available.length > 0 && (
        <div className="available">
          <span className="hint">{t('schedules.addPerson')}</span>
          {available.length > 8 && (
            <input type="search" value={query} onChange={(e) => setQuery(e.target.value)}
              placeholder={t('select.search')} aria-label={t('select.search')}
              onKeyDown={(e) => { if (e.key === 'Enter') e.preventDefault() }} />
          )}
          <div className="chips">
            {shown.map((m) => (
              <button key={m.id} type="button" className="quiet" onClick={() => onChange([...value, m.id])}
                aria-label={t('schedules.addName', { name: m.name })}><Icon name="plus" />{m.name}</button>
            ))}
            {available.length > 1 && (
              <button type="button" className="link" onClick={() => onChange([...value, ...available.map((m) => m.id)])}>
                {t('schedules.addAll')}
              </button>
            )}
          </div>
        </div>
      )}
    </div>
  )
}

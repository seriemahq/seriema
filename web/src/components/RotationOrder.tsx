import { useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { useTranslation } from 'react-i18next'
import type { PersonRef } from '../api'
import { plain } from '../filter'
import { move } from '../order'
import { color } from '../timeline'
import { Icon } from './Icon'

type Props = { members: PersonRef[]; value: string[]; onChange: (ids: string[]) => void }

/** Who takes turns, in order: drag to sort, one click to add. */
export function RotationOrder({ members, value, onChange }: Props) {
  const { t } = useTranslation()
  const [dragging, setDragging] = useState('')
  const [query, setQuery] = useState('')
  const list = useRef<HTMLOListElement>(null)
  const refocus = useRef('')
  // The drag listeners live on window and need the current order.
  const latest = useRef({ value, onChange })
  latest.current = { value, onChange }

  const names = new Map(members.map((m) => [m.id, m.name]))
  const available = members.filter((m) => !value.includes(m.id))
  const shown = available.filter((m) => plain(m.name).includes(plain(query.trim())))

  useEffect(() => {
    if (!dragging) return
    const over = (e: PointerEvent) => {
      const { value, onChange } = latest.current
      const rows = [...list.current!.children].map((li) => li.getBoundingClientRect())
      const found = rows.findIndex((r) => e.clientY < r.bottom)
      const to = found < 0 ? rows.length - 1 : found
      const from = value.indexOf(dragging)
      if (to !== from) onChange(move(value, from, to))
    }
    const stop = () => setDragging('')
    window.addEventListener('pointermove', over)
    window.addEventListener('pointerup', stop)
    window.addEventListener('pointercancel', stop)
    return () => {
      window.removeEventListener('pointermove', over)
      window.removeEventListener('pointerup', stop)
      window.removeEventListener('pointercancel', stop)
    }
  }, [dragging])

  // Moving a row in the page drops the focus; give it back after a key press.
  useEffect(() => {
    if (!refocus.current) return
    list.current?.querySelector<HTMLElement>(`[data-id="${refocus.current}"]`)?.focus()
    refocus.current = ''
  }, [value])

  function keys(e: KeyboardEvent, index: number) {
    const by = e.key === 'ArrowUp' ? -1 : e.key === 'ArrowDown' ? 1 : 0
    if (!by) return
    e.preventDefault()
    refocus.current = value[index]
    onChange(move(value, index, index + by))
  }

  return (
    <div className="rotation">
      <span className="select-label">{t('schedules.participants')}</span>
      {value.length > 0 && <p className="hint">{t('schedules.dragHint')}</p>}
      <ol ref={list} aria-label={t('schedules.participants')}>
        {value.map((id, i) => {
          const name = names.get(id) ?? `#${id.slice(-4)}`
          return (
            <li key={id} className={id === dragging ? 'dragging' : undefined}>
              <button type="button" className="handle" data-id={id}
                aria-label={t('schedules.reorder', { name, n: i + 1, total: value.length })}
                onKeyDown={(e) => keys(e, i)}
                onPointerDown={(e) => { if (e.button === 0) { e.preventDefault(); e.currentTarget.focus(); setDragging(id) } }}>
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

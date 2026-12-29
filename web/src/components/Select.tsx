import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { plain } from '../filter'
import { Icon } from './Icon'

export type Option = { value: string; label: string; hint?: string }

type Props = {
  label: string
  options: Option[]
  /** Name under which a surrounding form receives the value. */
  name?: string
  value?: string
  defaultValue?: string
  onChange?: (value: string) => void
  /** Show only the control; the label is still announced. */
  hideLabel?: boolean
}

/** A listbox picker, with a search box when the list is long. */
export function Select({ label, options, name, value, defaultValue, onChange, hideLabel }: Props) {
  const { t } = useTranslation()
  const id = useId()
  const [own, setOwn] = useState(defaultValue ?? options[0]?.value ?? '')
  const [open, setOpen] = useState(false)
  const [up, setUp] = useState(false)
  const [query, setQuery] = useState('')
  const [active, setActive] = useState(0)
  const button = useRef<HTMLButtonElement>(null)
  const list = useRef<HTMLUListElement>(null)

  const current = value ?? own
  const selected = options.find((o) => o.value === current)
  const searchable = options.length > 10
  const shown = options.filter((o) => plain(o.label).includes(plain(query.trim())))
  const activeId = open && shown[active] ? `${id}-${active}` : undefined

  useEffect(() => {
    if (activeId) list.current?.querySelector(`[id="${activeId}"]`)?.scrollIntoView({ block: 'nearest' })
  }, [activeId])

  function show() {
    const box = button.current!.getBoundingClientRect()
    setUp(window.innerHeight - box.bottom < 300 && box.top > window.innerHeight - box.bottom)
    setQuery('')
    setActive(Math.max(0, options.findIndex((o) => o.value === current)))
    setOpen(true)
  }
  function hide() {
    setOpen(false)
    button.current?.focus()
  }
  function choose(next: string) {
    setOwn(next)
    onChange?.(next)
    hide()
  }
  function keys(e: KeyboardEvent) {
    if (!open) {
      if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(e.key)) {
        e.preventDefault()
        show()
      }
      return
    }
    const moves: Record<string, number> = { ArrowDown: active + 1, ArrowUp: active - 1, Home: 0, End: shown.length - 1 }
    if (e.key in moves) {
      e.preventDefault()
      setActive(Math.min(Math.max(moves[e.key], 0), shown.length - 1))
    } else if (e.key === 'Enter' || (e.key === ' ' && !searchable)) {
      e.preventDefault()
      if (shown[active]) choose(shown[active].value)
    } else if (e.key === 'Escape') {
      // Keeps a surrounding dialog open.
      e.preventDefault()
      hide()
    } else if (e.key === 'Tab') {
      setOpen(false)
    }
  }

  return (
    <div className="select" onBlur={(e) => { if (!e.currentTarget.contains(e.relatedTarget)) setOpen(false) }}>
      <span id={`${id}-label`} className={hideLabel ? 'sr-only' : 'select-label'}>{label}</span>
      {name && <input type="hidden" name={name} value={current} />}
      <div className="select-box">
        <button ref={button} type="button" role="combobox" className="select-trigger" aria-labelledby={`${id}-label`}
          aria-haspopup="listbox" aria-expanded={open} aria-controls={open ? `${id}-list` : undefined}
          aria-activedescendant={searchable ? undefined : activeId} onKeyDown={keys}
          onClick={() => { button.current?.focus(); if (open) setOpen(false); else show() }}>
          <span>{selected?.label}</span>
          <Icon name="chevron" />
        </button>
        {open && (
          <div className={up ? 'select-popup up' : 'select-popup'}>
            {searchable && (
              <input type="search" autoFocus value={query} placeholder={t('select.search')}
                aria-label={t('select.search')} aria-controls={`${id}-list`} aria-activedescendant={activeId}
                onChange={(e) => { setQuery(e.target.value); setActive(0) }} onKeyDown={keys} />
            )}
            <ul ref={list} id={`${id}-list`} role="listbox" aria-labelledby={`${id}-label`}>
              {shown.map((o, i) => (
                <li key={o.value} id={`${id}-${i}`} role="option" aria-selected={o.value === current}
                  className={i === active ? 'active' : undefined}
                  onMouseMove={() => setActive(i)} onMouseDown={(e) => e.preventDefault()} onClick={() => choose(o.value)}>
                  <span>{o.label}{o.hint && <small>{o.hint}</small>}</span>
                  {o.value === current && <Icon name="check" />}
                </li>
              ))}
            </ul>
            {shown.length === 0 && <p>{t('select.none')}</p>}
          </div>
        )}
      </div>
    </div>
  )
}

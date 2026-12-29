import { useEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import { move } from './order'

/**
 * Drag and arrow-key sorting. Put ref on the element whose children are the
 * items, in the order of ids, and spread handle(id) on each item's grip.
 */
export function useSortable<T extends HTMLElement>(ids: string[], onChange: (ids: string[]) => void) {
  const ref = useRef<T>(null)
  const [dragging, setDragging] = useState('')
  const refocus = useRef('')
  // The drag listeners live on window and need the current order.
  const latest = useRef({ ids, onChange })
  latest.current = { ids, onChange }

  useEffect(() => {
    if (!dragging) return
    const over = (e: globalThis.PointerEvent) => {
      const { ids, onChange } = latest.current
      const from = ids.indexOf(dragging)
      // Counting the other items above the pointer stays stable with uneven heights.
      const to = [...ref.current!.children].filter((child, i) => {
        const box = child.getBoundingClientRect()
        return i !== from && e.clientY > box.top + box.height / 2
      }).length
      if (to !== from) onChange(move(ids, from, to))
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

  // Moving an item in the page drops the focus; give it back after a key press.
  useEffect(() => {
    if (!refocus.current) return
    ref.current?.querySelector<HTMLElement>(`[data-sort="${refocus.current}"]`)?.focus()
    refocus.current = ''
  }, [ids.join()])

  const handle = (id: string) => ({
    'data-sort': id,
    onPointerDown: (e: PointerEvent<HTMLElement>) => {
      if (e.button !== 0) return
      e.preventDefault()
      e.currentTarget.focus()
      setDragging(id)
    },
    onKeyDown: (e: KeyboardEvent) => {
      const by = e.key === 'ArrowUp' ? -1 : e.key === 'ArrowDown' ? 1 : 0
      if (!by) return
      e.preventDefault()
      refocus.current = id
      const from = ids.indexOf(id)
      onChange(move(ids, from, from + by))
    },
  })

  return { ref, dragging, handle }
}

import { useEffect, useState } from 'react'
import { applyTheme, savedTheme, type Theme } from './theme'

const changed = 'seriema:theme'

/** The theme, kept the same in every control that shows it. */
export function useTheme(): [Theme, (t: Theme) => void] {
  const [theme, setTheme] = useState(savedTheme)
  useEffect(() => {
    const sync = () => setTheme(savedTheme())
    window.addEventListener(changed, sync)
    return () => window.removeEventListener(changed, sync)
  }, [])
  return [theme, (next) => { applyTheme(next); window.dispatchEvent(new Event(changed)) }]
}

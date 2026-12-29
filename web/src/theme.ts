export const themes = ['light', 'dark', 'system'] as const
export type Theme = (typeof themes)[number]

export const savedTheme = (): Theme => themes.find((t) => t === localStorage.getItem('theme')) ?? 'system'

/** Remembers the choice in this browser; "system" follows the device. */
export function applyTheme(theme: Theme) {
  localStorage.setItem('theme', theme)
  if (theme === 'system') delete document.documentElement.dataset.theme
  else document.documentElement.dataset.theme = theme
}

import { siDiscord, siResend, siRocketdotchat, siTelegram } from 'simple-icons'
import type { ProviderKind } from '../api'

const brands: Partial<Record<ProviderKind, { path: string; hex: string }>> = {
  telegram: siTelegram, resend: siResend, discord: siDiscord, rocketchat: siRocketdotchat,
}

// SMTP and webhook are protocols, not brands.
const generic: Partial<Record<ProviderKind, string>> = {
  smtp: 'M3 6h18v12H3zM3 7l9 7 9-7',
  webhook: 'M10 14a4 4 0 0 0 6 0l3-3a4 4 0 0 0-6-6l-1 1M14 10a4 4 0 0 0-6 0l-3 3a4 4 0 0 0 6 6l1-1',
}

// simple-icons does not carry these two, so they get their initial.
const initials: Partial<Record<ProviderKind, { letter: string; color: string }>> = {
  slack: { letter: 'S', color: '#4A154B' }, teams: { letter: 'T', color: '#4B53BC' },
}

export function ProviderLogo({ kind }: { kind: ProviderKind }) {
  const brand = brands[kind]
  const initial = initials[kind]
  return (
    <span className="logo" aria-hidden="true" style={initial && { background: initial.color, color: '#fff' }}>
      {brand && <svg viewBox="0 0 24 24" fill={`#${brand.hex}`}><path d={brand.path} /></svg>}
      {generic[kind] && <svg className="line" viewBox="0 0 24 24"><path d={generic[kind]} /></svg>}
      {initial?.letter}
    </span>
  )
}

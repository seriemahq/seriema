import { siDiscord, siResend, siRocketdotchat, siTelegram } from 'simple-icons'
import type { ProviderKind } from '../api'

export const providerNames: Record<ProviderKind, string> = { slack: 'Slack', telegram: 'Telegram', smtp: 'SMTP', resend: 'Resend', discord: 'Discord', rocketchat: 'Rocket.Chat', teams: 'Teams', webhook: 'Webhook', twilio: 'Twilio' }

const brands: Partial<Record<ProviderKind, { path: string; hex: string }>> = {
  telegram: siTelegram, resend: siResend, discord: siDiscord, rocketchat: siRocketdotchat,
}

// SMTP and webhook are protocols, not brands.
const generic: Partial<Record<ProviderKind, string>> = {
  twilio: 'M5 4h4l2 5-2.5 1.5a11 11 0 0 0 5 5L15 13l5 2v4a2 2 0 0 1-2 2A16 16 0 0 1 3 6a2 2 0 0 1 2-2',
  smtp: 'M3 6h18v12H3zM3 7l9 7 9-7',
  webhook: 'M10 14a4 4 0 0 0 6 0l3-3a4 4 0 0 0-6-6l-1 1M14 10a4 4 0 0 0-6 0l-3 3a4 4 0 0 0 6 6l1-1',
}

// simple-icons does not carry these two; the files are in public/providers.
const images: Partial<Record<ProviderKind, string>> = {
  slack: '/providers/slack.png', teams: '/providers/teams.webp',
}

export function ProviderLogo({ kind }: { kind: ProviderKind }) {
  const brand = brands[kind]
  return (
    <span className="logo" aria-hidden="true">
      {brand && <svg viewBox="0 0 24 24" fill={`#${brand.hex}`}><path d={brand.path} /></svg>}
      {generic[kind] && <svg className="line" viewBox="0 0 24 24"><path d={generic[kind]} /></svg>}
      {images[kind] && <img src={images[kind]} alt="" />}
    </span>
  )
}

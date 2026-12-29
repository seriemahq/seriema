import { useTranslation } from 'react-i18next'
import type { ProviderKind } from '../api'

/** What makes each provider's dialog its own. */
export const looks: Record<ProviderKind, { color: string; secret: string; to?: string; link?: string }> = {
  slack: { color: '#4A154B', secret: 'xoxb-…', to: '#plantao', link: 'https://api.slack.com/apps' },
  telegram: { color: '#26A5E4', secret: '123456789:AA…', to: '-1001234567890', link: 'https://t.me/BotFather' },
  smtp: { color: '#64748B', secret: '••••••••', to: 'ana@example.com' },
  resend: { color: '#111111', secret: 're_…', to: 'ana@example.com', link: 'https://resend.com/api-keys' },
  discord: { color: '#5865F2', secret: 'https://discord.com/api/webhooks/…' },
  rocketchat: { color: '#F5455C', secret: 'https://chat.example.com/hooks/…' },
  teams: { color: '#4B53BC', secret: 'https://….logic.azure.com/…' },
  webhook: { color: '#0F766E', secret: '••••••••' },
  twilio: { color: '#F22F46', secret: '••••••••', to: '+5511999998888', link: 'https://console.twilio.com' },
}

const example = `POST https://example.com/alerts
X-Seriema-Signature: sha256=<HMAC-SHA256>

{"subject": "…", "text": "…"}`

export function ProviderGuide({ kind }: { kind: ProviderKind }) {
  const { t } = useTranslation()
  const { link } = looks[kind]
  // A webhook has nothing to obtain; what matters is what it will receive.
  if (kind === 'webhook') {
    return (
      <div className="guide">
        <strong>{t('provider.receives')}</strong>
        <pre>{example}</pre>
      </div>
    )
  }
  return (
    <div className="guide">
      <strong>{t('provider.howto')}</strong>
      <ol aria-label={t('provider.howto')}>
        {[1, 2, 3].map((n) => <li key={n}>{t(`provider.step_${kind}_${n}`)}</li>)}
      </ol>
      {link && <a href={link} target="_blank" rel="noreferrer noopener">{link.replace('https://', '')} ↗</a>}
      {kind === 'twilio' && <p className="hint">{t('provider.twilioUrl', { url: `${location.origin}/api/twilio/sms` })}</p>}
    </div>
  )
}

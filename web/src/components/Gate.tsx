import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Brand } from './Layout'
import { DayStrip } from './Person'

export function Gate({ title, children }: { title: string; children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <div className="gate">
      <aside>
        <Brand />
        <p>{t('brand.tagline')}</p>
        <DayStrip timeZone={Intl.DateTimeFormat().resolvedOptions().timeZone} />
      </aside>
      <main>
        <h1>{title}</h1>
        {children}
      </main>
    </div>
  )
}

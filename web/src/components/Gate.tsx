import type { ReactNode } from 'react'
import { Brand } from './Layout'

export function Gate({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="gate">
      <Brand />
      <main>
        <h1>{title}</h1>
        {children}
      </main>
    </div>
  )
}

import type { InputHTMLAttributes } from 'react'
import { useTranslation } from 'react-i18next'

export function Field({ label, ...input }: { label: string } & InputHTMLAttributes<HTMLInputElement>) {
  return <label>{label}<input required {...input} /></label>
}

export function ErrorText({ code }: { code: string }) {
  const { t } = useTranslation()
  return code ? <p role="alert" className="error">{t(`error.${code}`)}</p> : null
}

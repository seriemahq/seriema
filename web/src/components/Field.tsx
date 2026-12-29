import { useId, type InputHTMLAttributes } from 'react'
import { useTranslation } from 'react-i18next'

export function Field({ label, hint, ...input }: { label: string; hint?: string } & InputHTMLAttributes<HTMLInputElement>) {
  const id = useId()
  return (
    <div className="field">
      <label>{label}<input required aria-describedby={hint ? id : undefined} {...input} /></label>
      {hint && <small id={id}>{hint}</small>}
    </div>
  )
}

export function ErrorText({ code }: { code: string }) {
  const { t } = useTranslation()
  return code ? <p role="alert" className="error">{t(`error.${code}`)}</p> : null
}

import type { SchemeOption } from './types'

type SchemeSelectProps = {
  value: string
  options: readonly SchemeOption[]
  onChange: (code: string) => void
}

export function SchemeSelect({ value, options, onChange }: SchemeSelectProps) {
  return (
    <label>
      Scheme{' '}
      <select value={value} onChange={(e) => onChange(e.target.value)}>
        {options.map((s) => (
          <option key={s.code} value={s.code}>
            {s.label}
          </option>
        ))}
      </select>
    </label>
  )
}
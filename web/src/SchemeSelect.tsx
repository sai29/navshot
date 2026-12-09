import type { SchemeOption } from './types'

type SchemeSelectProps = {
  value: string
  options: readonly SchemeOption[]
  onChange: (code: string) => void
}

export function SchemeSelect({ value, options, onChange }: SchemeSelectProps) {
  return (
    <div className="horizons" role="group" aria-label="Horizon">
      {options.map((option) => (
        <button
          key={option.code}
          type="button"
          className={option.code === value ? 'horizon active' : 'horizon'}
          onClick={() => onChange(option.code)}
        >
          {option.label}
        </button>
      ))}
    </div>
  )
}
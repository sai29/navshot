import { useEffect, useState } from 'react'
import { queryParquet } from './queryParquet'
import { SchemeSelect } from './SchemeSelect'
import { ReturnsChart } from './ReturnChart'
import type { ReturnPoint } from './types'

const SCHEMES = [
  { code: '119063', label: '119063' },
  { code: '100033', label: '100033' },
  { code: '100034', label: '100034' },
  { code: '120716', label: '120716' },
] as const

export default function App() {
  const [scheme, setScheme] = useState('120716')
  const [rows, setRows] = useState<ReturnPoint[] | null>(null)
  const [err, setErr] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    async function load() {
      setRows(null)
      setErr(null)
      try {
        const data = await queryParquet(scheme)
        if (!cancelled) setRows(data)
      } catch (e) {
        if (!cancelled) setErr(String(e))
      }
    }
    load()
    return () => {
      cancelled = true
    }
  }, [scheme])

  if (err) return <pre> error: {err}</pre>
  if (!rows) return <p>loading duckdb...</p>
  return (
    <div style={{ padding: 24, fontFamily: 'sans-serif' }}>
      <h1>navshot</h1>
      
      <SchemeSelect value={scheme} options={SCHEMES} onChange={setScheme} />

      <p>Scheme {scheme} - 1Y rolling return (%)</p>
      
      {err && <pre>error: {err}</pre>}
      {!err && !rows && <p>loading duckdb...</p>}
      {rows && <ReturnsChart data={rows} />}

    </div>
  )
}
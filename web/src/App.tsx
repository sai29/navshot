import { useEffect, useState } from 'react'
import { queryParquet } from './queryParquet'
import { SchemeSelect } from './SchemeSelect'
import { ReturnsChart } from './ReturnChart'
import { FundSearch } from './FundSearch'
import type { ReturnPoint, Horizon } from './types'

const HORIZONS: { code: Horizon; label: string}[] = [
  { code: 'ret_1m', label: '1M'},
  { code: 'ret_3m', label: '3M'},
  { code: 'ret_6m', label: '6M'},
  { code: 'ret_1y', label: '1Y'},

]

export default function App() {
  const [scheme, setScheme] = useState('120716')
  const [name, setName] = useState('UTI Nifty 50 Index Fund — Growth Option — Direct')
  const [horizon, setHorizon] = useState<Horizon>('ret_1y')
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

  const chartRows = (rows ?? []).flatMap((r) => {
    const ret = r[horizon]
    return ret == null ? [] : [{ date: r.date, ret}]
  })


  return (
    <main className="page">
      <header className="top">
        <div>
          <p className="brand">navshot</p>
          <h1>{name}</h1>
        </div>
        <SchemeSelect
          value={horizon}
          options={HORIZONS}
          onChange={(code) => setHorizon(code as Horizon)}
        />
      </header>
  
      <FundSearch onSelect={(code, fundName) => {
        setScheme(code)
        setName(fundName)
      }} />
  
      <section className="card">
        <p className="kicker">
          {HORIZONS.find((h) => h.code === horizon)?.label} rolling return (%)
        </p>
        {err && <p className="error">{err}</p>}
        {!err && !rows && <p className="muted">Loading chart…</p>}
        {rows && chartRows.length === 0 && <p className="muted">No history for this horizon yet.</p>}
        {rows && chartRows.length > 0 && <ReturnsChart data={chartRows} />}
      </section>
    </main>
  )
}
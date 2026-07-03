import { useEffect, useState } from 'react'
import * as duckdb from '@duckdb/duckdb-wasm'
import duckdb_wasm from '@duckdb/duckdb-wasm/dist/duckdb-eh.wasm?url'
import DuckDBWorker from '@duckdb/duckdb-wasm/dist/duckdb-browser-eh.worker.js?worker'

async function queryParquet() {
  const worker = new DuckDBWorker()
  const db = new duckdb.AsyncDuckDB(new duckdb.ConsoleLogger(), worker)
  await db.instantiate(duckdb_wasm)

  const res = await fetch('/data/parquet/rolling_returns/119063.parquet')
  if (!res.ok) throw new Error(`fetch failed: ${res.status}`)
  const buf = new Uint8Array(await res.arrayBuffer())


  await db.registerFileBuffer('scheme.parquet', buf)

  const conn = await db.connect()
  const result = await conn.query(`
    SELECT date, nav, ret_1y
    FROM read_parquet('scheme.parquet')
    WHERE ret_1y IS NOT NULL
    ORDER BY date DESC
    LIMIT 10
  `)

  const rows = result.toArray().map((r) => r.toJSON())
  await conn.close()
  return rows
}

export default function App() {
  const [rows, setRows] = useState<unknown[] | null>(null)
  const [err, setErr] = useState<string | null>(null)

  useEffect(() => {
    queryParquet()
      .then((data) => {
        console.log('ducdb rows:', data)
        setRows(data)
      })
      .catch((e) => setErr(String(e)))
  }, [])

  if (err) return <pre> error: {err}</pre>
  if (!rows) return <p>loading duckdb...</p>
  return <pre>{JSON.stringify(rows,null, 2)}</pre>
}
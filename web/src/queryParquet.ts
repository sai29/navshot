import * as duckdb from '@duckdb/duckdb-wasm'
import duckdb_wasm from '@duckdb/duckdb-wasm/dist/duckdb-eh.wasm?url'
import DuckDBWorker from '@duckdb/duckdb-wasm/dist/duckdb-browser-eh.worker.js?worker'
import type { ReturnPoint } from './types'


export async function queryParquet(scheme: string): Promise<ReturnPoint[]> {
  const worker = new DuckDBWorker()
  const db = new duckdb.AsyncDuckDB(new duckdb.ConsoleLogger(), worker)
  await db.instantiate(duckdb_wasm)

  const res = await fetch(`/data/parquet/rolling_returns/${scheme}.parquet`)
  if (!res.ok) throw new Error(`fetch failed: ${res.status}`)
  const buf = new Uint8Array(await res.arrayBuffer())


  await db.registerFileBuffer('scheme.parquet', buf)

  const conn = await db.connect()
  const result = await conn.query(`
    SELECT date, ret_1y
    FROM read_parquet('scheme.parquet')
    WHERE ret_1y IS NOT NULL
    ORDER BY date ASC
  `)

  const rows = result.toArray().map((r) => {
    const row = r.toJSON() as ReturnPoint
    return { date: row.date, ret_1y: Number(row.ret_1y)}
  })
  await conn.close()
  return rows
}
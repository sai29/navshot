import * as duckdb from '@duckdb/duckdb-wasm'
import duckdb_wasm from '@duckdb/duckdb-wasm/dist/duckdb-eh.wasm?url'
import DuckDBWorker from '@duckdb/duckdb-wasm/dist/duckdb-browser-eh.worker.js?worker'
import type { ReturnPoint } from './types'

function num(v: unknown): number | null {
  if (v == null) return null
  const n = Number(v)
  return Number.isFinite(n) ? n : null
}


export async function queryParquet(scheme: string): Promise<ReturnPoint[]> {
  const worker = new DuckDBWorker()
  const db = new duckdb.AsyncDuckDB(new duckdb.ConsoleLogger(), worker)

  try {
    await db.instantiate(duckdb_wasm)

    const res = await fetch(`/data/parquet/rolling_returns/${scheme}.parquet`)
    if (!res.ok) throw new Error(`fetch failed: ${res.status}`)
    const buf = new Uint8Array(await res.arrayBuffer())

    await db.registerFileBuffer('scheme.parquet', buf)

    const conn = await db.connect()

    try {
      const result = await conn.query(`
        SELECT date, ret_1m, ret_3m, ret_6m, ret_1y
        FROM read_parquet('scheme.parquet')
        ORDER BY date ASC
      `)

      return result.toArray().map((r) => {
        const row = r.toJSON()
        return {
          date: String(row.date),
          ret_1m: num(row.ret_1m),
          ret_3m: num(row.ret_3m),
          ret_6m: num(row.ret_6m),
          ret_1y: num(row.ret_1y),
        }
    })
    } finally {
      await conn.close()
    }
  } finally {
    await db.terminate()
  }
}
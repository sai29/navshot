import { useEffect, useRef, useState } from 'react'

type Hit = { code: number; name: string }

function markMatch(name: string, q: string) {
  const needle = q.trim().toLowerCase()
  const at = name.toLowerCase().indexOf(needle)
  if (at < 0 || needle === '') return name
  return (
    <>
      {name.slice(0, at)}
      <mark>{name.slice(at, at + needle.length)}</mark>
      {name.slice(at + needle.length)}
    </>
  )
}

export function FundSearch({ onSelect }: { onSelect: (code: string, name: string) => void }) {
  const rootRef = useRef<HTMLDivElement>(null)
  const [q, setQ] = useState('')
  const [hits, setHits] = useState<Hit[]>([])
  const [open, setOpen] = useState(false)
  const [active, setActive] = useState(0)
  const [status, setStatus] = useState<'idle' | 'loading' | 'ready' | 'error'>('idle')

  useEffect(() => {
    function onPointerDown(event: MouseEvent) {
      if (!rootRef.current?.contains(event.target as Node)) setOpen(false)
    }
    document.addEventListener('mousedown', onPointerDown)
    return () => document.removeEventListener('mousedown', onPointerDown)
  }, [])

  useEffect(() => {
    const query = q.trim()
    if (query.length < 2) {
      setHits([])
      setStatus('idle')
      return
    }

    let cancelled = false
    const timer = setTimeout(() => {
      async function search() {
        setStatus('loading')
        try {
          const res = await fetch(`/v1/schemes?q=${encodeURIComponent(query)}`)
          if (!res.ok) throw new Error(`search failed: ${res.status}`)
          const body = (await res.json()) as { schemes: Hit[] }
          if (cancelled) return
          setHits(body.schemes)
          setActive(0)
          setStatus('ready')
        } catch {
          if (cancelled) return
          setHits([])
          setStatus('error')
        }
      }
      search()
    }, 200)

    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [q])

  function choose(hit: Hit) {
    onSelect(String(hit.code), hit.name)
    setQ('')
    setHits([])
    setOpen(false)
    setStatus('idle')
  }

  function onKeyDown(event: React.KeyboardEvent<HTMLInputElement>) {
    if (event.key === 'Escape') {
      setOpen(false)
      return
    }
    if (!open || hits.length === 0) return
    if (event.key === 'ArrowDown') {
      event.preventDefault()
      setActive((i) => (i + 1) % hits.length)
    } else if (event.key === 'ArrowUp') {
      event.preventDefault()
      setActive((i) => (i - 1 + hits.length) % hits.length)
    } else if (event.key === 'Enter') {
      event.preventDefault()
      choose(hits[active])
    }
  }

  const query = q.trim()
  const showMenu = open && query.length >= 2

  return (
    <div className="search" ref={rootRef}>
      <input
        value={q}
        placeholder="Search by fund name"
        role="combobox"
        aria-expanded={showMenu}
        aria-autocomplete="list"
        onChange={(e) => {
          setQ(e.target.value)
          setOpen(e.target.value.trim().length >= 2)
        }}
        onFocus={() => setOpen(query.length >= 2)}
        onKeyDown={onKeyDown}
      />
      {showMenu && (
        <ul className="menu" role="listbox">
          {status === 'loading' && hits.length === 0 && <li className="status">Searching…</li>}
          {status === 'error' && <li className="status">Search failed.</li>}
          {status === 'ready' && hits.length === 0 && <li className="status">No matching funds.</li>}
          {hits.map((hit, i) => (
            <li key={hit.code}>
              <button
                type="button"
                role="option"
                className={i === active ? 'active' : undefined}
                onMouseEnter={() => setActive(i)}
                onMouseDown={(e) => {
                  e.preventDefault()
                  choose(hit)
                }}
              >
                <span className="name">{markMatch(hit.name, query)}</span>
                <span className="code">{hit.code}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
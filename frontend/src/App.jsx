import { useState } from 'react'

const REDIRECT_API = import.meta.env.VITE_REDIRECT_API || 'http://localhost:8081'
const ANALYTICS_API = import.meta.env.VITE_ANALYTICS_API || 'http://localhost:8083'

export default function App() {
  const [url, setUrl] = useState('')
  const [alias, setAlias] = useState('')
  const [ttl, setTtl] = useState(30)
  const [shortResult, setShortResult] = useState(null)
  const [statsCode, setStatsCode] = useState('')
  const [stats, setStats] = useState(null)

  const shorten = async (e) => {
    e.preventDefault()
    setShortResult(null)

    const payload = {
      url,
      user_id: 'web-user',
      custom_alias: alias || undefined,
      ttl_days: Number(ttl),
    }

    const res = await fetch(`${REDIRECT_API}/shorten`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    })

    const data = await res.json()
    setShortResult({ ok: res.ok, data })
  }

  const loadStats = async () => {
    const res = await fetch(`${ANALYTICS_API}/stats/${statsCode}`)
    const data = await res.json()
    setStats(data)
  }

  return (
    <main className="container">
      <h1>Distributed URL Shortener</h1>

      <section className="card">
        <h2>Create short URL</h2>
        <form onSubmit={shorten} className="grid">
          <input placeholder="https://example.com" value={url} onChange={(e) => setUrl(e.target.value)} required />
          <input placeholder="custom alias (optional)" value={alias} onChange={(e) => setAlias(e.target.value)} />
          <input type="number" min="1" max="3650" value={ttl} onChange={(e) => setTtl(e.target.value)} />
          <button type="submit">Shorten</button>
        </form>
        {shortResult && <pre>{JSON.stringify(shortResult.data, null, 2)}</pre>}
      </section>

      <section className="card">
        <h2>Fetch analytics</h2>
        <div className="grid">
          <input placeholder="short code" value={statsCode} onChange={(e) => setStatsCode(e.target.value)} />
          <button onClick={loadStats}>Get stats</button>
        </div>
        {stats && <pre>{JSON.stringify(stats, null, 2)}</pre>}
      </section>
    </main>
  )
}

import { useState } from 'react'

const REDIRECT_API = import.meta.env.VITE_REDIRECT_API || 'http://localhost:8081'
const ANALYTICS_API = import.meta.env.VITE_ANALYTICS_API || 'http://localhost:8083'

export default function App() {
  const [url, setUrl] = useState('')
  const [alias, setAlias] = useState('')
  const [ttl, setTtl] = useState(30)
  const [shortResult, setShortResult] = useState(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)

  const [statsCode, setStatsCode] = useState('')
  const [stats, setStats] = useState(null)
  const [statsLoading, setStatsLoading] = useState(false)
  const [statsError, setStatsError] = useState(null)

  const shorten = async (e) => {
    e.preventDefault()
    setShortResult(null)
    setError(null)
    setLoading(true)

    try {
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
      if (!res.ok) {
        setError(data.error || 'Failed to shorten URL')
      } else {
        setShortResult(data)
        setUrl('')
        setAlias('')
      }
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  const loadStats = async () => {
    if (!statsCode.trim()) return
    setStatsError(null)
    setStats(null)
    setStatsLoading(true)

    try {
      const res = await fetch(`${ANALYTICS_API}/stats/${statsCode}`)
      const data = await res.json()
      if (!res.ok) {
        setStatsError(data.error || 'Failed to load stats')
      } else {
        setStats(data)
      }
    } catch (err) {
      setStatsError(err.message)
    } finally {
      setStatsLoading(false)
    }
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100 py-12 px-4 sm:px-6 lg:px-8">
      <div className="max-w-4xl mx-auto">
        {/* Header */}
        <div className="text-center mb-12">
          <h1 className="text-4xl font-bold text-gray-900 mb-2">
            🔗 URL Shortener
          </h1>
          <p className="text-gray-600 text-lg">
            Create short, memorable links instantly
          </p>
        </div>

        {/* Shorten Card */}
        <div className="card mb-8">
          <div className="mb-6">
            <h2 className="text-2xl font-bold text-gray-900 mb-1">
              Create Short URL
            </h2>
            <p className="text-gray-600">Enter a long URL to create a short link</p>
          </div>

          <form onSubmit={shorten} className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Full URL
              </label>
              <input
                type="url"
                placeholder="https://example.com/very/long/path"
                value={url}
                onChange={(e) => setUrl(e.target.value)}
                className="input-field"
                required
              />
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Custom Alias (optional)
                </label>
                <input
                  type="text"
                  placeholder="my-link"
                  value={alias}
                  onChange={(e) => setAlias(e.target.value)}
                  className="input-field"
                />
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Expiry (days)
                </label>
                <input
                  type="number"
                  min="1"
                  max="3650"
                  value={ttl}
                  onChange={(e) => setTtl(e.target.value)}
                  className="input-field"
                />
              </div>
            </div>

            {error && (
              <div className="p-4 bg-red-50 border border-red-200 rounded-lg text-red-800">
                {error}
              </div>
            )}

            <button
              type="submit"
              disabled={loading}
              className="btn-primary w-full disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {loading ? 'Shortening...' : 'Create Short URL'}
            </button>
          </form>

          {shortResult && (
            <div className="mt-6 p-4 bg-green-50 border border-green-200 rounded-lg">
              <h3 className="font-semibold text-green-900 mb-3">✓ Success!</h3>
              <div className="space-y-2 text-sm text-green-800">
                <p>
                  <span className="font-medium">Short Code:</span>{' '}
                  <code className="bg-white px-2 py-1 rounded">{shortResult.short_code}</code>
                </p>
                <p>
                  <span className="font-medium">Full URL:</span>{' '}
                  <a
                    href={shortResult.short_url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-blue-600 hover:underline"
                  >
                    {shortResult.short_url}
                  </a>
                </p>
                {shortResult.expires_at && (
                  <p>
                    <span className="font-medium">Expires:</span>{' '}
                    {new Date(shortResult.expires_at).toLocaleDateString()}
                  </p>
                )}
              </div>
            </div>
          )}
        </div>

        {/* Stats Card */}
        <div className="card">
          <div className="mb-6">
            <h2 className="text-2xl font-bold text-gray-900 mb-1">
              View Analytics
            </h2>
            <p className="text-gray-600">Check click statistics for your links</p>
          </div>

          <div className="flex gap-3 mb-6">
            <input
              type="text"
              placeholder="Enter short code"
              value={statsCode}
              onChange={(e) => setStatsCode(e.target.value)}
              className="input-field flex-1"
            />
            <button
              onClick={loadStats}
              disabled={statsLoading || !statsCode.trim()}
              className="btn-primary disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {statsLoading ? 'Loading...' : 'Get Stats'}
            </button>
          </div>

          {statsError && (
            <div className="p-4 bg-red-50 border border-red-200 rounded-lg text-red-800">
              {statsError}
            </div>
          )}

          {stats && (
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="bg-blue-50 p-4 rounded-lg">
                <p className="text-sm text-gray-600">Total Clicks</p>
                <p className="text-3xl font-bold text-blue-600">{stats.totalClicks}</p>
              </div>
              <div className="bg-purple-50 p-4 rounded-lg">
                <p className="text-sm text-gray-600">Unique IPs</p>
                <p className="text-3xl font-bold text-purple-600">{stats.uniqueIps}</p>
              </div>

              {stats.clicksByCountry && Object.keys(stats.clicksByCountry).length > 0 && (
                <div className="sm:col-span-2">
                  <h3 className="font-semibold text-gray-900 mb-2">By Country</h3>
                  <div className="space-y-1 text-sm">
                    {Object.entries(stats.clicksByCountry).map(([country, count]) => (
                      <div key={country} className="flex justify-between">
                        <span className="text-gray-600">{country}</span>
                        <span className="font-medium text-gray-900">{count}</span>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {stats.topReferrers && stats.topReferrers.length > 0 && (
                <div className="sm:col-span-2">
                  <h3 className="font-semibold text-gray-900 mb-2">Top Referrers</h3>
                  <div className="space-y-1 text-sm">
                    {stats.topReferrers.slice(0, 5).map((ref, idx) => (
                      <div key={idx} className="flex justify-between">
                        <span className="text-gray-600 truncate">{ref.referrer || 'direct'}</span>
                        <span className="font-medium text-gray-900">{ref.count}</span>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

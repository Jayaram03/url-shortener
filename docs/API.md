# API Reference

## Redirect service

### `GET /health`
Returns a simple health check.

**Response**
```text
ok
```

### `POST /shorten`
Creates a short URL.

**Request body**
```json
{
  "url": "https://example.com",
  "user_id": "web-user",
  "custom_alias": "my-link",
  "ttl_days": 30
}
```

Field notes:
- `url` is required.
- `user_id` is optional in the UI but expected by the service; defaults to `anonymous` if empty.
- `custom_alias` is optional.
- `ttl_days` is optional.

**Success response: 201**
```json
{
  "short_code": "aZ31kP",
  "short_url": "http://localhost:8081/aZ31kP",
  "expires_at": "2026-07-28T12:00:00Z"
}
```

**Common errors**
- `400` invalid request body or invalid URL/alias
- `409` custom alias already in use
- `500` unexpected server error

### `GET /:code`
Redirects to the original URL.

**Responses**
- `301` redirect to the long URL
- `404` short code not found
- `410` short URL expired

## Analytics service

### `GET /stats/{shortCode}`
Returns aggregated click statistics for a short code.

**Example response**
```json
{
  "shortCode": "aZ31kP",
  "totalClicks": 12,
  "uniqueIps": 8,
  "clicksByCountry": {
    "US": 7,
    "IN": 5
  },
  "clicksByDay": [
    { "click_date": "2026-06-28", "count": 12 }
  ],
  "topReferrers": [
    { "referrer": "direct", "count": 6 }
  ]
}
```

## Frontend API usage
The React app calls:
- `POST http://localhost:8081/shorten`
- `GET http://localhost:8083/stats/{shortCode}`

You can override these with:
- `VITE_REDIRECT_API`
- `VITE_ANALYTICS_API`
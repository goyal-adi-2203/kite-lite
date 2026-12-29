---

# Kite Lite

A paper-trading app with live market data and virtual funds. Orders are simulated;
the application does not route orders to a broker or handle real money.

## Go API

Run the API from the repository root:

```powershell
go run ./server/api/cmd/api
```

The health endpoint is available at `http://localhost:8080/healthz`. Set
`HTTP_ADDR` to change the listening address.

Run the API tests with:

```powershell
go test ./server/api/...
```

See [TESTING.md](./docs/TESTING.md) for verbose tests, coverage reports, and
the optional gocov dashboard.

For the proposed multi-provider market-data, charting, FX, and accounting
design, see [MARKET_DATA_DESIGN.md](./docs/MARKET_DATA_DESIGN.md).

Run migrations:

```powershell
go run ./server/api/cmd/migrate
```

## Frontend

The React and TypeScript app is in `client/`. Start the development server from
that directory:

```powershell
cd client
npm install
npm run dev
```

Vite serves the app at `http://localhost:5173`. Build and lint it with
`npm run build` and `npm run lint`.

## API documentation

Swagger UI is available after starting the API:

- Swagger UI: `http://localhost:8080/swagger/`
- OpenAPI YAML: `http://localhost:8080/openapi.yaml`

The Swagger UI supports cookie-based authenticated requests. Sign in through
`POST /auth/signin`, then use the browser cookies in subsequent protected requests.

### Endpoint groups

- **System:** `GET /healthz`
- **Authentication:** signup, sign-in, refresh, logout, password reset, and email verification
- **Users:** `GET /me`
- **Accounts:** list owned accounts and get one owned account
- **Instruments:** search active instruments by symbol or name
- **Trading:** place simulated market BUY/SELL orders
- **Portfolio:** get available cash and open positions

## Authentication

Authentication uses HttpOnly cookies:

- Local HTTP: `kite-lite-access` and `kite-lite-refresh`
- Production HTTPS with `COOKIE_SECURE=true`: `__Host-access` and `__Host-refresh`

The access cookie is valid for approximately 15 minutes; the refresh cookie is
valid for 30 days.

### Sign up

`POST /auth/signup`

```json
{
  "email": "aditya@gmail.com",
  "password": "password"
}
```

Returns `201 Created`:

```json
{
  "user": {
    "id": 1,
    "email": "aditya@gmail.com",
    "status": "ACTIVE",
    "email_verified": false
  },
  "account_external_id": "..."
}
```

### Sign in

`POST /auth/signin`

```json
{
  "email": "aditya@gmail.com",
  "password": "password"
}
```

On success (`200 OK`), the response sets the access and refresh cookies. The
response body contains public user fields:

```json
{
  "id": 1,
  "email": "aditya@gmail.com",
  "status": "ACTIVE",
  "email_verified": true
}
```

### Refresh session

`POST /auth/refresh`

Requires the refresh cookie. On success, replaces both session cookies
and returns:

```json
{
  "data": {
    "user": {
      "id": 1,
      "email": "aditya@gmail.com",
      "status": "ACTIVE",
      "email_verified": true
    },
    "expires_in": 900
  }
}
```

### Get current user

`GET /me`

Requires the access cookie:

```json
{
  "data": {
    "id": 1,
    "email": "aditya@gmail.com",
    "status": "ACTIVE",
    "email_verified": true
  }
}
```

### Log out

- `POST /auth/logout` - ends the current session
- `POST /auth/logout-all` - ends all sessions for the authenticated user

Both endpoints require the access cookie and return `204 No Content`
after clearing the session cookies.

### Request email verification

`POST /auth/email-verification/request`

Requires the access cookie. On success, returns `200 OK`:

```json
{
  "data": {
    "message": "If eligible, a verification code has been sent"
  }
}
```

Requests made again within 60 seconds return `429 Too Many Requests`.

### Confirm email verification

`POST /auth/email-verification/confirm`

Requires the access cookie.

```json
{
  "otp": "123456"
}
```

On success, returns `200 OK`:

```json
{
  "data": {
    "email_verified": true
  }
}
```

### Request password reset

`POST /auth/password-reset/request`

This endpoint does not require authentication.

```json
{
  "email": "aditya@gmail.com"
}
```

On success, returns `200 OK`:

```json
{
  "data": {
    "message": "If the account exists, a password reset code has been sent"
  }
}
```

The request also returns the same success response when the account does not
exist, avoiding account-existence disclosure.

### Confirm password reset

`POST /auth/password-reset/confirm`

This endpoint does not require authentication.

```json
{
  "email": "aditya@gmail.com",
  "otp": "123456",
  "new_password": "new-password"
}
```

On success, returns `200 OK`:

```json
{
  "data": {
    "password_reset": true
  }
}
```

Invalid or expired reset codes return `400 Bad Request`.

## Accounts

All account endpoints require the access cookie.

- `GET /accounts` - list accounts owned by the authenticated user
- `GET /accounts/{externalId}` - get an owned account
- `GET /accounts/{externalId}/orders` - list simulated order history for an owned account
- `GET /accounts/{externalId}/watchlist` - list an owned account's watchlist
- `POST /accounts/{externalId}/watchlist` - add an active instrument
- `DELETE /accounts/{externalId}/watchlist/{instrumentId}` - remove an instrument

Account external IDs are the public account reference used in URLs and the
frontend. The database account ID is internal and is never returned. Every
request still checks that the authenticated user owns the external ID.

```json
{
  "data": {
    "accounts": [
      {
        "external_id": "...",
        "currency": "INR",
        "available_balance": "100000",
        "status": "ACTIVE",
        "created_at": "2026-01-01T00:00:00Z"
      }
    ]
  }
}
```

`GET /accounts/{externalId}` returns a single account object in `data`.

## Instruments

`GET /instruments?q={query}`

Requires the access cookie. Searches active instruments by a
case-insensitive substring of the symbol or name. The query is trimmed and
must contain 2-64 Unicode characters. Results are ordered by symbol and limited
to 10. This endpoint returns instrument details only; it does not provide
quotes or prices.

Example:

```http
GET /instruments?q=rel
```

Returns `200 OK`:

```json
{
  "data": {
    "instruments": [
      {
        "id": 1,
        "exchange": "NSE",
        "symbol": "RELIANCE",
        "name": "Reliance Industries Limited",
        "currency": "INR"
      }
    ]
  }
}
```

No matches return `200 OK` with `"instruments": []`. Invalid or missing queries
return `400 Bad Request`; unauthenticated requests return `401 Unauthorized`.

## Orders

`POST /accounts/{externalId}/orders`

Requires the access cookie and account ownership. The API currently
supports market BUY and SELL orders.

BUY example:

```json
{
  "instrument_id": 1,
  "side": "BUY",
  "order_type": "MARKET",
  "quantity": "10",
  "client_order_id": "dummy-account-1-buy-reliance-001"
}
```

SELL example:

```json
{
  "instrument_id": 1,
  "side": "SELL",
  "order_type": "MARKET",
  "quantity": "4",
  "client_order_id": "dummy-account-1-sell-reliance-001"
}
```

Returns `201 Created` with the created order and execution:

```json
{
  "order": {},
  "execution": {}
}
```

### Order history

`GET /accounts/{externalId}/orders`

Requires the access cookie and account ownership. Returns simulated orders for
the account, newest first, in bounded pages.

Optional query parameters:

- `page`: positive one-based page number; defaults to `1`
- `page_size`: positive integer from `1` to `50`; defaults to `20`

Example:

```http
GET /accounts/dummy-account-1/orders?page=1&page_size=20
```

Returns `200 OK` with:

```json
{
  "data": {
    "orders": [
      {
        "client_order_id": "dummy-account-1-buy-reliance-001",
        "instrument_id": 1,
        "side": "BUY",
        "order_type": "MARKET",
        "quantity": "10",
        "limit_price": null,
        "status": "FILLED",
        "execution_venue": "SIMULATED",
        "submitted_at": "2026-01-01T00:00:00Z",
        "terminal_at": "2026-01-01T00:00:00Z",
        "created_at": "2026-01-01T00:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "has_more": false
    }
  }
}
```

Empty pages return `"orders": []` and `"has_more": false`. Invalid pagination
returns `400 Bad Request`; unauthenticated requests return `401 Unauthorized`;
unknown or non-owned accounts return `404 Not Found`.

## Watchlist

All watchlist endpoints require the access cookie and account ownership.

`GET /accounts/{externalId}/watchlist` returns saved instruments ordered by
symbol, exchange, and instrument ID. Inactive instruments remain visible with
their `status`, and an empty watchlist returns `"watchlist": []`.

```json
{
  "data": {
    "watchlist": [
      {
        "instrument_id": 1,
        "exchange": "NSE",
        "symbol": "RELIANCE",
        "name": "Reliance Industries Limited",
        "currency": "INR",
        "status": "ACTIVE"
      }
    ]
  }
}
```

`POST /accounts/{externalId}/watchlist` accepts a positive `instrument_id`.
Only active instruments can be added. It returns `201 Created` with the added
instrument in the standard `data` envelope:

```json
{
  "data": {
    "instrument_id": 1,
    "exchange": "NSE",
    "symbol": "RELIANCE",
    "name": "Reliance Industries Limited",
    "currency": "INR",
    "status": "ACTIVE"
  }
}
```

`DELETE /accounts/{externalId}/watchlist/{instrumentId}` returns
`204 No Content` after removal. Invalid IDs return `400 Bad Request`; unknown
or non-owned accounts and missing watchlist entries return `404 Not Found`;
inactive instruments and duplicate entries return `409 Conflict`.

## Portfolio

`GET /accounts/{externalId}/portfolio`

Requires the access cookie and account ownership. Returns `200 OK`
with the account's available cash and positions:

```json
{
  "data": {
    "portfolio": {
      "currency": "INR",
      "available_balance": "100000",
      "positions": []
    }
  }
}
```

## Health

`GET /healthz`

```json
{
  "status": "ok"
}
```

## Error responses

Errors use a JSON response in this format:

```json
{
  "error": "authentication required"
}
```

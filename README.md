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

Run migrations:

```powershell
go run ./server/api/cmd/migrate
```

## Authentication

Authentication uses HttpOnly cookies:

- `__Host-access` - access token, valid for approximately 15 minutes
- `__Host-refresh` - refresh token, valid for 30 days

Set `COOKIE_SECURE=true` when serving over HTTPS.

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
  "account_id": "..."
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
response body is the authenticated user's domain object:

```json
{
  "ID": 1,
  "Email": "aditya@gmail.com",
  "PasswordHash": "",
  "Status": "ACTIVE",
  "EmailVerified": true,
  "CreatedAt": "2026-01-01T00:00:00Z",
  "UpdatedAt": "2026-01-01T00:00:00Z"
}
```

### Refresh session

`POST /auth/refresh`

Requires the `__Host-refresh` cookie. On success, replaces both session cookies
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

Requires the `__Host-access` cookie:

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

Both endpoints require the `__Host-access` cookie and return `204 No Content`
after clearing the session cookies.

### Request email verification

`POST /auth/email-verification/request`

Requires the `__Host-access` cookie. On success, returns `200 OK`:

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

Requires the `__Host-access` cookie.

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

All account endpoints require the `__Host-access` cookie.

- `GET /accounts` - list accounts owned by the authenticated user
- `GET /accounts/{accountId}` - get an owned account

For example:

```json
{
  "data": {
    "accounts": [
      {
        "id": 1,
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

`GET /accounts/{accountId}` returns a single account object in `data`.

## Orders

`POST /accounts/{accountId}/orders`

Requires the `__Host-access` cookie and account ownership. The API currently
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

## Portfolio

`GET /accounts/{accountId}/portfolio`

Requires the `__Host-access` cookie and account ownership. Returns `200 OK`
with the account's available cash and positions:

```json
{
  "portfolio": {
    "AccountID": 1,
    "Currency": "INR",
    "AvailableBalance": "100000",
    "Positions": []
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

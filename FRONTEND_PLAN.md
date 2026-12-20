# Kite Lite Frontend Plan

> Internal implementation context for Copilot. This document is the source of truth for frontend planning and implementation unless the user explicitly overrides a requirement in conversation.

## Copilot Instructions

- Implement the smallest complete feature slice before expanding scope.
- Follow the README and Go controllers as the implementation source of truth when Swagger or examples are inconsistent.
- Do not invent endpoints, data fields, prices, charts, instruments, orders, or watchlists that the backend does not support.
- Use current backend behavior for development; validate contracts against Swagger only as supporting documentation.
- Build wireframes and responsive layout structure before visual styling.
- Preserve existing behavior and avoid unrelated backend or repository changes.
- Report contract mismatches instead of silently adapting UI assumptions.
- Use the API as a paper-trading service only; never describe it as real
  brokerage functionality.

## Priority Rules

1. Correct behavior and security
2. Backend contract accuracy
3. Responsive and accessible UX
4. Dark/light visual polish
5. Nice-to-have frontend abstractions

If a requirement conflicts with backend capabilities, surface the mismatch and implement the supported behavior rather than fabricating an API or UI state.

## Stack

- React
- TypeScript
- Vite
- Tailwind CSS
- React Router
- TanStack Query
- React Hook Form
- Zod

## Backend Context

- Go REST API with MySQL.
- HttpOnly cookie authentication; the client never reads access or refresh tokens.
- Access sessions expire after approximately 15 minutes.
- Protected endpoints require account ownership.
- Trading is simulated. Market orders execute at the fixed backend price
  `100.00000000`.
- No live quotes, instrument search, order history, watchlist API, or real-time updates currently exist.
- Seeded development instruments are RELIANCE, TCS, INFY, HDFCBANK, and
  ICICIBANK under NSE.
- Instrument IDs are numeric and database-assigned; the frontend must not hard-
  code them as stable product identifiers.
- There is no CORS middleware in the current backend.
- Password policy in the OpenAPI contract and UI is a 12-character minimum,
  although backend validation may be tightened or made consistent later.

## Frontend Architecture Expectations

- Use one typed API client instead of scattered `fetch` calls.
- Normalize API response envelopes at the HTTP boundary.
- Use TanStack Query for server state, cache keys, invalidation, and retries.
- Use React Hook Form plus Zod for all forms.
- Keep route guards and authentication bootstrap separate from page components.
- Keep feature code grouped by authentication, account, portfolio, and order
  concerns.
- Use semantic Tailwind theme tokens; do not scatter raw color values.
- Prefer derived server state over duplicating it in React state.
- Store only theme preference and non-sensitive UI preferences locally.

## Data Types

Treat these values as decimal strings until explicitly formatted:

- `available_balance`
- `quantity`
- `average_cost`
- `price`

Numeric display values may use an INR formatter, but formatting must not mutate
the original API value or cause precision loss.

Stable frontend types should normalize the backend to:

```ts
type PublicUser = {
  id: number
  email: string
  status: string
  emailVerified: boolean
}

type Account = {
  id: number
  externalId: string
  currency: string
  availableBalance: string
  status: string
  createdAt: string
}

type Portfolio = {
  accountId: number
  currency: string
  availableBalance: string
  positions: PortfolioPosition[]
}
```

## Product Scope

### Release 1

- Sign up and sign in
- Sign out and sign out all
- User profile
- Email verification
- Password reset
- Account list and selection
- Account details and balance
- Portfolio and open positions
- Market BUY/SELL orders
- Loading, empty, validation, and error states

### Defer

- Live prices and charts
- Limit orders
- Order history
- Watchlists
- Real-time notifications
- Real-money and broker trading

## Routes

| Route                              | Purpose                        |
| ---------------------------------- | ------------------------------ |
| `/signin`                        | Sign in                        |
| `/signup`                        | Create account                 |
| `/forgot-password`               | Request reset OTP              |
| `/reset-password`                | Confirm password reset         |
| `/dashboard`                     | Accounts and portfolio summary |
| `/accounts/:accountId`           | Account details                |
| `/accounts/:accountId/portfolio` | Portfolio and positions        |
| `/accounts/:accountId/trade`     | Market order entry             |
| `/profile`                       | User profile                   |
| `/verify-email`                  | Email verification             |

Use React Router route guards. Restore the session before rendering protected routes.

## Wireframes

Build from mobile first. Primary breakpoints:

- Mobile: 320-639px
- Tablet: 640-1023px
- Desktop: 1024px+

### Authentication

```text
+--------------------------------------+
| [Logo]                       [Theme] |
|                                      |
|           Welcome to Kite Lite       |
|                                      |
| Email                                |
| [____________________________]       |
| Password                             |
| [____________________________]       |
| [            Sign In            ]    |
| Forgot password? | Create account    |
+--------------------------------------+
```

- Desktop: centered 400px card.
- Mobile: full width with 16px side padding.
- Sign-up adds confirm password and password requirements.
- Password reset uses request, OTP, and new-password steps.
- Verification uses one visible six-digit OTP input.

### App Shell

```text
Desktop
+----------------------------------------------------------------+
| Logo | Account [Main Account v]             Theme | Profile   |
+------+---------------------------------------------------------+
| Nav  | Dashboard                                              |
| Dash | Available Balance                                      |
| Acct | Rs 1,000,000.00                                        |
| Trade| [Positions table]                                       |
| Prof |                                                        |
+------+---------------------------------------------------------+

Mobile
+--------------------------------------+
| [Menu]  Logo                 [Theme] |
| Account: Main Account          [v]  |
|                                      |
| Available Balance                    |
| Rs 1,000,000.00                      |
|                                      |
| [ Position cards ]                   |
|                                      |
| [Dash] [Accounts] [Trade] [Profile] |
+--------------------------------------+
```

- Desktop: collapsible 240px navigation and 12-column content grid.
- Tablet: icon rail or collapsible navigation.
- Mobile: compact header and fixed bottom navigation.
- Keep account selection available on account and trading screens.

### Account and Portfolio

```text
+--------------------------------------+
| <- Portfolio / Account Main          |
+--------------------------------------+
| Account Summary                      |
| [ID] [Currency] [Status] [Balance]  |
+--------------------------------------+
| Positions                            |
| RELIANCE                             |
| 10 qty | Avg Rs100.00               |
|                                      |
| [         Open Trade          ]      |
+--------------------------------------+
```

- Desktop/tablet: account summary cards and position table.
- Mobile: summary cards and position cards.
- Show a clear empty state when there are no positions.
- Do not show fake prices, charts, or performance trends.

### Market Order Entry

```text
Desktop
+--------------------------------------+
| Place Order                       [X]|
| [BUY] [SELL]                         |
| Instrument ID                        |
| [________________________]           |
| Quantity                             |
| [________________________]           |
| Order type: [MARKET]                 |
|                                      |
| Fixed simulated price: Rs100.00      |
| Paper-trading order only             |
| [Cancel]                 [Place Buy] |
+--------------------------------------+

Mobile
+--------------------------------------+
| <- Place Order                       |
| [BUY] [SELL]                         |
| Instrument ID                        |
| [________________________________]   |
| Quantity                             |
| [________________________________]   |
| Order type: MARKET                   |
|                                      |
| Fixed simulated price: Rs100.00      |
| [        Place Buy        ]          |
+--------------------------------------+
```

- Desktop: 480px modal or right-side panel.
- Mobile: full-screen sheet or dedicated route.
- Make BUY and SELL unmistakably different.
- Confirm account, side, quantity, instrument, and simulated price.
- Success links back to portfolio and refreshed balance.
- Disable submit while pending.

### Required States

```text
+--------------------------------------+
| [Icon]                               |
| No positions yet                     |
| Place a paper trade to add holdings. |
| [Place Your First Trade]             |
+--------------------------------------+

+--------------------------------------+
| Session expired                      |
| Sign in again to continue.           |
| [Sign In]                            |
+--------------------------------------+
```

Include loading, skeleton, empty, validation, insufficient cash, insufficient
position, access denied, session expired, and server retry states.

## UI and UX System

### Theme

Provide dark and light themes through Tailwind theme tokens:

- Save the selected theme locally.
- Respect `prefers-color-scheme` on first visit.
- Place one theme toggle in the app header.
- On first visit, do not wait for authentication before applying the theme.

Light:

- Off-white background, white cards
- Dark neutral text
- Blue primary actions
- Green BUY, red SELL
- Muted borders and dividers

Dark:

- Near-black neutral background and elevated surfaces
- High-contrast text
- Muted blue primary actions
- Accessible green BUY and red SELL contrast
- Avoid pure black-on-pure-black layering

Use semantic tokens rather than hard-coded page colors:

```text
background, surface, surface-raised, border, text, text-muted,
primary, primary-hover, buy, sell, success, warning, danger
```

### Responsive Behavior

- Mobile: bottom navigation, stacked cards, full-width actions.
- Tablet: two-column summaries, compact navigation.
- Desktop: persistent navigation, dense tables, centered auth cards.
- Convert dialogs into full-height sheets below 640px.
- Keep primary actions reachable without horizontal scrolling.
- Convert tables into cards below 640px.

### Accessibility

- Minimum touch target: 44px.
- WCAG AA text contrast.
- Visible keyboard focus rings.
- Visible labels, never placeholder-only labels.
- Inline field errors linked to inputs.
- Live-region or toast announcements for results.
- Dialog focus traps and Escape support.
- Preserve form values after recoverable errors.
- Respect reduced-motion preferences.
- Add accessible labels to icon-only controls.

## API Integration

Create one typed API client that:

- Uses `credentials: "include"` on every request.
- Sends JSON with `Content-Type: application/json`.
- Normalizes the backend's inconsistent success envelopes.
- Keeps balance, quantity, price, and decimal values as strings.
- Converts server errors into typed application errors.
- Retries `401` responses once after refresh.
- Deduplicates concurrent refresh requests.

### Endpoints

| Area                   | Request                                   |
| ---------------------- | ----------------------------------------- |
| Health                 | `GET /healthz`                          |
| Sign up                | `POST /auth/signup`                     |
| Sign in                | `POST /auth/signin`                     |
| Refresh                | `POST /auth/refresh`                    |
| Logout                 | `POST /auth/logout`                     |
| Logout all             | `POST /auth/logout-all`                 |
| Password reset         | `POST /auth/password-reset/request`     |
| Password reset confirm | `POST /auth/password-reset/confirm`     |
| Verification request   | `POST /auth/email-verification/request` |
| Verification confirm   | `POST /auth/email-verification/confirm` |
| Current user           | `GET /me`                               |
| Accounts               | `GET /accounts`                         |
| Account                | `GET /accounts/{accountId}`             |
| Portfolio              | `GET /accounts/{accountId}/portfolio`   |
| Place order            | `POST /accounts/{accountId}/orders`     |

## Response Shapes

The backend has both direct and wrapped responses:

- Sign-up: top-level `user` and `account_id`
- Sign-in: direct public user
- Refresh: `data.user` and `data.expires_in`
- `/me`: `data`
- Accounts: `data.accounts`
- Account: `data`
- Order: top-level `order` and `execution`
- Portfolio: top-level `portfolio`
- Errors: `{ "error": "message" }`

Do not rely only on Swagger examples; normalize responses in the API client.

## Authentication Flow

On startup:

1. Call `GET /me`.
2. On success, load the user and accounts.
3. On `401`, call `POST /auth/refresh`.
4. Retry `GET /me` after refresh.
5. If refresh fails, clear client state and show sign-in.

Never store tokens in localStorage or sessionStorage. Cookie names are
`kite-lite-access` and `kite-lite-refresh` locally, or `__Host-*` in secure
production.

Cross-origin frontend development requires explicit CORS and credentials
support. The backend has no CORS middleware yet.

## Application Structure

```text
src/
  app/
  components/
    auth/
    account/
    portfolio/
    trading/
    feedback/
  features/
    auth/
    account/
    portfolio/
    order/
  lib/
    api/
    auth/
    format/
  types/
```

## State

Use TanStack Query for server state:

- Session: `/me`
- Accounts: `/accounts`
- Account: `/accounts/{accountId}`
- Portfolio: `/accounts/{accountId}/portfolio`

Use React state only for transient UI state such as forms, dialogs, selected
account, and submission status. Refresh account and portfolio queries after a
successful order.

## Forms

Use React Hook Form with Zod resolvers:

- Email format
- Password minimum length of 12
- OTP exactly six digits
- Quantity greater than zero
- Instrument ID greater than zero
- Side `BUY` or `SELL`
- Order type fixed to `MARKET`
- Non-empty client order ID

Generate one stable `client_order_id` per order submission and retain it during
retries. This prevents accidental duplicate submissions and supports the
backend's idempotency key.

## Trading UX

The order form requires instrument ID, side, quantity, and order type.

- Only MARKET orders are available.
- Show paper-trading status.
- Disable submit while pending.
- Confirm BUY/large SELL actions.
- On `201`, show order and execution, then refresh portfolio and account.
- On `409`, show insufficient virtual cash or position.
- On `400`, map validation errors to fields.
- On `403`, clear the invalid account selection.
- On `401`, run the refresh flow.
- On `404`, report that the account or instrument was not found.
- On `5xx`, keep form values and offer retry.

Do not fabricate live prices or chart data.

## Error Handling

Map HTTP statuses into stable UI behavior:

- `400`: validation/request error
- `401`: authentication required or expired
- `403`: account access denied
- `404`: account or instrument not found
- `409`: insufficient cash or position
- `429`: resend or attempt limit
- `5xx`: server error with retry

## UI Requirements

- Tailwind CSS responsive layout
- Mobile-first trading form
- Session restoration loading state
- Account and portfolio skeletons
- Empty portfolio state
- Confirmation for logout all
- Accessible dialogs and form controls
- Success/error announcements
- Preserve form values after recoverable errors

## Security

- Never implement token handling in JavaScript.
- Never expose secrets in the Vite bundle.
- Configure one explicit frontend origin for production CORS.
- Avoid displaying another user's accounts.
- Do not enable CSRF-sensitive state changes until the backend provides CSRF
  protection.
- Do not log passwords or tokens.

## Testing

- API envelope and decimal handling
- `401` refresh-and-retry and concurrent refresh
- Sign-up, sign-in, logout, and route guards
- Password reset and email verification limits
- Account and portfolio states
- BUY/SELL validation
- Duplicate submission prevention
- Post-order data refresh
- Mobile and keyboard flows

## Implementation Order

1. Approve wireframes and responsive navigation behavior.
2. Set up Vite, Tailwind, Router, TanStack Query, forms, and API client.
3. Build theme tokens and the shared app shell.
4. Implement authentication, session restore, and protected routes.
5. Implement account list, selection, details, and portfolio.
6. Implement market BUY/SELL order entry and confirmation.
7. Implement password reset and email verification.
8. Apply visual polish, dark/light QA, accessibility, and end-to-end tests.

## Acceptance Criteria

### Authentication

- A signed-out user cannot render protected routes.
- Refresh can restore an expired access session and then retry the original
  request once.
- Concurrent `401` responses share one refresh request.
- Logout clears frontend auth state even if the UI request succeeds.
- No access or refresh token is exposed to JavaScript or browser storage.

### Accounts and Portfolio

- `/accounts` is the account source of truth.
- An account is only usable after ownership and account status are verified.
- Portfolio queries use the selected numeric account ID.
- Empty portfolios are differentiated from loading and API errors.
- Decimal values remain strings through API, cache, and order payload handling.

### Trading

- Quantity is positive and decimal-safe.
- BUY and SELL cannot send an invalid side.
- A MARKET order cannot include a limit price.
- `client_order_id` remains stable for the lifetime of one submit/retry action.
- A successful order invalidates account and portfolio queries.
- Insufficient cash and insufficient position produce distinct messages.
- Pending, success, and failure states prevent or explain duplicate submission.

### Responsive and Theme

- Core screens fit at 320px without horizontal page scrolling.
- Tables convert to cards below 640px.
- Mobile actions remain reachable and touch targets are at least 44px.
- Dark and light themes pass visible text and control contrast.
- Theme selection is not lost across page navigation or reload.
- Modals become full-height sheets on mobile.
- The layout supports keyboard-only operation and reduced motion.

## Backend Contracts Needed

Before expanding beyond Release 1, add:

- Instrument list/search and detail endpoints
- Order history and detail endpoints
- Watchlist CRUD endpoints
- Quote endpoints or a streaming protocol
- Pagination conventions
- Stable field-level error codes
- CORS and CSRF support
- Accurate OpenAPI response documentation

# Market Data, Charts, and Currency Design

## Goal

Kite Lite will use a single backend market-data pipeline for:

- Live US stock ticks from Finnhub
- Polled NSE stock quotes from a Python NSE adapter
- Timestamped USD/INR, EUR/INR, and JPY/INR exchange rates
- Chart candles and trade markers
- Paper-trade execution and portfolio valuation

The browser will not connect directly to Finnhub or NSE. The Go API will own
provider credentials, normalize provider-specific data, and stream a common
message format to React.

## Core decisions

1. **Use one database base currency.** Choose either INR or USD for all
   accounting records. The initial recommendation is INR; switching the
   base currency should be a deliberate migration, not a frontend setting.
2. **Keep native transaction information.** A US trade stores its USD amount,
   execution-time USD/INR rate, and the resulting INR amount.
3. **Keep provider identity with every market value.** Provider, exchange,
   symbol, source timestamp, receive timestamp, and freshness are preserved.
4. **Use one provider per instrument.** A symbol is not merged across
   providers. `AAPL` comes from Finnhub and `RELIANCE` comes from the NSE
   adapter.
5. **Keep FX separate from market-data providers.** USD/INR, EUR/INR, and
   JPY/INR are separate feeds and caches, not fields in the Finnhub or NSE
   adapters.
6. **Store execution-time FX, cache current FX.** The FX rate used by a
   paper trade is immutable. The latest FX rate is cached for current
   valuation and display conversion.
7. **Use a Go-to-browser socket or SSE endpoint.** Provider WebSockets and
   browser streaming are separate connections.

## Data sources

### Finnhub for US live streaming

Finnhub is used for free US stock WebSocket ticks. The free plan is intended
for personal use and supports up to 50 WebSocket symbols.

The Go backend connects to Finnhub and receives trade ticks. It does not
expose the Finnhub API key or WebSocket URL to the browser.

Finnhub supplies live ticks, not completed candles. The Go backend will
aggregate ticks into chart candles.

### Python NSE adapter for polling

The existing `nse` Python package is used as an unofficial NSE quote adapter.
It is not an official exchange API and may change or become unavailable.

The adapter should run as a small persistent local service:

```text
Python NSE adapter
  - keeps an NSE session and cookies
  - polls a bounded list of symbols
  - returns the latest normalized quote
  - exposes a local HTTP endpoint to Go
```

The adapter should not be invoked as a new Python process for every quote.
The Go backend should call it periodically, cache the latest quote, and
mark it stale when it stops updating.

The package's built-in client-side limit is 3 requests per second, but that
is a package safeguard rather than an official NSE limit. A personal app
should poll only a few symbols and use conservative intervals, for example:

- One symbol: every 2-3 seconds
- Five symbols: approximately one request per second
- Back off on `429` or `Retry-After`
- Keep the last successful quote when a request fails

This source is suitable for personal development only. A public or commercial
application would need a licensed market-data provider.

### FX sources

FX is a separate subsystem. The Python NSE package does not provide a
dedicated FX conversion endpoint.

The selected configuration is:

1. **CurrencyBeacon is the primary source** for current and historical
   rates.
2. **NSE's public currency spot-reference endpoint** is the first fallback.
3. **Frankfurter** is the second fallback.

The primary pairs are:

```text
USDINR
EURINR
JPYINR
```

CurrencyBeacon is queried hourly for current rates. The free plan updates
hourly, so polling more frequently does not improve freshness. For three
pairs, this is approximately 2,232 requests per 31-day month:

```text
3 pairs × 24 hours × 31 days = 2232 requests
```

The remaining free-plan quota is reserved for historical requests, retries,
and manual refreshes.

The current-rate fallback flow is:

```text
Hourly CurrencyBeacon request
  -> success: cache PRIMARY rate
  -> failure: request NSE reference endpoint
  -> NSE failure: request Frankfurter
  -> both fail: retain the last cached rate only if marked stale
```

Fallback providers are checked only when:

- CurrencyBeacon fails for a pair, or
- CurrencyBeacon's cached rate is too old, or
- A scheduled fallback health check runs

Run a scheduled fallback health check **4-5 times per day**. This verifies
that NSE and Frankfurter are still usable without polling them continuously.
The schedule should be spread across the day, for example every 5-6 hours.

The fallback health check should:

1. Try NSE first.
2. Try Frankfurter if NSE fails.
3. Cache the result as a fallback rate only when it is usable.
4. Record the provider, source timestamp, receive timestamp, and fallback
   status.

The NSE fallback is an unofficial public web endpoint:

```text
https://www.nseindia.in/api/refrates?index=currencyspotrates
```

It returns the latest available NSE/FBI spot reference rate and a timestamp.
Frankfurter returns a daily reference rate and is the safer documented
fallback.

Do not average rates from multiple providers. Exactly one provider supplies
the active rate for a pair. The selected provider, source timestamp, receive
timestamp, and fallback status are stored in the cache metadata.

For paper-trading calculations, an hourly primary rate is sufficient.
An intraday FX chart would require a paid live FX stream and a different UI
contract.

### Historical FX

CurrencyBeacon historical requests are used for date-level historical FX:

- Daily historical FX charts
- Approximate historical P&L
- Daily rate backfill

The historical endpoint accepts a date, not a time. It cannot reconstruct an
exact USD/INR, EUR/INR, or JPY/INR rate for `yesterday at 2 PM IST`.

For an execution-time rate:

1. Store the rate used at trade execution.
2. Store the provider and source timestamp.
3. Store the native amount and base-currency amount.
4. Never re-query a historical endpoint to replace that rate.

The database should store only execution-time FX snapshots. It should not
store every hourly current-rate response.

## Provider abstraction

The Go market-data layer should depend on interfaces, not provider-specific
types.

```go
type MarketDataProvider interface {
    Subscribe([]string) (<-chan MarketTick, error)
    HistoricalCandles(...) ([]Candle, error)
}

type FXProvider interface {
    Latest(pair CurrencyPair) (FXRate, error)
    Historical(pair CurrencyPair, date time.Time) (FXRate, error)
}
```

Implementations:

- `FinnhubProvider` for live US ticks and historical candles
- `NSEPollingProvider` for the Python adapter
- `CurrencyBeaconFXProvider` for current and historical USD/INR, EUR/INR,
  and JPY/INR rates
- `NSEFXProvider` for the first fallback
- `FrankfurterFXProvider` for the second fallback

Provider implementations should translate their native responses into the
common domain types below. Provider-specific fields remain in an optional
raw metadata map for debugging, but they must not leak into frontend
contracts.

## Normalized domain types

### Market tick

```go
type MarketTick struct {
    Provider     string
    Exchange     string
    Symbol       string
    Currency     string
    LTP          decimal.Decimal
    Volume       int64
    SourceTime   time.Time
    ReceivedAt   time.Time
}
```

`Provider` distinguishes sources even when the symbol text is the same.
`Exchange` identifies the market. `SourceTime` is the provider timestamp;
`ReceivedAt` is when the Go backend received it.

### Candle

```go
type Candle struct {
    Provider string
    Exchange string
    Symbol   string
    Currency string
    Start    time.Time
    Open     decimal.Decimal
    High     decimal.Decimal
    Low      decimal.Decimal
    Close    decimal.Decimal
    Volume   int64
}
```

Candles are provider-specific and are never mixed across providers. A chart
request must include provider and exchange metadata.

### FX rate

```go
type FXRate struct {
    BaseCurrency  string
    QuoteCurrency string
    Rate          decimal.Decimal
    SourceTime    time.Time
    ReceivedAt    time.Time
    Provider      string
}
```

The pair must be explicit. `USDINR` means:

```text
1 USD = Rate INR
```

Do not infer direction from a single `rate` field.

The FX cache should additionally preserve:

```text
is_fallback
freshness
source_time
received_at
provider
```

Recommended freshness values are:

```text
PRIMARY
FALLBACK
STALE
UNAVAILABLE
```

NSE and Frankfurter fallback rates are reference data, not live interbank
ticks. The frontend should display `REFERENCE` or `FALLBACK` rather than
presenting them as live.

## Candle aggregation

The Go backend will aggregate live ticks into candles:

```text
Finnhub tick stream
  -> normalize tick
  -> route by provider/exchange/symbol
  -> aggregate 1m / 5m candles
  -> publish candle update

NSE quote poll
  -> normalize quote
  -> route by provider/exchange/symbol
  -> aggregate 1m / 5m candles
  -> publish candle update
```

For an initial chart:

1. Fetch historical candles from the provider.
2. Merge only provider-compatible candles in chronological order.
3. Subscribe to live ticks.
4. Update the current candle.
5. Create the next candle at the interval boundary.

The backend should not use a provider's tick timestamp as the local clock
without checking for drift. A delayed quote must be marked stale.

## Go-to-browser streaming

Provider connections and browser connections are separate.

```text
Finnhub WebSocket -> Go
Python NSE adapter -> Go
FX provider -> Go

Go -> browser WebSocket or SSE
```

React should never receive provider credentials or connect directly to
Finnhub or NSE.

### Browser WebSocket

Use a browser WebSocket when the frontend needs subscriptions and
bidirectional control:

```json
{
  "action": "subscribe",
  "symbols": [
    {
      "provider": "finnhub",
      "exchange": "NASDAQ",
      "symbol": "AAPL"
    },
    {
      "provider": "nse",
      "exchange": "NSE",
      "symbol": "RELIANCE"
    }
  ],
  "include_fx": true
}
```

### SSE alternative

SSE is simpler for a first implementation because it is one-way and has
built-in browser reconnection behavior. It is sufficient for chart updates
and latest quotes.

Use SSE for the first version if frontend subscription control is not needed.
Use WebSocket when React must send subscription changes or receive multiple
event types over one connection.

### Browser message envelope

Every browser message should include source and freshness metadata:

```json
{
  "type": "tick",
  "provider": "finnhub",
  "exchange": "NASDAQ",
  "symbol": "AAPL",
  "currency": "USD",
  "ltp": "220.15",
  "source_time": "2026-12-28T13:30:05Z",
  "received_at": "2026-12-28T13:30:05.250Z",
  "freshness": "LIVE"
}
```

For a stale quote:

```json
{
  "type": "tick",
  "provider": "nse",
  "exchange": "NSE",
  "symbol": "RELIANCE",
  "currency": "INR",
  "ltp": "1450.25",
  "source_time": "2026-12-28T13:29:50Z",
  "received_at": "2026-12-28T13:30:05Z",
  "freshness": "STALE"
}
```

The frontend should display stale status and not silently present stale data
as live.

## Database and currency model

The database uses one **base currency** for accounting. The initial
recommendation is INR, but the selected base currency should be a
configuration decision made before production accounting starts.

```text
Account
  base_currency = INR

Cash ledger
  currency = INR
  amount = INR

Portfolio
  values calculated in INR

P&L
  values calculated in INR
```

The frontend can let the user choose INR or USD for display. Changing the
display currency does not change the database or ledger.

### Native trade information

Every trade/execution stores enough information to reconstruct the original
transaction:

```text
trade:
  instrument_currency = USD
  native_amount = 440.00
  account_currency = INR
  account_amount = 36740.00
  fx_pair = USDINR
  fx_rate = 83.50
  fx_source_time = 2026-12-28T13:30:00Z
  fx_provider = "..."
```

The ledger entry uses only the base currency:

```text
ledger:
  currency = INR
  amount = -36740.00
```

The native amount and execution-time FX rate are retained for:

- Auditability
- Native-currency display
- Historical P&L
- Reconciliation

Do not recompute old ledger entries using today's FX rate.

### Current valuation

Current portfolio valuation uses the latest cached FX rate:

```text
US holding value in INR =
  US holding value in USD × latest USDINR
```

The result should include:

- The latest FX rate
- FX source timestamp
- FX freshness

The frontend should show the FX timestamp next to converted values.

The current FX cache is per pair:

```text
USDINR
EURINR
JPYINR
```

Each cache entry is independent. A failure for one pair must not invalidate
the others.

### Display conversion

For a user choosing USD as display currency:

```text
display USD = database INR amount / latest USDINR
```

For a user choosing INR:

```text
display INR = database INR amount
```

This conversion is only presentation. It must not update the database.

## Paper-trade execution flow

For a BUY order:

1. Resolve the instrument and its native currency.
2. Fetch the current market price.
3. Validate quote freshness.
4. Calculate the native trade amount.
5. Fetch the latest FX rate if the native currency differs from the account
   base currency.
6. Convert the native amount to the base currency.
7. Check available base-currency cash.
8. Persist the trade with native amount and execution-time FX metadata.
9. Write the base-currency cash ledger entry.
10. Update the position.
11. Publish an execution event to the frontend.

The same flow applies to SELL, with the opposite ledger movement.

The execution-time FX rate is immutable. A later FX update does not rewrite
the trade or ledger.

## Cache and database boundaries

### Cache only

Cache:

- Latest provider tick
- Latest candle
- Latest USD/INR, EUR/INR, and JPY/INR rates
- FX provider, fallback status, source timestamp, and freshness
- Provider freshness
- Active symbol subscriptions

Redis is optional initially. In-memory cache is sufficient for a single
backend process. Redis becomes useful when multiple API processes share
subscriptions or state.

### Database

Store:

- Accounts and account base currency
- Instruments and instrument currency
- Paper orders and executions
- Native execution amount
- Execution-time FX rate and timestamp
- Base-currency ledger entries
- Positions
- Historical FX snapshots only if historical FX or audit requirements
  explicitly need them

Do not store every live tick or every FX tick in MySQL. The database is the
system of record for accounting, not the real-time market feed.

## Freshness and error handling

Every market value must have:

- Provider
- Source timestamp
- Receive timestamp
- Freshness state

Recommended freshness states:

```text
LIVE
DELAYED
STALE
UNAVAILABLE
```

Rules:

- A stale quote cannot be silently presented as live.
- A paper trade should reject or warn when the quote is too old.
- A failed provider request should preserve the last successful value.
- A provider outage should be visible in the UI.
- A missing FX rate should block a cross-currency trade.
- A stale FX rate should require an explicit warning or block execution.
- A missing FX rate should not be replaced by a hardcoded rate.
- A fallback FX rate must identify its provider and reference-data status.

## Security and credentials

- Store Finnhub and FX credentials in backend environment variables or a
  secret manager.
- Never expose provider credentials in Vite environment variables.
- Never send provider access tokens to React.
- Keep the Python NSE adapter on localhost or a private network.
- Add authentication to the Go-to-browser streaming endpoint.
- Apply reconnect and backoff behavior to provider connections.

## Licensing and production boundaries

The current hybrid design is intended for personal development:

- Finnhub free WebSocket: US market data, personal-use terms
- NSE adapter: unofficial scraping/polling, fragile and unsuitable for
  public/commercial redistribution
- FX provider: confirm its terms for display and redistribution

Before public deployment:

1. Replace the NSE adapter with a licensed NSE data provider.
2. Confirm the Finnhub plan permits the intended display/distribution.
3. Confirm FX redistribution and historical-data terms.
4. Add provider attribution if required.
5. Add observability, reconnect handling, and rate-limit monitoring.

## Suggested implementation phases

### Phase 1: Normalized provider interface

- Add `MarketTick`, `Candle`, `FXRate`, and provider interfaces.
- Add a Finnhub WebSocket adapter.
- Add the Python NSE adapter contract.
- Add a common candle aggregator.

### Phase 2: Browser streaming

- Add a Go WebSocket or SSE endpoint.
- Add reconnect handling in React.
- Add source and freshness metadata.
- Add a chart library and live candle updates.

### Phase 3: FX

- Add CurrencyBeacon as the primary current and historical FX provider.
- Add NSE as the first fallback and Frankfurter as the second fallback.
- Fetch current rates hourly for USD/INR, EUR/INR, and JPY/INR.
- Cache the latest rate per pair.
- Add rate freshness and stale-rate handling.
- Add provider/fallback metadata to the cache and frontend messages.
- Add display-currency conversion.

### Phase 4: Paper-trade accounting

- Add native and base-currency execution fields.
- Store execution-time FX metadata.
- Write base-currency ledger entries.
- Add current portfolio valuation using latest FX.
- Add historical P&L using execution-time FX.

### Phase 5: Production hardening

- Replace unofficial NSE polling.
- Add Redis if multiple backend processes require shared state.
- Add metrics, alerts, provider health checks, and replay/reconciliation.
- Confirm licensing and redistribution requirements.

## Summary

The design keeps three concerns separate:

1. **Market data:** provider-specific live ticks and candles
2. **FX:** timestamped, cached USD/INR, EUR/INR, and JPY/INR rates with
   CurrencyBeacon primary and NSE/Frankfurter fallback behavior
3. **Accounting:** one database base currency with immutable trade-time FX

This supports a single platform with US and Indian instruments, while keeping
the database simple and preserving enough native transaction data for
correct display, audit, and historical P&L.

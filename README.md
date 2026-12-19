---

# Kite Lite

A paper-trading app with live market data and virtual funds. Orders are simulated;
the application does not route orders to a broker or handle real money.

## Go API

Run the API from the repository root:

```powershell
go run ./services/api/cmd/api
```

The health endpoint is available at `http://localhost:8080/healthz`. Set
`HTTP_ADDR` to change the listening address.

Run the API tests with:

```powershell
go test ./services/api/...
```

Migrations :
go run ./services/api/cmd/migrate

Endpoints :

- health : GET /healthz
- Trade : POST /accounts/{accountId}/orders
    - BUY : /accounts/1/orders
    - SELL : /accounts/1/orders

```
{
    "instrument_id": 1,
    "side": "BUY",
    "order_type": "MARKET",
    "quantity": "10",
    "client_order_id": "dummy-account-1-buy-reliance-001"
}
```
   
```
{
    "instrument_id": 1,
    "side": "SELL",
    "order_type": "MARKET",
    "quantity": "4",
    "client_order_id": "dummy-account-1-sell-reliance-001"
}
```

- Portfolio : GET /accounts/{accountId}/portfolio
- Auth :
    - SIGNUP : POST /auth/signup
    - SIGNIN : POST /auth/signin

```
{
    "email": "aditya@gmail.com",
    "password": "password"
}
```

```
{
    "email": "aditya@gmail.com",
    "password": "password"
}
```
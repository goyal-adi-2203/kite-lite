----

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

# Testing

## Backend

Run backend commands from the repository root.

### Requirements

- Go 1.27.1 or newer, as specified by the root `go.mod`.

### Run tests

Run all API tests:

```powershell
go test ./server/api/...
```

Show each test as it runs:

```powershell
go test -v ./server/api/...
```

Run tests for one package:

```powershell
go test ./server/api/internal/http
```

### Check coverage by package

```powershell
go test ./server/api/... -cover
```

### Check total coverage

Create a coverage profile, then print the overall total:

```powershell
go test ./server/api/... -coverprofile=coverage.out
go tool cover -func=coverage.out | Select-Object -Last 1
```

### Open Go's HTML coverage report

```powershell
go tool cover -html=coverage.out -o coverage.html
Start-Process .\coverage.html
```

The report highlights covered and uncovered source lines. Use the
`-cover` output above for a concise package-by-package summary.

### Generate the interactive gocov dashboard

Install `gocov` and `gocov-html` once:

```powershell
$previousToolchain = $env:GOTOOLCHAIN
try {
    $env:GOTOOLCHAIN = "go1.22.7"
    go install github.com/axw/gocov/gocov@v1.2.1
    if ($LASTEXITCODE -ne 0) { throw "gocov install failed" }
} finally {
    if ($null -eq $previousToolchain) {
        Remove-Item Env:GOTOOLCHAIN -ErrorAction SilentlyContinue
    } else {
        $env:GOTOOLCHAIN = $previousToolchain
    }
}

go install github.com/matm/gocov-html/cmd/gocov-html@v1.4.0
```

The older `gocov` dependency on `golang.org/x/tools` does not build with the
project's Go 1.27.1 toolchain. The temporary `GOTOOLCHAIN` setting builds only
the standalone `gocov` executable with Go 1.22.7; it does not change the
project's Go version. `gocov-html` installs with the normal Go toolchain.

Generate and open the report:

```powershell
gocov test ./server/api/... | gocov-html -t kit -r > coverage-dashboard.html
Start-Process .\coverage-dashboard.html
```

The report shows package/function coverage and clickable function details.
The `kit` theme provides the dashboard-style layout; `-r` puts lower-coverage
functions first. The result is static HTML, not a live dashboard.

## Frontend

Run frontend commands from the repository root unless noted otherwise.

### Requirements

- Node.js 22.12+, 24+, or 26+, and npm. These versions are supported by
  the installed Vitest version.

### Install dependencies

Run once after cloning the repository or changing dependencies:

```powershell
Push-Location .\client
npm install
Pop-Location
```

### Test location and use case

Frontend tests live in `client/tests/`, separate from application source.
Vitest runs the tests, with jsdom for browser-like behavior and React Testing
Library available for component tests.

The initial use case verifies API endpoint configuration in
`client/src/lib/envVars.ts`: use `VITE_API_BASE_URL` when configured, otherwise
fall back to `http://localhost:8080`.

### Run tests

Run tests once and exit:

```powershell
Push-Location .\client
npm run test:run
Pop-Location
```

Run tests in watch mode:

```powershell
Push-Location .\client
npm test
Pop-Location
```

### Interactive test UI

```powershell
Push-Location .\client
npm run test:ui
Pop-Location
```

### Generate and open the coverage dashboard

The command prints a text summary and writes an interactive HTML report for
frontend source files to `client/coverage/`.

```powershell
Push-Location .\client
npm run test:coverage
Start-Process .\coverage\index.html
Pop-Location
```

### Run lint and production build

```powershell
Push-Location .\client
npm run lint
npm run build
Pop-Location
```

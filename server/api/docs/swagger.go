package docs

import (
	_ "embed"
	nethttp "net/http"
)

//go:embed openapi.yaml
var openAPISpec []byte

func Register(mux *nethttp.ServeMux) {
	mux.HandleFunc("GET /openapi.yaml", func(w nethttp.ResponseWriter, _ *nethttp.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.WriteHeader(nethttp.StatusOK)
		_, _ = w.Write(openAPISpec)
	})

	mux.HandleFunc("GET /swagger/", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		if r.URL.Path == "/swagger/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html>
<html>
  <head>
    <meta charset="utf-8">
    <title>Kite Lite API</title>
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
  </head>
  <body>
    <div id="swagger-ui"></div>
    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
      SwaggerUIBundle({
        url: "/openapi.yaml",
        dom_id: "#swagger-ui",
        deepLinking: true,
        withCredentials: true,
        persistAuthorization: true
      });
    </script>
  </body>
</html>`))
			return
		}
		nethttp.NotFound(w, r)
	})

	mux.HandleFunc("GET /swagger", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		nethttp.Redirect(w, r, "/swagger/", nethttp.StatusTemporaryRedirect)
	})
}

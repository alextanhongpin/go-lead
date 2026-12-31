package api

import "embed"

// Docs holds the generated Redoc page and bundled OpenAPI spec, so the binary
// can serve them without depending on the working directory.
//
//go:embed gen/index.html gen/openapi.json gen/openapi.yaml
var Docs embed.FS

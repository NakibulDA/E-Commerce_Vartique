// Package docs embeds the OpenAPI 3 specification served at /api/docs/openapi.yaml.
package docs

import _ "embed"

//go:embed openapi.yaml
var OpenAPI []byte

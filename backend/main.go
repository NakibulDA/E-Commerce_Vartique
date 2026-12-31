// Convenience entry point so `go run .` works from the backend directory.
// The canonical binary is built from ./cmd/api.
package main

import "github.com/NakibulDA/E-Commerce_Vartique/backend/internal/app"

func main() { app.Run() }

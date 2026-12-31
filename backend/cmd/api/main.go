// Command api runs the Vartique World REST API.
//
//	api [serve|migrate|rollback|seed|seed-demo] [-seeds ../database/seeds]
package main

import "github.com/NakibulDA/E-Commerce_Vartique/backend/internal/app"

func main() { app.Run() }

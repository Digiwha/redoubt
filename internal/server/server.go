// Package server assembles Redoubt's HTTP router from every module's
// routes plus static asset serving.
package server

import (
	"database/sql"
	"net/http"

	"redoubt/internal/armory"
	"redoubt/internal/comms"
	"redoubt/internal/dashboard"
	"redoubt/internal/food"
	"redoubt/internal/settings"
	"redoubt/internal/water"
	"redoubt/web"
)

// New builds the top-level router. Each module registers its own routes
// directly onto the shared mux, so adding a module is mechanical: create
// its package with model/store/handler, then add one Register call here.
func New(db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.FileServerFS(web.StaticFS))

	settingsStore := settings.NewStore(db)
	foodStore := food.NewStore(db)
	waterStore := water.NewStore(db)
	armoryStore := armory.NewStore(db)
	commsStore := comms.NewStore(db)

	dashboard.Register(mux, settingsStore, foodStore, waterStore, armoryStore, commsStore)
	settings.Register(mux, settingsStore)
	food.Register(mux, foodStore)
	water.Register(mux, waterStore)
	armory.Register(mux, armoryStore)
	comms.Register(mux, commsStore)

	return mux
}

package settings

import (
	"net/http"
	"strconv"

	"redoubt/web"
)

// Register mounts the Settings module's routes onto mux.
func Register(mux *http.ServeMux, store *Store) {
	h := &handler{store: store}
	mux.HandleFunc("GET /settings/", h.page)
	mux.HandleFunc("POST /settings/", h.update)
}

type handler struct {
	store *Store
}

type formData struct {
	Settings Settings
	Saved    bool
}

func (h *handler) page(w http.ResponseWriter, r *http.Request) {
	st, err := h.store.Get()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderPage(w, "settings", formData{Settings: st}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) update(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	householdSize, err := strconv.Atoi(r.FormValue("household_size"))
	if err != nil || householdSize < 1 {
		http.Error(w, "household_size must be a positive integer", http.StatusBadRequest)
		return
	}
	st := Settings{
		HouseholdSize: householdSize,
		Units:         r.FormValue("units"),
		LocationLabel: r.FormValue("location_label"),
	}
	if err := h.store.Update(st); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	saved, err := h.store.Get()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderFragment(w, "settings_form", formData{Settings: saved, Saved: true}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

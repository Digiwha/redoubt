package food

import (
	"net/http"
	"strconv"

	"redoubt/internal/formutil"
	"redoubt/web"
)

// Register mounts the Food module's routes onto mux.
func Register(mux *http.ServeMux, store *Store) {
	h := &handler{store: store}
	mux.HandleFunc("GET /food/", h.page)
	mux.HandleFunc("GET /food/items/new", h.newForm)
	mux.HandleFunc("GET /food/items/{id}/edit", h.editForm)
	mux.HandleFunc("POST /food/items", h.create)
	mux.HandleFunc("PUT /food/items/{id}", h.update)
	mux.HandleFunc("DELETE /food/items/{id}", h.delete)
}

type handler struct {
	store *Store
}

func (h *handler) page(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderPage(w, "food", tableData{Items: items}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) newForm(w http.ResponseWriter, r *http.Request) {
	if err := web.RenderFragment(w, "food_form", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) editForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.Get(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err := web.RenderFragment(w, "food_form", &item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	item, err := parseItem(r, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := h.store.Create(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderTable(w, true)
}

func (h *handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := parseItem(r, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.store.Update(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderTable(w, true)
}

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderTable(w, false)
}

func (h *handler) renderTable(w http.ResponseWriter, resetForm bool) {
	items, err := h.store.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := tableData{Items: items, ResetForm: resetForm}
	if err := web.RenderFragment(w, "food_table", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// tableData is the shape both the full page and the food_table fragment
// render from, so the two stay in sync.
type tableData struct {
	Items     []Item
	ResetForm bool
}

func parseItem(r *http.Request, id int64) (Item, error) {
	if err := r.ParseForm(); err != nil {
		return Item{}, err
	}
	quantity, err := formutil.Float(r.FormValue("quantity"))
	if err != nil {
		return Item{}, err
	}
	calories, err := formutil.Float(r.FormValue("calories_per_unit"))
	if err != nil {
		return Item{}, err
	}
	return Item{
		ID:              id,
		Name:            r.FormValue("name"),
		Category:        r.FormValue("category"),
		Quantity:        quantity,
		Unit:            r.FormValue("unit"),
		CaloriesPerUnit: calories,
		ExpiresAt:       r.FormValue("expires_at"),
		Location:        r.FormValue("location"),
		Notes:           r.FormValue("notes"),
	}, nil
}

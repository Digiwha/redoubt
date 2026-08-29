package armory

import (
	"net/http"
	"strconv"

	"redoubt/internal/formutil"
	"redoubt/web"
)

// Register mounts the Armory module's routes onto mux: firearms, ammo,
// magazines, and the maintenance log, each as its own mechanical CRUD
// sub-entity sharing one Store.
func Register(mux *http.ServeMux, store *Store) {
	h := &handler{store: store}

	mux.HandleFunc("GET /armory/firearms/", h.firearmsPage)
	mux.HandleFunc("GET /armory/firearms/items/new", h.firearmNewForm)
	mux.HandleFunc("GET /armory/firearms/items/{id}/edit", h.firearmEditForm)
	mux.HandleFunc("POST /armory/firearms/items", h.firearmCreate)
	mux.HandleFunc("PUT /armory/firearms/items/{id}", h.firearmUpdate)
	mux.HandleFunc("DELETE /armory/firearms/items/{id}", h.firearmDelete)

	mux.HandleFunc("GET /armory/ammo/", h.ammoPage)
	mux.HandleFunc("GET /armory/ammo/items/new", h.ammoNewForm)
	mux.HandleFunc("GET /armory/ammo/items/{id}/edit", h.ammoEditForm)
	mux.HandleFunc("POST /armory/ammo/items", h.ammoCreate)
	mux.HandleFunc("PUT /armory/ammo/items/{id}", h.ammoUpdate)
	mux.HandleFunc("DELETE /armory/ammo/items/{id}", h.ammoDelete)

	mux.HandleFunc("GET /armory/magazines/", h.magazinesPage)
	mux.HandleFunc("GET /armory/magazines/items/new", h.magazineNewForm)
	mux.HandleFunc("GET /armory/magazines/items/{id}/edit", h.magazineEditForm)
	mux.HandleFunc("POST /armory/magazines/items", h.magazineCreate)
	mux.HandleFunc("PUT /armory/magazines/items/{id}", h.magazineUpdate)
	mux.HandleFunc("DELETE /armory/magazines/items/{id}", h.magazineDelete)

	mux.HandleFunc("GET /armory/maintenance/", h.maintenancePage)
	mux.HandleFunc("GET /armory/maintenance/items/new", h.maintenanceNewForm)
	mux.HandleFunc("GET /armory/maintenance/items/{id}/edit", h.maintenanceEditForm)
	mux.HandleFunc("POST /armory/maintenance/items", h.maintenanceCreate)
	mux.HandleFunc("PUT /armory/maintenance/items/{id}", h.maintenanceUpdate)
	mux.HandleFunc("DELETE /armory/maintenance/items/{id}", h.maintenanceDelete)
}

type handler struct {
	store *Store
}

// ---- Firearms ----

type firearmsTableData struct {
	Items     []Firearm
	ResetForm bool
}

func (h *handler) firearmsPage(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListFirearms()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderPage(w, "armory_firearms", firearmsTableData{Items: items}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) firearmNewForm(w http.ResponseWriter, r *http.Request) {
	if err := web.RenderFragment(w, "armory_firearms_form", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) firearmEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.GetFirearm(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err := web.RenderFragment(w, "armory_firearms_form", &item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) firearmCreate(w http.ResponseWriter, r *http.Request) {
	item, err := parseFirearm(r, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := h.store.CreateFirearm(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderFirearmsTable(w, true)
}

func (h *handler) firearmUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := parseFirearm(r, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.store.UpdateFirearm(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderFirearmsTable(w, true)
}

func (h *handler) firearmDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteFirearm(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderFirearmsTable(w, false)
}

func (h *handler) renderFirearmsTable(w http.ResponseWriter, resetForm bool) {
	items, err := h.store.ListFirearms()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := firearmsTableData{Items: items, ResetForm: resetForm}
	if err := web.RenderFragment(w, "armory_firearms_table", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseFirearm(r *http.Request, id int64) (Firearm, error) {
	if err := r.ParseForm(); err != nil {
		return Firearm{}, err
	}
	roundCount, err := formutil.Int(r.FormValue("round_count"))
	if err != nil {
		return Firearm{}, err
	}
	return Firearm{
		ID:           id,
		Name:         r.FormValue("name"),
		Make:         r.FormValue("make"),
		Model:        r.FormValue("model"),
		Caliber:      r.FormValue("caliber"),
		SerialNumber: r.FormValue("serial_number"),
		AcquiredDate: r.FormValue("acquired_date"),
		RoundCount:   roundCount,
		Location:     r.FormValue("location"),
		Notes:        r.FormValue("notes"),
	}, nil
}

// ---- Ammo ----

type ammoTableData struct {
	Items     []Ammo
	ResetForm bool
}

func (h *handler) ammoPage(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListAmmo()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderPage(w, "armory_ammo", ammoTableData{Items: items}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) ammoNewForm(w http.ResponseWriter, r *http.Request) {
	if err := web.RenderFragment(w, "armory_ammo_form", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) ammoEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.GetAmmo(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err := web.RenderFragment(w, "armory_ammo_form", &item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) ammoCreate(w http.ResponseWriter, r *http.Request) {
	item, err := parseAmmo(r, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := h.store.CreateAmmo(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderAmmoTable(w, true)
}

func (h *handler) ammoUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := parseAmmo(r, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.store.UpdateAmmo(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderAmmoTable(w, true)
}

func (h *handler) ammoDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteAmmo(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderAmmoTable(w, false)
}

func (h *handler) renderAmmoTable(w http.ResponseWriter, resetForm bool) {
	items, err := h.store.ListAmmo()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := ammoTableData{Items: items, ResetForm: resetForm}
	if err := web.RenderFragment(w, "armory_ammo_table", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseAmmo(r *http.Request, id int64) (Ammo, error) {
	if err := r.ParseForm(); err != nil {
		return Ammo{}, err
	}
	quantity, err := formutil.Int(r.FormValue("quantity"))
	if err != nil {
		return Ammo{}, err
	}
	return Ammo{
		ID:           id,
		Caliber:      r.FormValue("caliber"),
		Quantity:     quantity,
		Type:         r.FormValue("type"),
		AcquiredDate: r.FormValue("acquired_date"),
		Location:     r.FormValue("location"),
		Notes:        r.FormValue("notes"),
	}, nil
}

// ---- Magazines ----

type magazinesTableData struct {
	Items     []Magazine
	ResetForm bool
}

func (h *handler) magazinesPage(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListMagazines()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderPage(w, "armory_magazines", magazinesTableData{Items: items}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) magazineNewForm(w http.ResponseWriter, r *http.Request) {
	if err := web.RenderFragment(w, "armory_magazines_form", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) magazineEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.GetMagazine(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err := web.RenderFragment(w, "armory_magazines_form", &item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) magazineCreate(w http.ResponseWriter, r *http.Request) {
	item, err := parseMagazine(r, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := h.store.CreateMagazine(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderMagazinesTable(w, true)
}

func (h *handler) magazineUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := parseMagazine(r, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.store.UpdateMagazine(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderMagazinesTable(w, true)
}

func (h *handler) magazineDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteMagazine(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderMagazinesTable(w, false)
}

func (h *handler) renderMagazinesTable(w http.ResponseWriter, resetForm bool) {
	items, err := h.store.ListMagazines()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := magazinesTableData{Items: items, ResetForm: resetForm}
	if err := web.RenderFragment(w, "armory_magazines_table", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseMagazine(r *http.Request, id int64) (Magazine, error) {
	if err := r.ParseForm(); err != nil {
		return Magazine{}, err
	}
	capacity, err := formutil.Int(r.FormValue("capacity"))
	if err != nil {
		return Magazine{}, err
	}
	quantity, err := formutil.Int(r.FormValue("quantity"))
	if err != nil {
		return Magazine{}, err
	}
	return Magazine{
		ID:        id,
		Caliber:   r.FormValue("caliber"),
		Capacity:  capacity,
		Quantity:  quantity,
		Condition: r.FormValue("condition"),
		Notes:     r.FormValue("notes"),
	}, nil
}

// ---- Maintenance log ----

// maintenanceTableData backs both the full page and the table fragment. It
// carries the same Entry/Firearms fields as maintenanceFormData (Entry
// always nil here) so the table fragment's reset block can pass itself
// straight to the armory_maintenance_form template when ResetForm is set.
type maintenanceTableData struct {
	Items     []MaintenanceEntry
	Entry     *MaintenanceEntry
	Firearms  []Firearm
	ResetForm bool
}

// maintenanceFormData wraps a MaintenanceEntry (nil for a fresh form) with
// the firearm list needed to populate the firearm_id select.
type maintenanceFormData struct {
	Entry    *MaintenanceEntry
	Firearms []Firearm
}

func (h *handler) maintenancePage(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListMaintenance()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	firearms, err := h.store.ListFirearms()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := maintenanceTableData{Items: items, Firearms: firearms}
	if err := web.RenderPage(w, "armory_maintenance", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) maintenanceNewForm(w http.ResponseWriter, r *http.Request) {
	firearms, err := h.store.ListFirearms()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderFragment(w, "armory_maintenance_form", maintenanceFormData{Firearms: firearms}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) maintenanceEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	entry, err := h.store.GetMaintenance(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	firearms, err := h.store.ListFirearms()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderFragment(w, "armory_maintenance_form", maintenanceFormData{Entry: &entry, Firearms: firearms}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) maintenanceCreate(w http.ResponseWriter, r *http.Request) {
	entry, err := parseMaintenance(r, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := h.store.CreateMaintenance(entry); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderMaintenanceTable(w, true)
}

func (h *handler) maintenanceUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	entry, err := parseMaintenance(r, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.store.UpdateMaintenance(entry); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderMaintenanceTable(w, true)
}

func (h *handler) maintenanceDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteMaintenance(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderMaintenanceTable(w, false)
}

func (h *handler) renderMaintenanceTable(w http.ResponseWriter, resetForm bool) {
	items, err := h.store.ListMaintenance()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := maintenanceTableData{Items: items, ResetForm: resetForm}
	if resetForm {
		firearms, err := h.store.ListFirearms()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data.Firearms = firearms
	}
	if err := web.RenderFragment(w, "armory_maintenance_table", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseMaintenance(r *http.Request, id int64) (MaintenanceEntry, error) {
	if err := r.ParseForm(); err != nil {
		return MaintenanceEntry{}, err
	}
	firearmID, err := formutil.Int(r.FormValue("firearm_id"))
	if err != nil {
		return MaintenanceEntry{}, err
	}
	roundsFired, err := formutil.Int(r.FormValue("rounds_fired"))
	if err != nil {
		return MaintenanceEntry{}, err
	}
	return MaintenanceEntry{
		ID:          id,
		FirearmID:   firearmID,
		PerformedAt: r.FormValue("performed_at"),
		Description: r.FormValue("description"),
		RoundsFired: roundsFired,
		Notes:       r.FormValue("notes"),
	}, nil
}

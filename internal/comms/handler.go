package comms

import (
	"net/http"
	"strconv"

	"redoubt/web"
)

// Register mounts the Comms Log module's routes onto mux: frequencies,
// contacts, net schedules, message log, and signal reports, each as its
// own mechanical CRUD sub-entity sharing one Store.
func Register(mux *http.ServeMux, store *Store) {
	h := &handler{store: store}

	mux.HandleFunc("GET /comms/frequencies/", h.frequenciesPage)
	mux.HandleFunc("GET /comms/frequencies/items/new", h.frequencyNewForm)
	mux.HandleFunc("GET /comms/frequencies/items/{id}/edit", h.frequencyEditForm)
	mux.HandleFunc("POST /comms/frequencies/items", h.frequencyCreate)
	mux.HandleFunc("PUT /comms/frequencies/items/{id}", h.frequencyUpdate)
	mux.HandleFunc("DELETE /comms/frequencies/items/{id}", h.frequencyDelete)

	mux.HandleFunc("GET /comms/contacts/", h.contactsPage)
	mux.HandleFunc("GET /comms/contacts/items/new", h.contactNewForm)
	mux.HandleFunc("GET /comms/contacts/items/{id}/edit", h.contactEditForm)
	mux.HandleFunc("POST /comms/contacts/items", h.contactCreate)
	mux.HandleFunc("PUT /comms/contacts/items/{id}", h.contactUpdate)
	mux.HandleFunc("DELETE /comms/contacts/items/{id}", h.contactDelete)

	mux.HandleFunc("GET /comms/nets/", h.netsPage)
	mux.HandleFunc("GET /comms/nets/items/new", h.netNewForm)
	mux.HandleFunc("GET /comms/nets/items/{id}/edit", h.netEditForm)
	mux.HandleFunc("POST /comms/nets/items", h.netCreate)
	mux.HandleFunc("PUT /comms/nets/items/{id}", h.netUpdate)
	mux.HandleFunc("DELETE /comms/nets/items/{id}", h.netDelete)

	mux.HandleFunc("GET /comms/messages/", h.messagesPage)
	mux.HandleFunc("GET /comms/messages/items/new", h.messageNewForm)
	mux.HandleFunc("GET /comms/messages/items/{id}/edit", h.messageEditForm)
	mux.HandleFunc("POST /comms/messages/items", h.messageCreate)
	mux.HandleFunc("PUT /comms/messages/items/{id}", h.messageUpdate)
	mux.HandleFunc("DELETE /comms/messages/items/{id}", h.messageDelete)

	mux.HandleFunc("GET /comms/reports/", h.reportsPage)
	mux.HandleFunc("GET /comms/reports/items/new", h.reportNewForm)
	mux.HandleFunc("GET /comms/reports/items/{id}/edit", h.reportEditForm)
	mux.HandleFunc("POST /comms/reports/items", h.reportCreate)
	mux.HandleFunc("PUT /comms/reports/items/{id}", h.reportUpdate)
	mux.HandleFunc("DELETE /comms/reports/items/{id}", h.reportDelete)
}

type handler struct {
	store *Store
}

// ---- Frequencies ----

type frequenciesTableData struct {
	Items     []Frequency
	ResetForm bool
}

func (h *handler) frequenciesPage(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListFrequencies()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderPage(w, "comms_frequencies", frequenciesTableData{Items: items}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) frequencyNewForm(w http.ResponseWriter, r *http.Request) {
	if err := web.RenderFragment(w, "comms_frequencies_form", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) frequencyEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.GetFrequency(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err := web.RenderFragment(w, "comms_frequencies_form", &item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) frequencyCreate(w http.ResponseWriter, r *http.Request) {
	item, err := parseFrequency(r, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := h.store.CreateFrequency(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderFrequenciesTable(w, true)
}

func (h *handler) frequencyUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := parseFrequency(r, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.store.UpdateFrequency(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderFrequenciesTable(w, true)
}

func (h *handler) frequencyDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteFrequency(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderFrequenciesTable(w, false)
}

func (h *handler) renderFrequenciesTable(w http.ResponseWriter, resetForm bool) {
	items, err := h.store.ListFrequencies()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := frequenciesTableData{Items: items, ResetForm: resetForm}
	if err := web.RenderFragment(w, "comms_frequencies_table", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseFrequency(r *http.Request, id int64) (Frequency, error) {
	if err := r.ParseForm(); err != nil {
		return Frequency{}, err
	}
	return Frequency{
		ID:           id,
		Label:        r.FormValue("label"),
		FrequencyMHz: r.FormValue("frequency_mhz"),
		Mode:         r.FormValue("mode"),
		Tone:         r.FormValue("tone"),
		Notes:        r.FormValue("notes"),
	}, nil
}

// ---- Contacts ----

type contactsTableData struct {
	Items     []Contact
	ResetForm bool
}

func (h *handler) contactsPage(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListContacts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderPage(w, "comms_contacts", contactsTableData{Items: items}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) contactNewForm(w http.ResponseWriter, r *http.Request) {
	if err := web.RenderFragment(w, "comms_contacts_form", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) contactEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.GetContact(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err := web.RenderFragment(w, "comms_contacts_form", &item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) contactCreate(w http.ResponseWriter, r *http.Request) {
	item, err := parseContact(r, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := h.store.CreateContact(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderContactsTable(w, true)
}

func (h *handler) contactUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := parseContact(r, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.store.UpdateContact(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderContactsTable(w, true)
}

func (h *handler) contactDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteContact(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderContactsTable(w, false)
}

func (h *handler) renderContactsTable(w http.ResponseWriter, resetForm bool) {
	items, err := h.store.ListContacts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := contactsTableData{Items: items, ResetForm: resetForm}
	if err := web.RenderFragment(w, "comms_contacts_table", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseContact(r *http.Request, id int64) (Contact, error) {
	if err := r.ParseForm(); err != nil {
		return Contact{}, err
	}
	return Contact{
		ID:                 id,
		Name:               r.FormValue("name"),
		Callsign:           r.FormValue("callsign"),
		PreferredFrequency: r.FormValue("preferred_frequency"),
		Phone:              r.FormValue("phone"),
		Notes:              r.FormValue("notes"),
	}, nil
}

// ---- Net schedules ----

type netsTableData struct {
	Items     []NetSchedule
	ResetForm bool
}

func (h *handler) netsPage(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListNetSchedules()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderPage(w, "comms_nets", netsTableData{Items: items}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) netNewForm(w http.ResponseWriter, r *http.Request) {
	if err := web.RenderFragment(w, "comms_nets_form", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) netEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.GetNetSchedule(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err := web.RenderFragment(w, "comms_nets_form", &item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) netCreate(w http.ResponseWriter, r *http.Request) {
	item, err := parseNetSchedule(r, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := h.store.CreateNetSchedule(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderNetsTable(w, true)
}

func (h *handler) netUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := parseNetSchedule(r, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.store.UpdateNetSchedule(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderNetsTable(w, true)
}

func (h *handler) netDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteNetSchedule(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderNetsTable(w, false)
}

func (h *handler) renderNetsTable(w http.ResponseWriter, resetForm bool) {
	items, err := h.store.ListNetSchedules()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := netsTableData{Items: items, ResetForm: resetForm}
	if err := web.RenderFragment(w, "comms_nets_table", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseNetSchedule(r *http.Request, id int64) (NetSchedule, error) {
	if err := r.ParseForm(); err != nil {
		return NetSchedule{}, err
	}
	return NetSchedule{
		ID:           id,
		Name:         r.FormValue("name"),
		FrequencyRef: r.FormValue("frequency_ref"),
		DayTime:      r.FormValue("day_time"),
		Notes:        r.FormValue("notes"),
	}, nil
}

// ---- Message log ----

type messagesTableData struct {
	Items     []Message
	ResetForm bool
}

func (h *handler) messagesPage(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListMessages()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderPage(w, "comms_messages", messagesTableData{Items: items}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) messageNewForm(w http.ResponseWriter, r *http.Request) {
	if err := web.RenderFragment(w, "comms_messages_form", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) messageEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.GetMessage(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err := web.RenderFragment(w, "comms_messages_form", &item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) messageCreate(w http.ResponseWriter, r *http.Request) {
	item, err := parseMessage(r, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := h.store.CreateMessage(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderMessagesTable(w, true)
}

func (h *handler) messageUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := parseMessage(r, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.store.UpdateMessage(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderMessagesTable(w, true)
}

func (h *handler) messageDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteMessage(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderMessagesTable(w, false)
}

func (h *handler) renderMessagesTable(w http.ResponseWriter, resetForm bool) {
	items, err := h.store.ListMessages()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := messagesTableData{Items: items, ResetForm: resetForm}
	if err := web.RenderFragment(w, "comms_messages_table", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseMessage(r *http.Request, id int64) (Message, error) {
	if err := r.ParseForm(); err != nil {
		return Message{}, err
	}
	return Message{
		ID:           id,
		LoggedAt:     r.FormValue("logged_at"),
		FromParty:    r.FormValue("from_party"),
		ToParty:      r.FormValue("to_party"),
		FrequencyRef: r.FormValue("frequency_ref"),
		Summary:      r.FormValue("summary"),
		Notes:        r.FormValue("notes"),
	}, nil
}

// ---- Signal reports ----

type reportsTableData struct {
	Items     []SignalReport
	ResetForm bool
}

func (h *handler) reportsPage(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListSignalReports()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := web.RenderPage(w, "comms_reports", reportsTableData{Items: items}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) reportNewForm(w http.ResponseWriter, r *http.Request) {
	if err := web.RenderFragment(w, "comms_reports_form", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) reportEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.GetSignalReport(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err := web.RenderFragment(w, "comms_reports_form", &item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *handler) reportCreate(w http.ResponseWriter, r *http.Request) {
	item, err := parseSignalReport(r, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := h.store.CreateSignalReport(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderReportsTable(w, true)
}

func (h *handler) reportUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := parseSignalReport(r, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.store.UpdateSignalReport(item); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderReportsTable(w, true)
}

func (h *handler) reportDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteSignalReport(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.renderReportsTable(w, false)
}

func (h *handler) renderReportsTable(w http.ResponseWriter, resetForm bool) {
	items, err := h.store.ListSignalReports()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := reportsTableData{Items: items, ResetForm: resetForm}
	if err := web.RenderFragment(w, "comms_reports_table", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseSignalReport(r *http.Request, id int64) (SignalReport, error) {
	if err := r.ParseForm(); err != nil {
		return SignalReport{}, err
	}
	return SignalReport{
		ID:           id,
		LoggedAt:     r.FormValue("logged_at"),
		Contact:      r.FormValue("contact"),
		FrequencyRef: r.FormValue("frequency_ref"),
		Report:       r.FormValue("report"),
		Notes:        r.FormValue("notes"),
	}, nil
}

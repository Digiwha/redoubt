// Package dashboard renders the household overview: Food & Water's shared
// "days of supply" calculator, plus at-a-glance summaries of every other
// module (Armory, Comms, Settings) so the dashboard is a jumping-off point
// for the whole app, not just Food/Water.
package dashboard

import (
	"net/http"

	"redoubt/internal/armory"
	"redoubt/internal/comms"
	"redoubt/internal/expiry"
	"redoubt/internal/food"
	"redoubt/internal/settings"
	"redoubt/internal/water"
	"redoubt/web"
)

const (
	caloriesPerPersonPerDay = 2000
	// litersPerPersonPerDay is the standard prepper-guidance figure for
	// drinking + basic hygiene water (~1 US gallon/day, rounded to a clean
	// metric number).
	litersPerPersonPerDay = 4
)

type deps struct {
	settings *settings.Store
	food     *food.Store
	water    *water.Store
	armory   *armory.Store
	comms    *comms.Store
}

// Register mounts the dashboard route ("/") onto mux.
func Register(mux *http.ServeMux, settingsStore *settings.Store, foodStore *food.Store, waterStore *water.Store, armoryStore *armory.Store, commsStore *comms.Store) {
	d := &deps{settings: settingsStore, food: foodStore, water: waterStore, armory: armoryStore, comms: commsStore}
	mux.HandleFunc("GET /{$}", d.page)
}

type viewData struct {
	HouseholdSize     int
	LocationLabel     string
	TotalCalories     float64
	FoodDaysOfSupply  float64
	TotalLiters       float64
	WaterDaysOfSupply float64
	ExpiringFood      []food.Item
	ExpiringWater     []water.Item
	SoonWindowDays    int

	FirearmsCount  int64
	AmmoRounds     int64
	MagazinesCount int64

	FrequenciesCount  int64
	ContactsCount     int64
	NetSchedulesCount int64
}

func (d *deps) page(w http.ResponseWriter, r *http.Request) {
	st, err := d.settings.Get()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	totalCalories, err := d.food.TotalCalories()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	totalLiters, err := d.water.TotalLiters()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	expiringFood, err := d.food.ExpiringWithin(expiry.SoonWindowDays)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	expiringWater, err := d.water.ExpiringWithin(expiry.SoonWindowDays)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	firearmsCount, err := d.armory.CountFirearms()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ammoRounds, err := d.armory.TotalAmmoRounds()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	magazinesCount, err := d.armory.TotalMagazines()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	frequenciesCount, err := d.comms.CountFrequencies()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	contactsCount, err := d.comms.CountContacts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	netSchedulesCount, err := d.comms.CountNetSchedules()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	view := viewData{
		HouseholdSize:  st.HouseholdSize,
		LocationLabel:  st.LocationLabel,
		TotalCalories:  totalCalories,
		TotalLiters:    totalLiters,
		ExpiringFood:   expiringFood,
		ExpiringWater:  expiringWater,
		SoonWindowDays: expiry.SoonWindowDays,

		FirearmsCount:  firearmsCount,
		AmmoRounds:     ammoRounds,
		MagazinesCount: magazinesCount,

		FrequenciesCount:  frequenciesCount,
		ContactsCount:     contactsCount,
		NetSchedulesCount: netSchedulesCount,
	}
	if st.HouseholdSize > 0 {
		view.FoodDaysOfSupply = totalCalories / float64(st.HouseholdSize) / caloriesPerPersonPerDay
		view.WaterDaysOfSupply = totalLiters / float64(st.HouseholdSize) / litersPerPersonPerDay
	}

	if err := web.RenderPage(w, "dashboard", view); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

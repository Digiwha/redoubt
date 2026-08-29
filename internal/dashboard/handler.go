// Package dashboard renders the combined "days of supply" view for Food &
// Water, per the brief's shared calculator: total calories / household /
// 2000 per day, and total gallons / household / 1 gal per day.
package dashboard

import (
	"net/http"

	"redoubt/internal/expiry"
	"redoubt/internal/food"
	"redoubt/internal/settings"
	"redoubt/internal/water"
	"redoubt/web"
)

const (
	caloriesPerPersonPerDay = 2000
	gallonsPerPersonPerDay  = 1
)

type deps struct {
	settings *settings.Store
	food     *food.Store
	water    *water.Store
}

// Register mounts the dashboard route ("/") onto mux.
func Register(mux *http.ServeMux, settingsStore *settings.Store, foodStore *food.Store, waterStore *water.Store) {
	d := &deps{settings: settingsStore, food: foodStore, water: waterStore}
	mux.HandleFunc("GET /{$}", d.page)
}

type viewData struct {
	HouseholdSize     int
	Units             string
	TotalCalories     float64
	FoodDaysOfSupply  float64
	TotalGallons      float64
	WaterDaysOfSupply float64
	ExpiringFood      []food.Item
	ExpiringWater     []water.Item
	SoonWindowDays    int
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
	totalGallons, err := d.water.TotalGallons()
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

	view := viewData{
		HouseholdSize:  st.HouseholdSize,
		Units:          st.Units,
		TotalCalories:  totalCalories,
		TotalGallons:   totalGallons,
		ExpiringFood:   expiringFood,
		ExpiringWater:  expiringWater,
		SoonWindowDays: expiry.SoonWindowDays,
	}
	if st.HouseholdSize > 0 {
		view.FoodDaysOfSupply = totalCalories / float64(st.HouseholdSize) / caloriesPerPersonPerDay
		view.WaterDaysOfSupply = totalGallons / float64(st.HouseholdSize) / gallonsPerPersonPerDay
	}

	if err := web.RenderPage(w, "dashboard", view); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

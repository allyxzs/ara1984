package main

import "fmt"

// Food photography planner: styling, light and shot list.

type PlanInput struct {
	Dish  string `json:"dish"`
	Light string `json:"light"`
	Angle string `json:"angle"`
	Props int    `json:"props"`
	Shots int    `json:"shots"`
}

type PlanResult struct {
	Dish             string   `json:"dish"`
	ShotList         []string `json:"shot_list"`
	Aperture         string   `json:"aperture"`
	ISO              int      `json:"iso"`
	Shutter          string   `json:"shutter"`
	WhiteBalanceK    int      `json:"white_balance_k"`
	TotalMinutes     int      `json:"total_minutes"`
	StylingChecklist []string `json:"styling_checklist"`
	Warnings         []string `json:"warnings"`
}

type shotSpec struct {
	code    string
	minutes int
}

var shotCatalog = []shotSpec{
	{"hero", 18}, {"overhead_flatlay", 10}, {"detail_texture", 8},
	{"process_hands", 12}, {"lifestyle_table", 10}, {"ingredient_story", 6},
	{"steam_moment", 5}, {"bite_cross_section", 7},
}

var lightSpecs = map[string]struct {
	iso, wb  int
	shutter  string
	aperture string
}{
	"window_north":     {200, 5500, "1/125", "f/4"},
	"window_side":      {200, 5500, "1/125", "f/4"},
	"golden_hour":      {100, 4800, "1/250", "f/2.8"},
	"overhead_softbox": {100, 5600, "1/160", "f/5.6"},
	"candlelight":      {1600, 3200, "1/60", "f/1.8"},
}

var dishStyling = map[string]string{
	"pasta": "twirl_pasta", "burger": "stack_burger", "salad_bowl": "mist_greens",
	"soup": "swirl_soup", "dessert": "dust_dessert", "coffee": "foam_coffee",
	"breakfast": "yolk_breakfast", "tacos": "stand_tacos",
}

func demoInput() PlanInput {
	return PlanInput{Dish: "pasta", Light: "window_side", Angle: "45_degrees", Props: 4, Shots: 6}
}

func planShoot(in PlanInput) (PlanResult, error) {
	style, ok := dishStyling[in.Dish]
	if !ok {
		return PlanResult{}, fmt.Errorf("unknown dish %q", in.Dish)
	}
	light, ok := lightSpecs[in.Light]
	if !ok {
		return PlanResult{}, fmt.Errorf("unknown light %q", in.Light)
	}
	switch in.Angle {
	case "overhead", "45_degrees", "eye_level", "macro":
	default:
		return PlanResult{}, fmt.Errorf("unknown angle %q", in.Angle)
	}
	if in.Props < 0 || in.Props > 20 {
		return PlanResult{}, fmt.Errorf("props must be between 0 and 20")
	}
	if in.Shots < 1 || in.Shots > len(shotCatalog) {
		return PlanResult{}, fmt.Errorf("shots must be between 1 and %d", len(shotCatalog))
	}
	res := PlanResult{Dish: in.Dish, Warnings: []string{},
		ISO: light.iso, Shutter: light.shutter, WhiteBalanceK: light.wb, Aperture: light.aperture}
	// Angle overrides the aperture starting point.
	switch in.Angle {
	case "overhead":
		res.Aperture = "f/5.6"
	case "eye_level":
		res.Aperture = "f/2.8"
	case "macro":
		res.Aperture = "f/8"
	}
	for _, s := range shotCatalog[:in.Shots] {
		res.ShotList = append(res.ShotList, s.code)
		res.TotalMinutes += s.minutes
	}
	res.StylingChecklist = []string{style, "garnish_last", "wipe_rims", "odd_numbers", "negative_space"}
	if in.Props > 7 {
		res.Warnings = append(res.Warnings, "too_many_props")
	}
	if in.Light == "candlelight" {
		res.Warnings = append(res.Warnings, "candle_low_light")
	}
	if in.Angle == "macro" {
		res.Warnings = append(res.Warnings, "macro_shallow")
	}
	if in.Light == "golden_hour" {
		res.Warnings = append(res.Warnings, "golden_window_short")
	}
	return res, nil
}

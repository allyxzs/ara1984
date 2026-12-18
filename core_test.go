package main

import "testing"

func TestDemoPasta(t *testing.T) {
	r, err := planShoot(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.ShotList) != 6 || r.ShotList[0] != "hero" || r.TotalMinutes != 64 {
		t.Errorf("shots/minutes: %+v", r)
	}
	if r.Aperture != "f/4" || r.ISO != 200 || r.Shutter != "1/125" || r.WhiteBalanceK != 5500 {
		t.Errorf("camera: %+v", r)
	}
	if r.StylingChecklist[0] != "twirl_pasta" || len(r.Warnings) != 0 {
		t.Errorf("checklist/warnings: %+v", r)
	}
}

func TestAnglesAndWarnings(t *testing.T) {
	in := demoInput()
	in.Angle = "macro"
	in.Light = "candlelight"
	in.Props = 9
	r, _ := planShoot(in)
	if r.Aperture != "f/8" || r.ISO != 1600 || len(r.Warnings) != 3 {
		t.Errorf("macro candle: %+v", r)
	}
	in = demoInput()
	in.Angle = "overhead"
	in.Shots = 8
	r, _ = planShoot(in)
	if r.Aperture != "f/5.6" || r.TotalMinutes != 76 {
		t.Errorf("overhead full list: %+v", r)
	}
}

func TestValidation(t *testing.T) {
	in := demoInput()
	in.Dish = "pizza"
	if _, err := planShoot(in); err == nil {
		t.Error("unknown dish accepted")
	}
	in = demoInput()
	in.Shots = 99
	if _, err := planShoot(in); err == nil {
		t.Error("shots range not enforced")
	}
	in = demoInput()
	in.Light = "flash"
	if _, err := planShoot(in); err == nil {
		t.Error("unknown light accepted")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Error("grafico not deterministic")
	}
}

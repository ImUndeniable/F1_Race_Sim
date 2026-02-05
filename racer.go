package main

import (
	"math/rand/v2"
	"time"
)

type TelemetryData struct {
	Driver string
	Speed  float64
	Fuel   float64
	Tires  float64
}

type Racer interface {
	Race(events chan<- TelemetryData)
}

type F1Car struct {
	Name string
	Team string
}

type MockRacer struct {
	Name        string
	ForcedFuel  float64
	ForcedTires float64
}

func (m MockRacer) Race(events chan<- TelemetryData) {
	data := TelemetryData{
		Driver: m.Name,
		Speed:  0.0,
		Fuel:   m.ForcedFuel,
		Tires:  m.ForcedTires,
	}

	events <- data

}

func (c F1Car) Race(events chan<- TelemetryData) {
	fuel := 100.0
	tires := 100.0

	for {
		speed := rand.Float64()*200.0 + 100.0
		fuel -= 0.5
		tires -= rand.Float64() * 1.5

		data := TelemetryData{
			Driver: c.Name,
			Speed:  speed,
			Fuel:   fuel,
			Tires:  tires,
		}

		events <- data

		time.Sleep(100 * time.Millisecond)

		if fuel <= 0 || tires <= 0 {
			return
		}
	}
}

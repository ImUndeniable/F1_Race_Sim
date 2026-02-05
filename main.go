package main

import (
	"fmt"
	"sync"
)

func MonitorRace(events <-chan TelemetryData, wgMonitor *sync.WaitGroup) {
	defer wgMonitor.Done()
	for data := range events {
		fmt.Printf("[%s] Speed: %.0f km/h | Fuel: %.1f%% | Tires: %.1f%%\n",
			data.Driver, data.Speed, data.Fuel, data.Tires)

		if data.Tires < 20.0 {
			fmt.Printf("⚠️  BOX BOX BOX! %s has critical tire wear! ⚠️\n", data.Driver)
		}
	}
}

func main() {

	//var wg sync.WaitGroup
	raceEvents := make(chan TelemetryData, 10)

	verstappen := F1Car{Name: "Verstappen", Team: "Ferrari"}
	hamilton := F1Car{Name: "Hamilton", Team: "Mercedes"}
	norris := F1Car{Name: "Norris", Team: "McLaren"}

	//Test1
	//testCar1 := MockRacer{Name: "TestDriver_Safe", ForcedFuel: 80, ForcedTires: 50}
	//testCar2 := MockRacer{Name: "TestDriver_Danger", ForcedFuel: 80, ForcedTires: 10}

	var wgMonitor sync.WaitGroup
	var wgRacers sync.WaitGroup

	wgMonitor.Add(1)
	go MonitorRace(raceEvents, &wgMonitor)

	runRacer := func(r Racer) {
		defer wgRacers.Done()
		r.Race(raceEvents)
	}

	cars := []F1Car{verstappen, hamilton, norris}
	for _, car := range cars {
		wgRacers.Add(1)
		go runRacer(car)
	}

	go func() {
		wgRacers.Wait()
		close(raceEvents)
	}()

	fmt.Println("🚦 LIGHTS OUT AND AWAY WE GO! 🚦")

	wgMonitor.Wait()
	fmt.Println("🏁 RACE FINISHED! 🏁")

}

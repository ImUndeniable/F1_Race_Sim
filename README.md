# 🏎️ Project Pit-Wall: Concurrent F1 Telemetry System

**Project Pit-Wall** is a high-speed telemetry processing engine built in Go. It simulates a live Formula 1 race where multiple cars (Producers) generate real-time data, and a central "Pit Wall" (Consumer) analyzes the stream for critical events using concurrency patterns.

This project demonstrates how to build resilient, decoupled systems using **Dependency Injection** and **Goroutines** without relying on external frameworks.

## 🚀 Key Features

* **Concurrent Simulation:** Each F1 car runs as an autonomous **Goroutine**, simulating fuel burn, tire degradation, and lap times independently.
* **Fan-In Data Aggregation:** Uses Go **Channels** to aggregate telemetry from multiple sources into a single decision-making pipeline.
* **Dependency Injection (DI):** Decouples the "Engine" from the "Driver" using the `Racer` interface. This allows swapping real cars for **Mock Racers** to test critical alerts instantly.
* **Graceful Shutdown:** Implements a "Race Director" pattern using `sync.WaitGroup` to ensure all cars finish and resources close cleanly (zero deadlocks).
* **Real-time Alerts:** The Pit Wall monitors the stream and triggers "BOX BOX" alerts when tire health drops below critical thresholds.

## 🛠️ Tech Stack

* **Language:** Go (Golang)
* **Concurrency:** Goroutines, Buffered Channels, WaitGroups
* **Architecture:** Producer-Consumer, Dependency Injection
* **Testing:** Interface-based Mocking

## 🏗️ Architecture

1.  **The Racers (Producers):** Structs implementing the `Racer` interface generate `TelemetryData` packets.
2.  **The Radio (Channel):** A buffered channel acts as the thread-safe pipe between cars and the pit wall.
3.  **The Pit Wall (Consumer):** A dedicated Goroutine reads the channel and applies business logic (e.g., tire checks).
4.  **The Race Director:** A background coordinator that waits for all cars to retire and closes the channel to prevent leaks/deadlocks.

## 🏃‍♂️ How to Run

1.  **Clone the repo:**
    ```bash
    git clone [https://github.com/yourusername/f1-telemetry.git](https://github.com/yourusername/f1-telemetry.git)
    cd f1-telemetry
    ```

2.  **Start the Race:**
    ```bash
    go run .
    ```

## 🧪 Sample Output

```text
🚦 LIGHTS OUT AND AWAY WE GO! 🚦
[Verstappen] Speed: 312 km/h | Fuel: 88.5% | Tires: 92.1%
[Hamilton]   Speed: 305 km/h | Fuel: 89.0% | Tires: 91.5%
...
[Norris]     Speed: 320 km/h | Fuel: 15.2% | Tires: 18.4%
⚠️  BOX BOX BOX! Norris has critical tire wear! ⚠️
...
❌ Verstappen RETIRED from the race!
❌ Hamilton RETIRED from the race!
🏁 RACE FINISHED! 🏁

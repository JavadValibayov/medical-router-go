package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// --- CONFIGURATION ---
const WORKER_POOL_SIZE = 5

// --- DATA STRUCTURES ---
type MedicalPacket struct {
	PacketID   string `json:"packet_id"`
	Department string `json:"department"` // e.g., "CARDIO", "NEURO"
	Payload    string `json:"payload"`
	Priority   int    `json:"priority"`
}

// --- WORKER POOL (The "Complex" Concurrency Part) ---
func worker(id int, jobs <-chan MedicalPacket, wg *sync.WaitGroup) {
	defer wg.Done()
	for packet := range jobs {
		// Simulate high-speed routing logic
		fmt.Printf("[Worker %d] Routing packet %s to %s Department...\n", id, packet.PacketID, packet.Department)
		
		// Artificial latency (microseconds) to simulate network hop
		time.Sleep(10 * time.Millisecond) 
	}
}

// --- HTTP HANDLER ---
func ingestHandler(jobs chan<- MedicalPacket) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var packet MedicalPacket
		if err := json.NewDecoder(r.Body).Decode(&packet); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		// Non-blocking send to the job channel
		select {
		case jobs <- packet:
			w.WriteHeader(http.StatusAccepted)
			fmt.Fprintf(w, "Packet %s queued for routing.", packet.PacketID)
		default:
			http.Error(w, "Router Overloaded - Dropping Packet", http.StatusServiceUnavailable)
		}
	}
}

// --- MAIN ENTRYPOINT ---
func main() {
	// Buffered Channel (The Pipeline)
	jobs := make(chan MedicalPacket, 100)
	var wg sync.WaitGroup

	// Start the Worker Pool (Goroutines)
	fmt.Printf("🚀 Starting High-Speed Medical Router with %d concurrent workers...\n", WORKER_POOL_SIZE)
	for w := 1; w <= WORKER_POOL_SIZE; w++ {
		wg.Add(1)
		go worker(w, jobs, &wg)
	}

	// Start HTTP Server
	http.HandleFunc("/route", ingestHandler(jobs))
	
	serverPort := ":9090"
	fmt.Printf("📡 Listening on port %s\n", serverPort)
	if err := http.ListenAndServe(serverPort, nil); err != nil {
		log.Fatal(err)
	}
	
	// Cleanup (Unreachable in this server example, but good practice)
	close(jobs)
	wg.Wait()
}
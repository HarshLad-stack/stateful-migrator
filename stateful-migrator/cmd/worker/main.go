package main

import (
	"context"
	"encoding/gob"
	"flag"
	"fmt"
	"log"
	"stateful-migrator/internal/network"
	"stateful-migrator/pkg/teleporter"
	"time"
)

func init() {
	// Register the slice type so GOB can serialize the weights
	gob.Register([]float64{})
}

func main() {
	fresh := flag.Bool("new", false, "Start a fresh task instead of waiting")
	target := flag.String("target", "localhost:9000", "Where to send the task back")
	flag.Parse()

	if *fresh {
		fmt.Println("✨ Starting a BRAND NEW task...")
		startFreshTask(*target)
		return
	}

	fmt.Println("🟢 WORKER: Waiting for Incoming Teleportation...")
	envelope, err := network.ReceiveTask("8080")
	if err != nil {
		log.Fatalf("Worker Error: %v", err)
	}

	resumeTask(envelope.TaskID, envelope.TaskType, envelope.Payload, *target)
}

func startFreshTask(target string) {
	// FIXED: map[string]interface{} instead of string_interface
	state := map[string]interface{}{
		"epoch":   0,
		"loss":    1.5,
		"weights": []float64{0.1, 0.1},
	}
	resumeTask("New-Task", "NeuralNet", state, target)
}

func resumeTask(id, t string, state map[string]interface{}, target string) {
	// Updated to 5 arguments to match the new SDK
	teleporter.Run(id, t, state, target, func(ctx context.Context, s map[string]interface{}) {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				s["epoch"] = s["epoch"].(int) + 1
				// Loss simulation
				s["loss"] = s["loss"].(float64) * 0.99
				time.Sleep(800 * time.Millisecond)
			}
		}
	})
}

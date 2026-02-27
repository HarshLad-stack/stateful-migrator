package main

import (
	"context"
	"encoding/gob"
	"flag"
	"fmt"
	"stateful-migrator/pkg/teleporter"
	"time"
)

func init() {
	gob.Register([]float64{})
}

func main() {
	// CLI flag to avoid hardcoding IPs
	target := flag.String("target", "localhost:8080", "The IP:Port of the worker")
	flag.Parse()

	initialState := map[string]interface{}{
		"epoch":   0,
		"loss":    1.5,
		"weights": []float64{0.12, -0.5, 0.88, 0.23},
	}

	fmt.Printf("🛰️  MASTER: Targeting %s\n", *target)

	teleporter.Run("NN-Model-v1", "NeuralNet", initialState, *target, func(ctx context.Context, state map[string]interface{}) {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				state["epoch"] = state["epoch"].(int) + 1
				state["loss"] = state["loss"].(float64) * 0.98
				time.Sleep(800 * time.Millisecond)
			}
		}
	})
}

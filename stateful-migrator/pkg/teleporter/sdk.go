package teleporter

import (
	"context"
	"fmt"
	"stateful-migrator/internal/network"
	"stateful-migrator/internal/tui" // Import your new TUI package
	"stateful-migrator/pkg/models"
	"time"

	"github.com/eiannone/keyboard"
)

func Run(taskID string, taskType string, state map[string]interface{}, targetAddr string, workFunc func(ctx context.Context, s map[string]interface{})) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 1. KEYBOARD LISTENER (Run this FIRST)
	go func() {
		if err := keyboard.Open(); err != nil {
			return
		}
		defer keyboard.Close()

		for {
			char, key, _ := keyboard.GetKey()

			// Detect 'M' or 'm'
			if char == 'm' || char == 'M' {
				// Signal everything to stop immediately
				cancel()

				envelope := models.MigrationEnvelope{
					TaskID:        taskID,
					TaskType:      taskType,
					Status:        models.StatusMigrating,
					Payload:       state,
					ReturnAddress: "localhost:9000",
					Timestamp:     time.Now(),
				}

				fmt.Print("\033[H\033[2J") // Clear screen one last time
				fmt.Printf("🚀 TELEPORTING to %s...\n", targetAddr)

				err := network.SendTaskReliably(targetAddr, envelope)
				if err != nil {
					fmt.Printf("❌ FAILED: %v\n", err)
					time.Sleep(2 * time.Second)
				}
				return // Exit goroutine
			}

			if key == keyboard.KeyEsc || char == 'q' || char == 'Q' {
				cancel()
				return
			}
		}
	}()

	// 2. UI REFRESH
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				// Only clear and draw if the context is still active
				fmt.Print("\033[H\033[2J")
				metrics := fmt.Sprintf("Epoch: %v | Loss: %.4f", state["epoch"], state["loss"])
				fmt.Print(tui.RenderDashboard(taskID, "ACTIVE", metrics))
				time.Sleep(500 * time.Millisecond)
			}
		}
	}()

	// 3. START WORK (Blocks here)
	workFunc(ctx, state)
}

// 2. KEYBOARD LISTENER GOROUTINE

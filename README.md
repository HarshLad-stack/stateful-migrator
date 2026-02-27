# 🛰️ Stateful-Migrator (Go-Teleport)

A high-performance **Process Migration Engine** built in Go that allows live, stateful offloading of computational tasks across networked hardware nodes without losing progress.



## 🌟 The "Teleport" Concept
This project solves the problem of "Computation Mobility." Instead of stopping a task, saving a file, and restarting it on a more powerful machine, **Stateful-Migrator** captures the live memory state (RAM) of a running process and "beams" it over TCP to a remote worker.

### The "Placement-Ready" Technical Specs:
* **State Encapsulation:** Generic `map[string]interface{}` state handling (Task-Agnostic).
* **Wire Protocol:** Custom binary handshake using Go's `encoding/gob`.
* **Concurrency:** Context-driven interrupt handling for graceful state serialization.
* **TUI:** Real-time dashboard built with `lipgloss` for monitoring migration status.

## 🏗️ System Architecture
1. **Master Node (Laptop):** Executes the logic and monitors the state. Upon user interrupt (`M` key), it serializes the current context and triggers a TCP stream.
2. **Worker Node (Ryzen PC):** A dormant listener that waits for a `MigrationEnvelope`. Upon receipt, it hydrates the local logic with the remote state and resumes execution.



## 🚀 How to Run

1. Networking Prerequisites
Same Network: Ensure both machines are connected to the same Wi-Fi/LAN.

Firewall: Allow 8080 (TCP) through Windows Firewall on both machines.

2. Identify the Target (Desktop PC)
Find the local IP of the machine that will receive the task:

Open terminal on the PC.

Run ipconfig.

Locate the IPv4 Address (e.g., 192.168.xx.xx).

3. Start the Receiver (Desktop PC)
Run the worker instance. It will sit in a "Listening" state, ready to catch a live process.

Bash
# From the project root
go run cmd/worker/main.go
Output: 🟢 WORKER: Waiting for Incoming Teleportation...

4. Start the Source (Laptop)
Run the master instance on your laptop, pointing it to the PC's IP.

Bash
# Replace with your PC's actual IP
go run cmd/master/main.go -target 192.168.xx.xx:8080
Output: The TUI Dashboard appears and the Epochs begin counting.

5. Trigger the Teleport
Focus the Laptop terminal.

Press the M key.


The Magic: The laptop process will serialize its state, send it over TCP, and shut down. The Desktop PC will instantly resume the count from the exact same Epoch.

🛠️ Build for "Unknown" Machines
If the target machine doesn't have Go installed, you can compile a standalone binary on your laptop and move it over.

Build for Windows:

Bash
go build -o teleport.exe cmd/worker/main.go
Move teleport.exe to the other PC and simply double-click it to start the listener.

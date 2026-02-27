package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"stateful-migrator/pkg/models"
)

func main() {
	fmt.Println("🧪 Testing Generic Snapshot Serialization...")

	// 1. Create a fake complex state
	original := models.MigrationEnvelope{
		TaskID: "Test-Task",
		Payload: map[string]interface{}{
			"weights": []float64{0.1, 0.5, 0.9},
			"epoch":   50,
		},
	}

	// 2. Serialize to Buffer
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(original); err != nil {
		fmt.Println("❌ Serialization Failed:", err)
		return
	}

	// 3. Deserialize back
	var decoded models.MigrationEnvelope
	dec := gob.NewDecoder(&buf)
	if err := dec.Decode(&decoded); err != nil {
		fmt.Println("❌ Deserialization Failed:", err)
		return
	}

	fmt.Printf("✅ Success! Recovered Task ID: %s, Epoch: %v\n", decoded.TaskID, decoded.Payload["epoch"])
}

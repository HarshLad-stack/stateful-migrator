package network

import (
	"encoding/gob"
	"fmt"
	"net"
	"stateful-migrator/pkg/models"
)

// SendTaskReliably now accepts the Generic Envelope
func SendTaskReliably(address string, envelope models.MigrationEnvelope) error {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return err
	}
	defer conn.Close()

	encoder := gob.NewEncoder(conn)
	decoder := gob.NewDecoder(conn)

	// 1. Request Migration
	fmt.Println("Master -> Sending Migration Request...")
	encoder.Encode(models.NetworkMessage{
		Type:    models.MsgRequest,
		Payload: envelope,
	})

	// 2. Wait for Ready
	var response models.NetworkMessage
	if err := decoder.Decode(&response); err != nil || response.Type != models.MsgReady {
		return fmt.Errorf("worker not ready or rejected request")
	}

	// 3. Stream the Actual Data
	fmt.Println("Master -> Streaming Generic State...")
	encoder.Encode(models.NetworkMessage{
		Type:    models.MsgData,
		Payload: envelope,
	})

	// 4. Wait for ACK
	if err := decoder.Decode(&response); err != nil || response.Type != models.MsgACK {
		return fmt.Errorf("migration failed: no ACK received from worker")
	}

	fmt.Println("Master -> Migration Confirmed. Task handed off safely.")
	return nil
}

// ReceiveTask updated to handle the handshake and return the Envelope
func ReceiveTask(port string) (models.MigrationEnvelope, error) {
	var envelope models.MigrationEnvelope

	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return envelope, err
	}
	defer ln.Close()

	fmt.Printf("Worker -> Listening on port %s...\n", port)
	conn, err := ln.Accept()
	if err != nil {
		return envelope, err
	}
	defer conn.Close()

	decoder := gob.NewDecoder(conn)
	encoder := gob.NewEncoder(conn)

	// 1. Receive Request
	var msg models.NetworkMessage
	if err := decoder.Decode(&msg); err != nil || msg.Type != models.MsgRequest {
		return envelope, fmt.Errorf("invalid migration request")
	}

	// 2. Send Ready
	fmt.Println("Worker -> Request received. Sending READY...")
	encoder.Encode(models.NetworkMessage{Type: models.MsgReady})

	// 3. Receive Data
	if err := decoder.Decode(&msg); err != nil || msg.Type != models.MsgData {
		return envelope, fmt.Errorf("failed to receive task data")
	}
	envelope = msg.Payload

	// 4. Send ACK
	fmt.Println("Worker -> Data received safely. Sending ACK...")
	encoder.Encode(models.NetworkMessage{Type: models.MsgACK})

	return envelope, nil
}

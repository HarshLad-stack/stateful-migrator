package models

type MessageType int

const (
	MsgRequest MessageType = iota
	MsgReady
	MsgData
	MsgACK
)

type NetworkMessage struct {
	Type    MessageType
	Payload MigrationEnvelope
}

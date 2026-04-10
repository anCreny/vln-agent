package models

import "encoding/json"

type NetAdapters []NetAdapter

type NetAdapter struct {
	Name string `json:"Name"`
	Desc string `json:"InterfaceDescription"`
}

func ToNetAdapter(data []byte) (NetAdapter, error) {
	var adapter NetAdapter

	err := json.Unmarshal(data, &adapter)

	return adapter, err
}

func ToNetAdapters(data []byte) (NetAdapters, error) {
	var adapters NetAdapters

	err := json.Unmarshal(data, &adapters)

	return adapters, err
}

type NetState int

const (
	DISCONNECTED = NetState(iota)
	CONNECTING
	CONNECTED
	DISCONNECTING
)

func GetNetStateByCode(code int) NetState {
	switch code {
	case 0:
		return DISCONNECTED
	case 1:
		return CONNECTING
	case 2:
		return CONNECTED
	case 3:
		return DISCONNECTING
	default:
		panic("unexpected net state")
	}
}

type Status string

const (
	UP          = Status("Up")
	DISABLED    = Status("Disabled")
	NOT_PRESENT = Status("Not Present")
)

func GetStatus(v string) Status {
	switch v {
	case "Up":
		return UP
	case "Disabled":
		return DISABLED
	case "Not Present":
		return NOT_PRESENT
	default:
		return Status(v)
	}
}

package entity

import "net/netip"

type CoreInstuctions struct {
	VirtualIPAddress netip.Prefix
	MTU              int
}

package core

import "net"

type StartLinkRequest struct {
	MAC net.HardwareAddr `json:"mac"`
}

type StartLinkResponse struct {
	MTU       int    `json:"mtu"`
	VirtualIP string `json:"virtual_ip"`
	LinkKey   string `json:"link_key"`
	UDPPort   string `json:"udp_port"`
}

type FinishLinkFrame struct {
	LinkKey string `json:"link_key"`
}

type FinishLinkCoreApprove struct {
	LinkKey string `json:"link_key"`
}

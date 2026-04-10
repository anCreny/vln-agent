package windows

import (
	"main/internal/repository/windows/netsh"
	"main/internal/repository/windows/powershell"
)

type Terminal struct {
	Powershell *powershell.Powershell
	Netsh      *netsh.Netsh
}

func New() *Terminal {
	pw := powershell.New()
	netsh := netsh.New()

	return &Terminal{
		Powershell: pw,
		Netsh:      netsh,
	}
}

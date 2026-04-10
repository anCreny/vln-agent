package netsh

type Netsh struct {
	label string
}

func New() *Netsh {
	return &Netsh{
		label: "netsh",
	}
}

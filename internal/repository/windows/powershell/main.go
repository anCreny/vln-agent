package powershell

type Powershell struct {
	label string
}

func New() *Powershell {
	return &Powershell{
		label: "powershell",
	}
}

package netinterface

type NetIntreface interface {
	Close() error
	IsTAP() bool
	IsTUN() bool
	Name() string
	Read(p []byte) (n int, err error)
	Write(p []byte) (n int, err error)
}

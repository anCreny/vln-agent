package netinterface

type NOOPNetInterface struct {
}

func (noop *NOOPNetInterface) Close() error                      { return nil }
func (noop *NOOPNetInterface) IsTAP() bool                       { return false }
func (noop *NOOPNetInterface) IsTUN() bool                       { return false }
func (noop *NOOPNetInterface) Name() string                      { return "" }
func (noop *NOOPNetInterface) Read(p []byte) (n int, err error)  { return 0, nil }
func (noop *NOOPNetInterface) Write(p []byte) (n int, err error) { return 0, nil }

func NewNooPNetInterface() NetIntreface {
	return &NOOPNetInterface{}
}

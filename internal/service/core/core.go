package core

import (
	"errors"
	"main/internal/entity"
)

func (c *Core) ReadChannel() (<-chan entity.Frame, error) {
	if c.outputCh != nil {
		return c.outputCh, nil
	}

	return nil, errors.New("read channel is nil")
}

func (c *Core) SendPackage(pack entity.Frame) {
	select {
	case c.inputBufferCh <- pack:
	default:
		// если буффер переполнен, просто дропает frame
	}
}

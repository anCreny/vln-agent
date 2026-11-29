package core

import (
	cnst "main/internal/const"
	"main/internal/entity"
)

func (c *Core) GetPackage() (entity.Frame, error) {
	buf := make([]byte, c.mtu+cnst.FrameSizeAddtitional)
	bytes, err := c.udpConn.Read(buf)
	return buf[:bytes], err
}

func (c *Core) SendPackage(pack entity.Frame) error {
	_, err := c.udpConn.Write(pack)
	return err

}

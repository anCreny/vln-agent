package windowsadapter

import "github.com/songgao/water"

func ConnectNetAdapter(name, componentID string) (*water.Interface, error) {
	return water.New(water.Config{
		DeviceType: water.TAP,
		PlatformSpecificParams: water.PlatformSpecificParams{
			InterfaceName: name,
			ComponentID:   componentID,
		},
	})
}

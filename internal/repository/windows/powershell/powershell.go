package powershell

import (
	"encoding/json"
	"fmt"
	"main/internal/repository/windows/powershell/models"

	pworm "github.com/anCreny/pw-orm"
	"github.com/sirupsen/logrus"
)

type GetNetAdaptersOpts struct {
	TapOnly bool
	Limit   int
}

func (p *Powershell) GetNetAdapters(opts GetNetAdaptersOpts) (models.NetAdapters, error) {
	funcLabel := "[get-net-adapters]"

	cmdBuilder := pworm.NewCommandBuilder("Get-NetAdapter").
		Select("Name", "InterfaceDescription")

	if opts.TapOnly {
		cmdBuilder.Where(
			pworm.WhereCondition("InterfaceDescription", pworm.Like, "*TAP*"),
		)
	}

	if opts.Limit > 0 {
		cmdBuilder.Limit(opts.Limit)
	}

	cmd := cmdBuilder.Command()

	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s Ошибка при выполнении команды в powershell: %v", funcLabel, err)
	}

	if len(data) == 0 {
		return nil, NotFoundErr
	}

	var adapters models.NetAdapters

	if opts.Limit == 1 {

		adapter, err := models.ToNetAdapter(data)
		if err != nil {
			return nil, fmt.Errorf("%s Ошибка при извлечении адаптера из результата выполнения powershell команды: %v", funcLabel, err)
		}

		adapters = append(adapters, adapter)
	} else {

		adapters, err = models.ToNetAdapters(data)
		if err != nil {
			return nil, fmt.Errorf("%s Ошибка при извлечении списка адапетор из результата выполнения powershell команды: %v", funcLabel, err)
		}
	}

	return adapters, nil
}

func (p *Powershell) GetNetAdapterByName(name string) (models.NetAdapter, error) {
	funcLabel := "[get-net-adapter-by-name]"

	cmd := pworm.NewCommandBuilder("Get-NetAdapter").
		Select("Name", "InterfaceDescription").
		Where(pworm.WhereCondition("Name", pworm.Equal, name)).
		Command()

	data, err := cmd.Output()
	if err != nil {
		logrus.Debugf("[enable-net-adapter] Команда: %s", cmd.String())
		return models.NetAdapter{}, fmt.Errorf("%s Ошибка при выполении команды в powershell: %v", funcLabel, err)
	}

	if len(data) == 0 {
		return models.NetAdapter{}, NotFoundErr
	}

	adapter, err := models.ToNetAdapter(data)
	if err != nil {
		return models.NetAdapter{}, fmt.Errorf("%s Ошибка при извлечении списка адаптеров из результата выполнении команды powershell: %v", funcLabel, err)
	}

	return adapter, nil
}

func (p *Powershell) EnableNetAdapter(name string) error {
	funcLabel := "[enable-net-adapter]"

	cmd := pworm.NewCommandBuilder("Enable-NetAdapter").
		SetArguments(
			pworm.Argument{
				Name:  "Name",
				Value: name,
			}).
		Command()

	err := cmd.Run()
	if err != nil {
		logrus.Debugf("%s Команда: %s", funcLabel, cmd.String())
		return fmt.Errorf("%s Ошибка при выполнении команды в powershell: %v", funcLabel, err)
	}

	return nil
}

func (p *Powershell) DisableNetAdapter(name string) error {
	funcLabel := "[disable-net-adapter]"

	cmd := pworm.NewCommandBuilder("Disable-NetAdapter").
		SetArguments(
			pworm.Argument{
				Name:  "Name",
				Value: name,
			}).
		AutoConfirm().
		Command()

	err := cmd.Run()
	if err != nil {
		logrus.Debugf("%s Команда: %s", funcLabel, cmd.String())
		return fmt.Errorf("%s Ошибка при выполнении команды в powershell: %v", funcLabel, err)
	}

	return nil
}

func (p *Powershell) SetNetAdapterMTU(name string, mtu int) error {
	funcLabel := "[set-net-adapter-mtu]"

	cmd := pworm.NewCommandBuilder("Set-NetIPInterface").
		SetArguments(
			pworm.Argument{
				Name:  "InterfaceAlias",
				Value: name,
			},
			pworm.Argument{
				Name:  "AddressFamily",
				Value: pworm.Constant("IPv4"),
			},
			pworm.Argument{
				Name:  "NlMtuBytes",
				Value: mtu,
			},
		).Command()

	err := cmd.Run()
	if err != nil {
		logrus.Debugf("%s Команда: %v", funcLabel, cmd.String())
		return fmt.Errorf("%s Ошибка при выполнении команды в powershell: %v", funcLabel, err)
	}

	return nil
}

func (p *Powershell) GetNetAdapterMTU(name string) (int, error) {
	funcLabel := "[get-net-adapter-mtu]"

	cmd := pworm.NewCommandBuilder("Get-NetIPInterface").
		SetArguments(
			pworm.Argument{
				Name:  "InterfaceAlias",
				Value: name,
			},
			pworm.Argument{
				Name:  "AddressFamily",
				Value: pworm.Constant("IPv4"),
			},
		).
		Select("NlMtu").
		Command()

	data, err := cmd.Output()
	if err != nil {
		logrus.Debugf("%s Команда: %v", funcLabel, cmd.String())
		return 0, fmt.Errorf("%s Ошибка при выполнении команды в powershell: %v", funcLabel, err)
	}

	if len(data) == 0 {
		return 0, NotFoundErr
	}

	var mtuStruct struct {
		Mtu int `json:"NlMtu"`
	}

	if err := json.Unmarshal(data, &mtuStruct); err != nil {
		return 0, fmt.Errorf("%s Ошибка при извлечении данных из результата выполнения powershell команды: %v", funcLabel, err)
	}

	return mtuStruct.Mtu, nil
}

func (p *Powershell) GetNetAdapterStatus(name string) (models.Status, error) {
	funcLabel := "[get-net-adapter-status]"

	cmd := pworm.NewCommandBuilder("Get-NetAdapter").
		SetArguments(
			pworm.Argument{
				Name:  "Name",
				Value: name,
			}).
		Select("Status").
		Command()

	data, err := cmd.Output()
	if err != nil {
		logrus.Debugf("%s Команда: %s", funcLabel, cmd.String())
		return "", fmt.Errorf("%s Ошибка при выполнении powershell команды: %v", funcLabel, err)
	}

	if len(data) == 0 {
		return "", NotFoundErr
	}

	var statusStruct struct {
		Status string `json:"Status"`
	}

	if err := json.Unmarshal(data, &statusStruct); err != nil {
		return "", fmt.Errorf("%s Ошибка при извлечении данных из результата выполнения powershell команды: %v", funcLabel, err)
	}

	return models.GetStatus(statusStruct.Status), err
}

func (p *Powershell) GetNetAdapterNetState(name string) (models.NetState, error) {
	funcLabel := "[get-net-adapter-net-state]"

	cmd := pworm.NewCommandBuilder("Get-NetAdapter").
		SetArguments(
			pworm.Argument{
				Name:  "Name",
				Value: name,
			}).
		Select("State").
		Command()

	data, err := cmd.Output()
	if err != nil {
		logrus.Debugf("%s Команда: %s", funcLabel, cmd.String())
		return -1, fmt.Errorf("%s Ошибка при выполнении powershell команды: %v", funcLabel, err)
	}

	if len(data) == 0 {
		return -1, NotFoundErr
	}

	var netStateStruct struct {
		State int `json:"State"`
	}

	if err := json.Unmarshal(data, &netStateStruct); err != nil {
		return -1, fmt.Errorf("%s Ошибка при извлечении данных из результата выполнения powershell команды: %v", funcLabel, err)
	}

	netStateCode := netStateStruct.State

	return models.GetNetStateByCode(netStateCode), nil
}

func (p *Powershell) EnableNetAdapterDHCP(name string) error {
	funcLabel := "[enable-net-adapter-dhcp]"

	cmd := pworm.NewCommandBuilder("Set-NetIPInterface").
		SetArguments(
			pworm.Argument{
				Name:  "InterfaceAlias",
				Value: name,
			},
			pworm.Argument{
				Name:  "Dhcp",
				Value: pworm.Constant("Enabled"),
			}).
		Command()

	err := cmd.Run()
	if err != nil {
		logrus.Debugf("%s Команда: %s", funcLabel, cmd.String())
		return fmt.Errorf("%s Ошибка при выполнении powershell команды: %v", funcLabel, err)
	}

	return nil
}

func (p *Powershell) ResetNetAdapterAddress(name string) error {
	funcLabel := "[reset-net-adapter-address]"

	cmd := pworm.NewCommandBuilder("Set-DnsClientServerAddress").
		SetArguments(
			pworm.Argument{
				Name:  "Name",
				Value: name,
			},
			pworm.Argument{
				Name:  "ResetServerAddresses",
				Value: pworm.Nil(),
			},
		).
		Command()

	err := cmd.Run()
	if err != nil {
		logrus.Debugf("%s Команда: %s", funcLabel, cmd.String())
		return fmt.Errorf("%s Ошибка при выполнении powershell команды: %v", funcLabel, err)
	}

	return nil
}

func (p *Powershell) GetNetAdapterIPAddress(name string) (string, error) {
	funcLabel := "[get-net-adapter-ip-address]"

	cmd := pworm.NewCommandBuilder("Get-NetIPAddress").
		SetArguments(
			pworm.Argument{
				Name:  "InterfaceAlias",
				Value: name,
			},
			pworm.Argument{
				Name:  "AddressFamily",
				Value: pworm.Constant("IPv4"),
			},
		).
		Select("IPAddress").
		Command()

	data, err := cmd.Output()
	if err != nil {
		logrus.Debugf("%s Команда: %s", funcLabel, cmd.String())
		return "", fmt.Errorf("%s Ошибка при выполнении powershell команды: %v", funcLabel, err)
	}

	var ipAddressStruct struct {
		IPAddress string `json:"IPAddress"`
	}

	if err := json.Unmarshal(data, &ipAddressStruct); err != nil {
		return "", fmt.Errorf("%s Ошибка при извлечении данных из результата выполнения powershell команды: %v", funcLabel, err)
	}

	return ipAddressStruct.IPAddress, nil
}

func (p *Powershell) TestNetAdapterIP(ipAddress string) (bool, error) {
	funcLabel := "[test-net-adapter-connection]"

	cmd := pworm.NewCommandBuilder("Test-NetConnection").
		SetArguments(
			pworm.Argument{
				Name:  "ComputerName",
				Value: ipAddress,
			},
		).
		Select("PingSucceeded").
		Command()

	data, err := cmd.Output()
	if err != nil {
		logrus.Debugf("%s Команда: %s", funcLabel, cmd.String())
		return false, fmt.Errorf("%s Ошибка при выполнении powershell команды: %v", funcLabel, err)
	}

	var pingSucceededStruct struct {
		PingStatus bool `json:"PingSucceeded"`
	}

	if err := json.Unmarshal(data, &pingSucceededStruct); err != nil {
		return false, fmt.Errorf("%s Ошибка при извлечении данных из результата выполнения powershell команды: %v", funcLabel, err)
	}

	return pingSucceededStruct.PingStatus, nil
}

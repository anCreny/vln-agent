package powershell

import (
	"fmt"
	"net/netip"
)

// получить адаптер по guid

var getAdapterByGUID_Template = `
	$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)

$tapGuid = [guid]'%s'
$tapAdapters = @(Get-NetAdapter -IncludeHidden | Where-Object {
    [guid]$_.InterfaceGuid -eq $tapGuid
})

if ($tapAdapters.Count -ne 1) {
    throw 'Expected exactly one adapter with the specified GUID'
}

$tapAdapter = $tapAdapters[0]
[pscustomobject]@{
    MAC            = $tapAdapter.MacAddress
    Name           = $tapAdapter.Name
    ComponentID    = $tapAdapter.ComponentID
    InterfaceIndex = [uint32]$tapAdapter.InterfaceIndex
} | ConvertTo-Json -Compress
	`

func getAdapterByGUIDCommand(guid string) string {
	return fmt.Sprintf(getAdapterByGUID_Template, guid)
}

// установить новый виртуальный IP для адаптера

var setVirtualIP_Template = `
$ErrorActionPreference = 'Stop'

$tapIndex = [uint32]%d
$tapIP = '%s'
$tapPrefixLength = [byte]%d

Set-NetIPInterface -InterfaceIndex $tapIndex -AddressFamily IPv4 -Dhcp Disabled

foreach ($policyStore in @('PersistentStore', 'ActiveStore')) {
    Get-NetIPAddress -PolicyStore $policyStore |
        Where-Object {
            $_.InterfaceIndex -eq $tapIndex -and $_.AddressFamily -eq 'IPv4'
        } |
        Remove-NetIPAddress -Confirm:$false
}

New-NetIPAddress -InterfaceIndex $tapIndex -AddressFamily IPv4 -IPAddress $tapIP -PrefixLength $tapPrefixLength | Out-Null
	`

func setVirtualIPCommand(ifaceIndex uint32, ip netip.Prefix) string {
	return fmt.Sprintf(setVirtualIP_Template, ifaceIndex, ip.Addr(), ip.Bits())
}

// установить MTU для адаптера

var setMTU_Template = `
$ErrorActionPreference = 'Stop'

Set-NetIPInterface -InterfaceIndex %d -AddressFamily IPv4 -NlMtuBytes %d
	`

func setMTUCommand(ifaceIndex uint32, mtu int) string {
	return fmt.Sprintf(setMTU_Template, ifaceIndex, mtu)
}

// перезапустить адаптер

var restartAdapter_Template = `
$ErrorActionPreference = 'Stop'

$tapAdapter = Get-NetAdapter -InterfaceIndex %d
$tapGuid = [guid]$tapAdapter.InterfaceGuid

$tapAdapter | Restart-NetAdapter -Confirm:$false

$tapAdapters = @(Get-NetAdapter -IncludeHidden | Where-Object {
    [guid]$_.InterfaceGuid -eq $tapGuid
})

if ($tapAdapters.Count -ne 1) {
    throw 'Adapter not found after restart'
}

[uint32]($tapAdapters[0].InterfaceIndex) | ConvertTo-Json -Compress
	`

func restartAdapterCommand(ifaceIndex uint32) string {
	return fmt.Sprintf(restartAdapter_Template, ifaceIndex)
}

// установить приоритет 1

var setHighInterfacePriotity_Template = `
Set-NetIPInterface -InterfaceIndex %d -AddressFamily IPv4 -AutomaticMetric Disabled -InterfaceMetric 1 -ErrorAction Stop
	`

func setHighInterfacePriotityCommand(ifaceIndex uint32) string {
	return fmt.Sprintf(setHighInterfacePriotity_Template, ifaceIndex)
}

// получить список подсетей и роутов

var getSubnetsAndRoutes_Template = `
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)

$tapIndex = [uint32]%d

$subnets = @(
    Get-NetIPAddress -AddressFamily IPv4 -PolicyStore ActiveStore |
        Where-Object { $_.InterfaceIndex -ne $tapIndex } |
        Select-Object IPAddress, PrefixLength
)

$routes = @(
    Get-NetRoute -AddressFamily IPv4 -PolicyStore ActiveStore |
        Where-Object { $_.InterfaceIndex -ne $tapIndex } |
        Select-Object DestinationPrefix
)

[pscustomobject]@{
    Subnets = $subnets
    Routes  = $routes
} | ConvertTo-Json -Depth 4 -Compress
	`

func getSubnetsAndRoutesCommand(ifaceIndex uint32) string {
	return fmt.Sprintf(getSubnetsAndRoutes_Template, ifaceIndex)
}

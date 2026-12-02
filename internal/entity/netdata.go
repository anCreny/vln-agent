package entity

type NetData struct {
	Subnets []Subnet
	Routes  []Route
}

type Subnet struct {
	Addr         string
	PrefixLength string
}

type Route struct {
	Prefix string
}

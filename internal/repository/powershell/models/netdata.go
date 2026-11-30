package models

import "main/internal/entity"

type NetData struct {
	Subnets []Subnet `json:"Subnets"`
	Routes  []Route  `json:"Routes"`
}

type Subnet struct {
	Addr         string `json:"IPAddress"`
	PrefixLength string `json:"PrefixLength"`
}

type Route struct {
	Prefix string `json:"DestinationPrefix"`
}

func (d NetData) ToEntity() entity.NetData {
	routes := []entity.Route{}
	for _, r := range d.Routes {
		routes = append(routes, entity.Route{
			Prefix: r.Prefix,
		})
	}

	subnets := []entity.Subnet{}
	for _, s := range d.Subnets {
		subnets = append(subnets, entity.Subnet{
			Addr:         s.Addr,
			PrefixLength: s.PrefixLength,
		})
	}

	return entity.NetData{
		Routes:  routes,
		Subnets: subnets,
	}
}

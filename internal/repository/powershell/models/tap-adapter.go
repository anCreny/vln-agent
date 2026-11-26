package models

import "main/internal/entity"

type TAPAdapter struct {
	MAC            string `json:"MAC"`
	Name           string `json:"Name"`
	ComponentID    string `json:"ComponentID"`
	InterfaceIndex uint32 `json:"InterfaceIndex"`
}

func (t TAPAdapter) ToEntity() entity.WindowsTAPAdapter {
	return entity.WindowsTAPAdapter{
		MAC:            t.MAC,
		Name:           t.Name,
		ComponentID:    t.ComponentID,
		InterfaceIndex: t.InterfaceIndex,
	}
}

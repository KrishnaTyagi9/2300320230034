package main
type Depot struct{
	ID string `json:"ID"`
	MechanicHours int `json:"MechanicHours"`
}

type DeoptResponse struct{
	Depots []Depot `json:"depots"`
}

type Vehicle struct{
	TaskID string `json:"TaskID"`
	Duration int `json:"Duration"`
	Impact int `json:"Impact"`
}

type VehicleResponse struct{
	Vehicles []Vehicle `json:"vehicles"`
}
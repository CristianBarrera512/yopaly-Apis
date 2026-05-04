package models

type Distribucion struct{
	ID_Distribucion int `json:"id_distribucion"`
	ID_Torneo int `json:"id_torneo"`
	ID_Tipo_Distribucion int `json:"id_tipo_distribucion"`
	Confirmacion bool `json:"confirmacion"`
	Activo bool `json:"activo"`
}
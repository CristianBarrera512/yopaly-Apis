package models

type HistorialTorneo struct{
	ID_Historial_Torneo int `json:"id_historial_torneo"`
	Nombre_Torneo string `json:"nombre_torneo"`
	ID_Torneo int `json:"id_torneo"`
	ID_Usuario int `json:"id_usuario"`
	Deporte string `json:"deporte"`
	Reglamento string `json:"reglamento"`
	Equipos int `json:"equipos"`
	ID_Tipo_Distribucion int `json:"id_tipo_distribucion"`
	Distribucion string `json:"distribucion"`
	Estado string `json:"estado"`
	Finalizacion string `json:"finalizacion"`
	Activo bool `json:"activo"`
}
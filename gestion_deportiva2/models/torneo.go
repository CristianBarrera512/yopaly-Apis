package models

import "time"

type Torneo struct {
	ID_Torneo            int       `json:"id_torneo"`
	ID_Tipo_Deporte      int       `json:"id_tipo_deporte"`
	Nombre_Torneo        string    `json:"nombre_torneo"`
	Fecha_Inicio         time.Time `json:"fecha_inicio"`
	Fecha_Fin            time.Time `json:"fecha_fin"`
	Ubicacion            string    `json:"ubicacion"`
	Objetivo             string    `json:"objetivo"`
	ID_Imagen            int       `json:"id_imagen"`
	Fecha_Fase           string    `json:"fecha_fase"`
	Cantidad_Equipo      int       `json:"cantidad_equipo"`
	ID_Tipo_Distribucion int       `json:"id_tipo_distribucion"`
	ID_Premiacion        int       `json:"id_premiacion"`
	Activo               bool      `json:"activo"`
}

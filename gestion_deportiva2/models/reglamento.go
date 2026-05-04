package models
type Reglamento struct {
	ID_Reglamento       int    `json:"id_reglamento"`
	ID_Torneo           int    `json:"id_torneo"`
	ID_Tipo_Reglamento  int    `json:"id_tipo_reglamento"`
	ID_Reglas           int    `json:"id_reglas"`
	ID_Tipo_Deporte     int    `json:"id_tipo_deporte"`
	Idioma              string `json:"idioma"`
	Activo              bool   `json:"activo"`
}
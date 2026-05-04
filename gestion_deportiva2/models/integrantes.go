package models
type Integrante struct {
	ID_Integrante int    `json:"id_integrante"`
	ID_Equipo     int    `json:"id_equipo"`
	Nombre        string `json:"nombre"`
	Posicion      string `json:"posicion"`
	Correo        string `json:"correo"`
	Telefono      string `json:"telefono"`
	Activo        bool   `json:"activo"`
}
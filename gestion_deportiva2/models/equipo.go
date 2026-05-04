package models

type Equipo struct{
	ID_Equipo int `json:"id_equipo"`
	Nombre_Equipo string `json:"nombre_equipo"`
	Categoria string `json:"categoria"`
	Cantidad_Jugadores int `json:"cantidad_jugadores"`
	Region string `json:"region"`
	Activo bool `json:"activo"`
}
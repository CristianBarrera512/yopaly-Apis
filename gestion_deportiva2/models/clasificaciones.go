package models

type Clasificacion struct{
	ID_Clasificacion int `json:"id_clasificacion"`
	ID_Encuentro int `json:"id_encuentro"`
	Partido_Jugado int `json:"partido_jugado"`
	Partido_Ganado int `json:"partido_ganado"`
	Partido_Empatado int `json:"partido_empatado"`
	Partido_Derrota int `json:"partido_derrota"`
	Puntos_Partidos int `json:"puntos_partidos"`
	ID_Torneo int `json:"id_torneo"`
	ID_Equipo int `json:"id_equipo"`
	Activo bool `json:"activo"`
}
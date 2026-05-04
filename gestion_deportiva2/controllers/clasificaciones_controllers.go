package controllers

import (
	"GESTION_DEPORTIVA2/config"
	"GESTION_DEPORTIVA2/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

//Helper respuesta JSON

func RespondJSON(w http.ResponseWriter, status int, payload interface{}){
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func GetALLClasificacion(w http.ResponseWriter, r *http.Request){
	rows, err := config.DB.Query("SELECT id_clasificacion, id_encuentro, partido_jugado, partido_ganado, partido_empatado, partido_derrota, puntos_partidos, id_torneo, id_equipo, activo FROM clasificacion")

	if err != nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}

	var list []models.Clasificacion

	for rows.Next(){
		var e models.Clasificacion
		rows.Scan(&e.ID_Clasificacion, &e.ID_Encuentro, &e.Partido_Jugado, &e.Partido_Ganado, &e.Partido_Empatado, &e.Partido_Derrota, &e.Puntos_Partidos, &e.ID_Torneo, &e.ID_Equipo, &e.Activo)
		list= append(list, e)
	}
	RespondJSON(w, 200, list)
}	

// get by id

func GetClasificacionByID(w http.ResponseWriter, r *http.Request){
	id:= mux.Vars(r)["id"]

	var e models.Clasificacion

	err := config.DB.QueryRow(
		"SELECT id_clasificacion, id_encuentro, partido_jugado, partido_ganado, partido_empatado, partido_derrota, puntos_partidos, id_torneo, id_equipo, activo FROM clasificacion WHERE id_clasificacion=$1",id,
	).Scan(&e.ID_Clasificacion, &e.ID_Encuentro, &e.Partido_Jugado, &e.Partido_Ganado, &e.Partido_Empatado, &e.Partido_Derrota, &e.Puntos_Partidos, &e.ID_Torneo, &e.ID_Equipo, &e.Activo)

	if err != nil{
		RespondJSON(w,404,map[string]string{"error": "Id no encontrado"})
		return
	}

	RespondJSON(w,200,e)
}

//Create

func CreateClasificacion(w http.ResponseWriter, r *http.Request){
	var e models.Clasificacion
	json.NewDecoder(r.Body).Decode(&e)

	err := config.DB.QueryRow(
		"INSERT INTO clasificacion (id_encuentro, partido_jugado, partido_ganado, partido_empatado, partido_derrota, puntos_partidos, id_torneo, id_equipo) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id_clasificacion",
		e.ID_Encuentro, e.Partido_Jugado, e.Partido_Ganado, e.Partido_Empatado, e.Partido_Derrota, e.Puntos_Partidos, e.ID_Torneo, e.ID_Equipo, 
	).Scan(&e.ID_Clasificacion)

	if err !=nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}
	RespondJSON(w,201,e)

}

func UpdateClasificacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	
	var e models.Clasificacion
	json.NewDecoder(r.Body).Decode(&e)

	_, err := config.DB.Exec(
		"UPDATE clasificacion SET id_encuentro=$1, partido_jugado=$2, partido_ganado=$3, partido_empatado=$4, partido_derrota=$5, puntos_partidos=$6, id_torneo=$7, id_equipo=$8, activo=$9 WHERE id_clasificacion=$10",
		e.ID_Encuentro, e.Partido_Jugado, e.Partido_Ganado, e.Partido_Empatado, e.Partido_Derrota, e.Puntos_Partidos, e.ID_Torneo, e.ID_Equipo, e.Activo, id,
	)

	if err !=nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	
	RespondJSON(w,200,map[string]string{"Message": "Dato Actulizado"})
}

//DELETE 

func DeleteClasificacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	_,err := config.DB.Exec("DELETE FROM clasificacion WHERE id_clasificacion =$1", id)
	
	if err != nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	RespondJSON(w,200,map[string]string{"message":"el dato fue eliminado"})
}
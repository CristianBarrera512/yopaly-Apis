package controllers

import (
	"GESTION_DEPORTIVA2/config"
	"GESTION_DEPORTIVA2/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

//Helper respuesta JSON



func GetALLTorneo(w http.ResponseWriter, r *http.Request){
	rows, err := config.DB.Query("SELECT id_torneo, id_tipo_deporte, nombre_torneo, fecha_inicio, fecha_fin, ubicacion, objetivo, id_imagen, fecha_fase, cantidad_equipo, id_tipo_distribucion, id_premiacion, activo FROM torneo")

	if err != nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}

	var list []models.Torneo

	for rows.Next(){
		var e models.Torneo
		rows.Scan(&e.ID_Torneo, &e.ID_Tipo_Deporte, &e.Nombre_Torneo, &e.Fecha_Inicio, &e.Fecha_Fin, &e.Ubicacion, &e.Objetivo, &e.ID_Imagen, &e.Fecha_Fase, &e.Cantidad_Equipo, &e.ID_Tipo_Distribucion, &e.ID_Premiacion, &e.Activo)
		list= append(list, e)
	}
	RespondJSON(w, 200, list)
}	

// get by id

func GetTorneoByID(w http.ResponseWriter, r *http.Request){
	id:= mux.Vars(r)["id"]

	var e models.Torneo

	err := config.DB.QueryRow(
		"SELECT id_torneo, id_tipo_deporte, nombre_torneo, fecha_inicio, fecha_fin, ubicacion, objetivo, id_imagen, fecha_fase, cantidad_equipo, id_tipo_distribucion, id_premiacion, activo FROM torneo WHERE id_torneo=$1",id,
	).Scan(&e.ID_Torneo, &e.ID_Tipo_Deporte, &e.Nombre_Torneo, &e.Fecha_Inicio, &e.Fecha_Fin, &e.Ubicacion, &e.Objetivo, &e.ID_Imagen, &e.Fecha_Fase, &e.Cantidad_Equipo, &e.ID_Tipo_Distribucion, &e.ID_Premiacion, &e.Activo)

	if err != nil{
		RespondJSON(w,404,map[string]string{"error": "Id no encontrado"})
		return
	}

	RespondJSON(w,200,e)
}

//Create

func CreateTorneo(w http.ResponseWriter, r *http.Request){
	var e models.Torneo
	json.NewDecoder(r.Body).Decode(&e)

	err := config.DB.QueryRow(
		"INSERT INTO torneo (id_tipo_deporte, nombre_torneo, fecha_inicio, fecha_fin, ubicacion, objetivo, id_imagen, fecha_fase, cantidad_equipo, id_tipo_distribucion, id_premiacion) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id_torneo",
		e.ID_Tipo_Deporte, e.Nombre_Torneo, e.Fecha_Inicio, e.Fecha_Fin, e.Ubicacion, e.Objetivo, e.ID_Imagen, e.Fecha_Fase, e.Cantidad_Equipo, e.ID_Tipo_Distribucion, e.ID_Premiacion, 
	).Scan(&e.ID_Torneo)

	if err !=nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}
	RespondJSON(w,201,e)

}

func UpdateTorneo(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	
	var e models.Torneo
	json.NewDecoder(r.Body).Decode(&e)

	_, err := config.DB.Exec(
		"UPDATE torneo SET id_tipo_deporte=$1, nombre_torneo=$2, fecha_inicio=$3, fecha_fin=$4, ubicacion=$5, objetivo=$6, id_imagen=$7, fecha_fase=$8, cantidad_equipo=$9, id_tipo_distribucion=$10, id_premiacion=$11, activo=$12 WHERE id_torneo=$13",
		e.ID_Tipo_Deporte, e.Nombre_Torneo, e.Fecha_Inicio, e.Fecha_Fin, e.Ubicacion, e.Objetivo, e.ID_Imagen, e.Fecha_Fase, e.Cantidad_Equipo, e.ID_Tipo_Distribucion, e.ID_Premiacion, e.Activo, id,
	)

	if err !=nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	
	RespondJSON(w,200,map[string]string{"Message": "Dato Actulizado"})
}

//DELETE 

func DeleteTorneo(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	_,err := config.DB.Exec("DELETE FROM torneo WHERE id_torneo =$1", id)
	
	if err != nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	RespondJSON(w,200,map[string]string{"message":"el dato fue eliminado"})
}
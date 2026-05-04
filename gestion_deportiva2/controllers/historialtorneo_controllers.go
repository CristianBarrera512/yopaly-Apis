package controllers

import (
	"GESTION_DEPORTIVA2/config"
	"GESTION_DEPORTIVA2/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

//Helper respuesta JSON


func GetALLHistorialTorneo(w http.ResponseWriter, r *http.Request){
	rows, err := config.DB.Query("SELECT id_historial_torneo, nombre_torneo, id_torneo, id_usuario, deporte, reglamento, equipos, id_tipo_distribucion, distribucion, estado, finalizacion, activo FROM historialtorneos")

	if err != nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}

	var list []models.HistorialTorneo

	for rows.Next(){
		var e models.HistorialTorneo
		rows.Scan(&e.ID_Historial_Torneo, &e.Nombre_Torneo, &e.ID_Torneo, &e.ID_Usuario, &e.Deporte, &e.Reglamento, &e.Equipos, &e.ID_Tipo_Distribucion, &e.Distribucion, &e.Estado, &e.Finalizacion, &e.Activo)
		list= append(list, e)
	}
	RespondJSON(w, 200, list)
}	

// get by id

func GetHistorialTorneoByID(w http.ResponseWriter, r *http.Request){
	id:= mux.Vars(r)["id"]

	var e models.HistorialTorneo

	err := config.DB.QueryRow(
		"SELECT id_historial_torneo, nombre_torneo, id_torneo, id_usuario, deporte, reglamento, equipos, id_tipo_distribucion, distribucion, estado, finalizacion, activo FROM historial_torneo WHERE id_historial_torneo=$1",id,
	).Scan(&e.ID_Historial_Torneo, &e.Nombre_Torneo, &e.ID_Torneo, &e.ID_Usuario, &e.Deporte, &e.Reglamento, &e.Equipos, &e.ID_Tipo_Distribucion, &e.Distribucion, &e.Estado, &e.Finalizacion, &e.Activo)

	if err != nil{
		RespondJSON(w,404,map[string]string{"error": "Id no encontrado"})
		return
	}

	RespondJSON(w,200,e)
}

//Create

func CreateHistorialTorneo(w http.ResponseWriter, r *http.Request){
	var e models.HistorialTorneo
	json.NewDecoder(r.Body).Decode(&e)

	err := config.DB.QueryRow(
		"INSERT INTO historialtorneos (nombre_torneo, id_torneo, id_usuario, deporte, reglamento, equipos, id_tipo_distribucion, distribucion, estado, finalizacion) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id_historial_torneo",
		e.Nombre_Torneo, e.ID_Torneo, e.ID_Usuario, e.Deporte, e.Reglamento, e.Equipos, e.ID_Tipo_Distribucion, e.Distribucion, e.Estado, e.Finalizacion,
	).Scan(&e.ID_Historial_Torneo)

	if err !=nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}
	RespondJSON(w,201,e)

}

func UpdateHistorialTorneo(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	
	var e models.HistorialTorneo
	json.NewDecoder(r.Body).Decode(&e)

	_, err := config.DB.Exec(
		"UPDATE historial_torneo SET nombre_torneo=$1, id_torneo=$2, id_usuario=$3, deporte=$4, reglamento=$5, equipos=$6, id_tipo_distribucion=$7, distribucion=$8, estado=$9, finalizacion=$10, activo=$11 WHERE id_historial_torneo=$12",
		e.Nombre_Torneo, e.ID_Torneo, e.ID_Usuario, e.Deporte, e.Reglamento, e.Equipos, e.ID_Tipo_Distribucion, e.Distribucion, e.Estado, e.Finalizacion, e.Activo, id,
	)

	if err !=nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	
	RespondJSON(w,200,map[string]string{"Message": "Dato Actulizado"})
}

//DELETE 

func DeleteHistorialTorneo(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	_,err := config.DB.Exec("DELETE FROM historial_torneo WHERE id_historial_torneo =$1", id)
	
	if err != nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	RespondJSON(w,200,map[string]string{"message":"el dato fue eliminado"})
}
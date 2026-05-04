package controllers

import (
	"GESTION_DEPORTIVA2/config"
	"GESTION_DEPORTIVA2/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

//Helper respuesta JSON


func GetALLDistribucion(w http.ResponseWriter, r *http.Request){
	rows, err := config.DB.Query("SELECT id_distribucion, id_torneo, id_tipo_distribucion, confirmacion, activo FROM distribucion")

	if err != nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}

	var list []models.Distribucion

	for rows.Next(){
		var e models.Distribucion
		rows.Scan(&e.ID_Distribucion, &e.ID_Torneo, &e.ID_Tipo_Distribucion, &e.Confirmacion, &e.Activo)
		list= append(list, e)
	}
	RespondJSON(w, 200, list)
}	

// get by id

func GetDistribucionByID(w http.ResponseWriter, r *http.Request){
	id:= mux.Vars(r)["id"]

	var e models.Distribucion

	err := config.DB.QueryRow(
		"SELECT id_distribucion, id_torneo, id_tipo_distribucion, confirmacion, activo FROM distribucion WHERE id_distribucion=$1",id,
	).Scan(&e.ID_Distribucion, &e.ID_Torneo, &e.ID_Tipo_Distribucion, &e.Confirmacion, &e.Activo)

	if err != nil{
		RespondJSON(w,404,map[string]string{"error": "Id no encontrado"})
		return
	}

	RespondJSON(w,200,e)
}

//Create

func CreateDistribucion(w http.ResponseWriter, r *http.Request){
	var e models.Distribucion
	json.NewDecoder(r.Body).Decode(&e)

	err := config.DB.QueryRow(
		"INSERT INTO distribucion (id_torneo, id_tipo_distribucion, confirmacion) VALUES ($1,$2,$3) RETURNING id_distribucion",
		e.ID_Torneo, e.ID_Tipo_Distribucion, e.Confirmacion,
	).Scan(&e.ID_Distribucion)

	if err !=nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}
	RespondJSON(w,201,e)

}

func UpdateDistribucion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	
	var e models.Distribucion
	json.NewDecoder(r.Body).Decode(&e)

	_, err := config.DB.Exec(
		"UPDATE distribucion SET id_torneo=$1, id_tipo_distribucion=$2, confirmacion=$3, activo=$4 WHERE id_distribucion=$5",
		e.ID_Torneo, e.ID_Tipo_Distribucion, e.Confirmacion, e.Activo, id,
	)

	if err !=nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	
	RespondJSON(w,200,map[string]string{"Message": "Dato Actulizado"})
}

//DELETE 

func DeleteDistribucion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	_,err := config.DB.Exec("DELETE FROM distribucion WHERE id_distribucion =$1", id)
	
	if err != nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	RespondJSON(w,200,map[string]string{"message":"el dato fue eliminado"})
}
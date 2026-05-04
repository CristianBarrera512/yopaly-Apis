package controllers

import (
	"GESTION_DEPORTIVA2/config"
	"GESTION_DEPORTIVA2/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

//Helper respuesta JSON



func GetALLPremiacion(w http.ResponseWriter, r *http.Request){
	rows, err := config.DB.Query("SELECT id_premiacion, cantidad_premiacion, descripcion, activo FROM premiacion")

	if err != nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}

	var list []models.Premiacion

	for rows.Next(){
		var e models.Premiacion
		rows.Scan(&e.ID_Premiacion, &e.Cantidad_Premiacion, &e.Descripcion, &e.Activo)
		list= append(list, e)
	}
	RespondJSON(w, 200, list)
}	

// get by id

func GetPremiacionByID(w http.ResponseWriter, r *http.Request){
	id:= mux.Vars(r)["id"]

	var e models.Premiacion

	err := config.DB.QueryRow(
		"SELECT id_premiacion, cantidad_premiacion, descripcion, activo FROM premiacion WHERE id_premiacion=$1",id,
	).Scan(&e.ID_Premiacion, &e.Cantidad_Premiacion, &e.Descripcion, &e.Activo)

	if err != nil{
		RespondJSON(w,404,map[string]string{"error": "Id no encontrado"})
		return
	}

	RespondJSON(w,200,e)
}

//Create

func CreatePremiacion(w http.ResponseWriter, r *http.Request){
	var e models.Premiacion
	json.NewDecoder(r.Body).Decode(&e)

	err := config.DB.QueryRow(
		"INSERT INTO premiacion (cantidad_premiacion, descripcion) VALUES ($1,$2) RETURNING id_premiacion",
		e.Cantidad_Premiacion, e.Descripcion,
	).Scan(&e.ID_Premiacion)

	if err !=nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}
	RespondJSON(w,201,e)

}

func UpdatePremiacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	
	var e models.Premiacion
	json.NewDecoder(r.Body).Decode(&e)

	_, err := config.DB.Exec(
		"UPDATE premiacion SET cantidad_premiacion=$1, descripcion=$2, activo=$3 WHERE id_premiacion=$4",
		e.Cantidad_Premiacion, e.Descripcion, e.Activo, id,
	)

	if err !=nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	
	RespondJSON(w,200,map[string]string{"Message": "Dato Actulizado"})
}

//DELETE 

func DeletePremiacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	_,err := config.DB.Exec("DELETE FROM premiacion WHERE id_premiacion =$1", id)
	
	if err != nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	RespondJSON(w,200,map[string]string{"message":"el dato fue eliminado"})
}
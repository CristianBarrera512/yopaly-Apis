package controllers

import (
	"GESTION_DEPORTIVA2/config"
	"GESTION_DEPORTIVA2/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

//Helper respuesta JSON


func GetALLEquipo(w http.ResponseWriter, r *http.Request){
	rows, err := config.DB.Query("SELECT id_equipo, nombre_equipo, categoria, cantidad_jugadores, region, activo FROM equipo")

	if err != nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}

	var list []models.Equipo

	for rows.Next(){
		var e models.Equipo
		rows.Scan(&e.ID_Equipo, &e.Nombre_Equipo, &e.Categoria, &e.Cantidad_Jugadores, &e.Region, &e.Activo)
		list= append(list, e)
	}
	RespondJSON(w, 200, list)
}	

// get by id

func GetEquipoByID(w http.ResponseWriter, r *http.Request){
	id:= mux.Vars(r)["id"]

	var e models.Equipo

	err := config.DB.QueryRow(
		"SELECT id_equipo, nombre_equipo, categoria, cantidad_jugadores, region, activo FROM equipo WHERE id_equipo=$1",id,
	).Scan(&e.ID_Equipo, &e.Nombre_Equipo, &e.Categoria, &e.Cantidad_Jugadores, &e.Region, &e.Activo)

	if err != nil{
		RespondJSON(w,404,map[string]string{"error": "Id no encontrado"})
		return
	}

	RespondJSON(w,200,e)
}

//Create

func CreateEquipo(w http.ResponseWriter, r *http.Request){
	var e models.Equipo
	json.NewDecoder(r.Body).Decode(&e)

	err := config.DB.QueryRow(
		"INSERT INTO equipo (nombre_equipo, categoria, cantidad_jugadores, region) VALUES ($1,$2,$3,$4) RETURNING id_equipo",
		e.Nombre_Equipo, e.Categoria, e.Cantidad_Jugadores, e.Region,
	).Scan(&e.ID_Equipo)

	if err !=nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}
	RespondJSON(w,201,e)

}

func UpdateEquipo(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	
	var e models.Equipo
	json.NewDecoder(r.Body).Decode(&e)

	_, err := config.DB.Exec(
		"UPDATE equipo SET nombre_equipo=$1, categoria=$2, cantidad_jugadores=$3, region=$4, activo=$5 WHERE id_equipo=$6",
		e.Nombre_Equipo, e.Categoria, e.Cantidad_Jugadores, e.Region, e.Activo, id,
	)

	if err !=nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	
	RespondJSON(w,200,map[string]string{"Message": "Dato Actulizado"})
}

//DELETE 

func DeleteEquipo(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	_,err := config.DB.Exec("DELETE FROM equipo WHERE id_equipo =$1", id)
	
	if err != nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	RespondJSON(w,200,map[string]string{"message":"el dato fue eliminado"})
}
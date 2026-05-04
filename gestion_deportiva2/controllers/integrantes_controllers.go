package controllers

import (
	"GESTION_DEPORTIVA2/config"
	"GESTION_DEPORTIVA2/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

//Helper respuesta JSON



func GetALLIntegrante(w http.ResponseWriter, r *http.Request){
	rows, err := config.DB.Query("SELECT id_integrante, id_equipo, nombre, posicion, correo, telefono, activo FROM integrantes")

	if err != nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}

	var list []models.Integrante

	for rows.Next(){
		var e models.Integrante
		rows.Scan(&e.ID_Integrante, &e.ID_Equipo, &e.Nombre, &e.Posicion, &e.Correo, &e.Telefono, &e.Activo)
		list= append(list, e)
	}
	RespondJSON(w, 200, list)
}	

// get by id

func GetIntegranteByID(w http.ResponseWriter, r *http.Request){
	id:= mux.Vars(r)["id"]

	var e models.Integrante

	err := config.DB.QueryRow(
		"SELECT id_integrante, id_equipo, nombre, posicion, correo, telefono, activo FROM integrantes WHERE id_integrante=$1",id,
	).Scan(&e.ID_Integrante, &e.ID_Equipo, &e.Nombre, &e.Posicion, &e.Correo, &e.Telefono, &e.Activo)

	if err != nil{
		RespondJSON(w,404,map[string]string{"error": "Id no encontrado"})
		return
	}

	RespondJSON(w,200,e)
}

//Create

func CreateIntegrante(w http.ResponseWriter, r *http.Request){
	var e models.Integrante
	json.NewDecoder(r.Body).Decode(&e)

	err := config.DB.QueryRow(
		"INSERT INTO integrantes (id_equipo, nombre, posicion, correo, telefono) VALUES ($1,$2,$3,$4,$5) RETURNING id_integrante",
		e.ID_Equipo, e.Nombre, e.Posicion, e.Correo, e.Telefono,
	).Scan(&e.ID_Integrante)

	if err !=nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}
	RespondJSON(w,201,e)

}

func UpdateIntegrante(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	
	var e models.Integrante
	json.NewDecoder(r.Body).Decode(&e)

	_, err := config.DB.Exec(
		"UPDATE integrantes SET id_equipo=$1, nombre=$2, posicion=$3, correo=$4, telefono=$5, activo=$6 WHERE id_integrante=$7",
		e.ID_Equipo, e.Nombre, e.Posicion, e.Correo, e.Telefono, e.Activo, id,
	)

	if err !=nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	
	RespondJSON(w,200,map[string]string{"Message": "Dato Actulizado"})
}

//DELETE 

func DeleteIntegrante(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	_,err := config.DB.Exec("DELETE FROM integrantes WHERE id_integrante =$1", id)
	
	if err != nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	RespondJSON(w,200,map[string]string{"message":"el dato fue eliminado"})
}
package controllers

import (
	"GESTION_DEPORTIVA2/config"
	"GESTION_DEPORTIVA2/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

//Helper respuesta JSON



func GetALLImagen(w http.ResponseWriter, r *http.Request){
	rows, err := config.DB.Query("SELECT id_imagen, id_torneo, url_imagen, tipo_imagen, activo FROM imagen")

	if err != nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}

	var list []models.Imagen

	for rows.Next(){
		var e models.Imagen
		rows.Scan(&e.ID_Imagen, &e.ID_Torneo, &e.URL_Imagen, &e.Tipo_Imagen, &e.Activo)
		list= append(list, e)
	}
	RespondJSON(w, 200, list)
}	

// get by id

func GetImagenByID(w http.ResponseWriter, r *http.Request){
	id:= mux.Vars(r)["id"]

	var e models.Imagen

	err := config.DB.QueryRow(
		"SELECT id_imagen, id_torneo, url_imagen, tipo_imagen, activo FROM imagen WHERE id_imagen=$1",id,
	).Scan(&e.ID_Imagen, &e.ID_Torneo, &e.URL_Imagen, &e.Tipo_Imagen, &e.Activo)

	if err != nil{
		RespondJSON(w,404,map[string]string{"error": "Id no encontrado"})
		return
	}

	RespondJSON(w,200,e)
}

//Create

func CreateImagen(w http.ResponseWriter, r *http.Request){
	var e models.Imagen
	json.NewDecoder(r.Body).Decode(&e)

	err := config.DB.QueryRow(
		"INSERT INTO imagen (id_torneo, url_imagen, tipo_imagen) VALUES ($1,$2,$3) RETURNING id_imagen",
		e.ID_Torneo, e.URL_Imagen, e.Tipo_Imagen, 
	).Scan(&e.ID_Imagen)

	if err !=nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}
	RespondJSON(w,201,e)

}

func UpdateImagen(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	
	var e models.Imagen
	json.NewDecoder(r.Body).Decode(&e)

	_, err := config.DB.Exec(
		"UPDATE imagen SET id_torneo=$1, url_imagen=$2, tipo_imagen=$3, activo=$4 WHERE id_imagen=$5",
		e.ID_Torneo, e.URL_Imagen, e.Tipo_Imagen, e.Activo, id,
	)

	if err !=nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	
	RespondJSON(w,200,map[string]string{"Message": "Dato Actulizado"})
}

//DELETE 

func DeleteImagen(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	_,err := config.DB.Exec("DELETE FROM imagen WHERE id_imagen =$1", id)
	
	if err != nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	RespondJSON(w,200,map[string]string{"message":"el dato fue eliminado"})
}
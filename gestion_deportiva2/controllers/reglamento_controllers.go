package controllers

import (
	"GESTION_DEPORTIVA2/config"
	"GESTION_DEPORTIVA2/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

//Helper respuesta JSON



func GetALLReglamento(w http.ResponseWriter, r *http.Request){
	rows, err := config.DB.Query("SELECT id_reglamento, id_torneo, id_tipo_reglamento, id_reglas, id_tipo_deporte, idioma, activo FROM reglamento")

	if err != nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}

	var list []models.Reglamento

	for rows.Next(){
		var e models.Reglamento
		rows.Scan(&e.ID_Reglamento, &e.ID_Torneo, &e.ID_Tipo_Reglamento, &e.ID_Reglas, &e.ID_Tipo_Deporte, &e.Idioma, &e.Activo)
		list= append(list, e)
	}
	RespondJSON(w, 200, list)
}	

// get by id

func GetReglamentoByID(w http.ResponseWriter, r *http.Request){
	id:= mux.Vars(r)["id"]

	var e models.Reglamento

	err := config.DB.QueryRow(
		"SELECT id_reglamento, id_torneo, id_tipo_reglamento, id_reglas, id_tipo_deporte, idioma, activo FROM reglamento WHERE id_reglamento=$1",id,
	).Scan(&e.ID_Reglamento, &e.ID_Torneo, &e.ID_Tipo_Reglamento, &e.ID_Reglas, &e.ID_Tipo_Deporte, &e.Idioma, &e.Activo)

	if err != nil{
		RespondJSON(w,404,map[string]string{"error": "Id no encontrado"})
		return
	}

	RespondJSON(w,200,e)
}

//Create

func CreateReglamento(w http.ResponseWriter, r *http.Request){
	var e models.Reglamento
	json.NewDecoder(r.Body).Decode(&e)

	err := config.DB.QueryRow(
		"INSERT INTO reglamento (id_torneo, id_tipo_reglamento, id_reglas, id_tipo_deporte, idioma) VALUES ($1,$2,$3,$4,$5) RETURNING id_reglamento",
		e.ID_Torneo, e.ID_Tipo_Reglamento, e.ID_Reglas, e.ID_Tipo_Deporte, e.Idioma, 
	).Scan(&e.ID_Reglamento)

	if err !=nil{
		RespondJSON(w,500,map[string]string{"error":err.Error()})
		return
	}
	RespondJSON(w,201,e)

}

func UpdateReglamento(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	
	var e models.Reglamento
	json.NewDecoder(r.Body).Decode(&e)

	_, err := config.DB.Exec(
		"UPDATE reglamento SET id_torneo=$1, id_tipo_reglamento=$2, id_reglas=$3, id_tipo_deporte=$4, idioma=$5, activo=$6 WHERE id_reglamento=$7",
		e.ID_Torneo, e.ID_Tipo_Reglamento, e.ID_Reglas, e.ID_Tipo_Deporte, e.Idioma, e.Activo, id,
	)

	if err !=nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	
	RespondJSON(w,200,map[string]string{"Message": "Dato Actulizado"})
}

//DELETE 

func DeleteReglamento(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	_,err := config.DB.Exec("DELETE FROM reglamento WHERE id_reglamento =$1", id)
	
	if err != nil {
		RespondJSON(w,500,map[string]string{"error": err.Error()})
		return
	}
	RespondJSON(w,200,map[string]string{"message":"el dato fue eliminado"})
}
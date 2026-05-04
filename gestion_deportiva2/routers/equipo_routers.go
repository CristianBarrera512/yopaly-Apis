package routes

import (
"GESTION_DEPORTIVA2/controllers"

	"github.com/gorilla/mux"
)

func RegisterEquipoRoutes(r *mux.Router){

	r.HandleFunc("/equipo", controllers.GetALLEquipo).Methods("GET")
	r.HandleFunc("/equipo/{id}", controllers.GetEquipoByID).Methods("GET")
	r.HandleFunc("/equipo", controllers.CreateEquipo).Methods("POST")
	r.HandleFunc("/equipo/{id}", controllers.UpdateEquipo).Methods("PUT")
	r.HandleFunc("/equipo/{id}", controllers.DeleteEquipo).Methods("DELETE")

}
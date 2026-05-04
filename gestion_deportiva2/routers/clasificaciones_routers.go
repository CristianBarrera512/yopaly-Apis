package routes

import (
	"GESTION_DEPORTIVA2/controllers"

	"github.com/gorilla/mux"
)

func RegisterClasificacionRoutes(r *mux.Router){

	r.HandleFunc("/clasificacion", controllers.GetALLClasificacion).Methods("GET")
	r.HandleFunc("/clasificacion/{id}", controllers.GetClasificacionByID).Methods("GET")
	r.HandleFunc("/clasificacion", controllers.CreateClasificacion).Methods("POST")
	r.HandleFunc("/clasificacion/{id}", controllers.UpdateClasificacion).Methods("PUT")
	r.HandleFunc("/clasificacion/{id}", controllers.DeleteClasificacion).Methods("DELETE")

}
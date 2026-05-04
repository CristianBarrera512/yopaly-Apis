package routes

import (
"GESTION_DEPORTIVA2/controllers"

	"github.com/gorilla/mux"
)

func RegisterPremiacionRoutes(r *mux.Router){

	r.HandleFunc("/premiacion", controllers.GetALLPremiacion).Methods("GET")
	r.HandleFunc("/premiacion/{id}", controllers.GetPremiacionByID).Methods("GET")
	r.HandleFunc("/premiacion", controllers.CreatePremiacion).Methods("POST")
	r.HandleFunc("/premiacion/{id}", controllers.UpdatePremiacion).Methods("PUT")
	r.HandleFunc("/premiacion/{id}", controllers.DeletePremiacion).Methods("DELETE")

}
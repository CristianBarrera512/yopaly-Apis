package routes

import (
	"GESTION_DEPORTIVA2/controllers"
		"github.com/gorilla/mux"
)


func RegisterTorneoRoutes(r *mux.Router){
r.HandleFunc("/torneo", controllers.GetALLTorneo).Methods("GET")
r.HandleFunc("/torneo/{id}", controllers.GetTorneoByID).Methods("GET")
r.HandleFunc("/torneo", controllers.CreateTorneo).Methods("POST")
r.HandleFunc("/torneo/{id}", controllers.UpdateTorneo).Methods("PUT")
r.HandleFunc("/torneo/{id}", controllers.DeleteTorneo).Methods("DELETE")
}
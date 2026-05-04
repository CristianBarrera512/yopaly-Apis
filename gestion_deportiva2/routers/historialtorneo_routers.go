package routes

import (
"GESTION_DEPORTIVA2/controllers"

	"github.com/gorilla/mux"
)

func RegisterHistorialTorneoRoutes(r *mux.Router){

	r.HandleFunc("/historial_torneo", controllers.GetALLHistorialTorneo).Methods("GET")
	r.HandleFunc("/historial_torneo/{id}", controllers.GetHistorialTorneoByID).Methods("GET")
	r.HandleFunc("/historial_torneo", controllers.CreateHistorialTorneo).Methods("POST")
	r.HandleFunc("/historial_torneo/{id}", controllers.UpdateHistorialTorneo).Methods("PUT")
	r.HandleFunc("/historial_torneo/{id}", controllers.DeleteHistorialTorneo).Methods("DELETE")

}
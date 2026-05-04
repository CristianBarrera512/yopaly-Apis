package routes

import (
"GESTION_DEPORTIVA2/controllers"

	"github.com/gorilla/mux"
)

func RegisterIntegranteRoutes(r *mux.Router){

	r.HandleFunc("/integrante", controllers.GetALLIntegrante).Methods("GET")
	r.HandleFunc("/integrante/{id}", controllers.GetIntegranteByID).Methods("GET")
	r.HandleFunc("/integrante", controllers.CreateIntegrante).Methods("POST")
	r.HandleFunc("/integrante/{id}", controllers.UpdateIntegrante).Methods("PUT")
	r.HandleFunc("/integrante/{id}", controllers.DeleteIntegrante).Methods("DELETE")

}
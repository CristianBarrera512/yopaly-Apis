package routes

import (
"GESTION_DEPORTIVA2/controllers"
		"github.com/gorilla/mux"
)


func RegisterReglamnetoRoutes(r *mux.Router){
	
	r.HandleFunc("/reglamento", controllers.GetALLReglamento).Methods("GET")
	r.HandleFunc("/reglamento/{id}", controllers.GetReglamentoByID).Methods("GET")
	r.HandleFunc("/reglamento", controllers.CreateReglamento).Methods("POST")
	r.HandleFunc("/reglamento/{id}", controllers.UpdateReglamento).Methods("PUT")
	r.HandleFunc("/reglamento/{id}", controllers.DeleteReglamento).Methods("DELETE")

}

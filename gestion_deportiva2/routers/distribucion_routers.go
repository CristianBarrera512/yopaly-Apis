package routes

import (
	"GESTION_DEPORTIVA2/controllers"

	"github.com/gorilla/mux"
)

func RegisterDistribucionRoutes(r *mux.Router){

	r.HandleFunc("/distribucion", controllers.GetALLDistribucion).Methods("GET")
	r.HandleFunc("/distribucion/{id}", controllers.GetDistribucionByID).Methods("GET")
	r.HandleFunc("/distribucion", controllers.CreateDistribucion).Methods("POST")
	r.HandleFunc("/distribucion/{id}", controllers.UpdateDistribucion).Methods("PUT")
	r.HandleFunc("/distribucion/{id}", controllers.DeleteDistribucion).Methods("DELETE")

}
package routes

import (
"GESTION_DEPORTIVA2/controllers"

	"github.com/gorilla/mux"
)

func RegisterImagenRoutes(r *mux.Router){

	r.HandleFunc("/imagen", controllers.GetALLImagen).Methods("GET")
	r.HandleFunc("/imagen/{id}", controllers.GetImagenByID).Methods("GET")
	r.HandleFunc("/imagen", controllers.CreateImagen).Methods("POST")
	r.HandleFunc("/imagen/{id}", controllers.UpdateImagen).Methods("PUT")
	r.HandleFunc("/imagen/{id}", controllers.DeleteImagen).Methods("DELETE")

}
package main

import (
	"GESTION_DEPORTIVA2/config"
	"GESTION_DEPORTIVA2/routers"
	
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// middleware CORS
func enableCORS(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// permiten cualquier origen de la peticion
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST, PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	config.ConnectDB()

	r := mux.NewRouter()

	routes.RegisterClasificacionRoutes(r)
	routes.RegisterDistribucionRoutes(r)
	routes.RegisterEquipoRoutes(r)
	routes.RegisterHistorialTorneoRoutes(r)
	routes.RegisterImagenRoutes(r)
	routes.RegisterIntegranteRoutes(r)
	routes.RegisterPremiacionRoutes(r)
	routes.RegisterReglamnetoRoutes(r)
	routes.RegisterTorneoRoutes(r)

	log.Println("Servidor corriendo en el puerto 8082")

	http.ListenAndServe(":8082", enableCORS(r))
}
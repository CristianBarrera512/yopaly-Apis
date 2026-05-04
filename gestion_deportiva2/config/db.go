package config

import (
	"database/sql" // para conexiones con sql
	"fmt"
	"log" // immplimir y manejar logs

	_ "github.com/lib/pq" // driver postgresSQL
)

var DB *sql.DB // Instancia global de la base de datos

// connectDB establece conexion con postgresSQL

func ConnectDB() {
	//Variables para la conexion
	host := "localhost"
	port := 5432
	user := "postgres"
	password := "postgres"
	dbname := "Yoplay"
	schema := "gestion_deportiva"

	psqlInfo := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s search_path=%s sslmode=disable",
		host, port, user, password, dbname, schema,
	)

	db, err := sql.Open("postgres", psqlInfo)

	if err != nil {
		log.Fatal("Error al conectar:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Nose puede conectar:", err)
	}

	fmt.Println("Conexion a base de datos existosa")

	fmt.Println("Conectado a la ", dbname, "y esquema:", schema)

	DB = db // Asignar a conexion global

}

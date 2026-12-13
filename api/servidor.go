package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"streaming/usuarios"
)

// Respuesta general del servidor.
type Respuesta struct {
	Mensaje string `json:"mensaje"`
	Estado  string `json:"estado"`
}

// ServidorAPI administra los servicios web.
type ServidorAPI struct {
	gestor usuarios.GestorUsuarios
	mutex  sync.RWMutex
}

// IniciarServidor configura e inicia el servidor.
func IniciarServidor(gestor usuarios.GestorUsuarios) {

	api := &ServidorAPI{
		gestor: gestor,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/estado", EstadoServidor)
	mux.HandleFunc("/api/usuarios", api.GestionUsuarios)
	mux.HandleFunc("/api/contenidos", GestionContenidos)
	mux.HandleFunc("/api/categorias", GestionCategorias)
	mux.HandleFunc("/api/suscripciones", GestionSuscripciones)
	mux.HandleFunc("/api/reproduccion", GestionReproduccion)

	fmt.Println("====================================")
	fmt.Println("     SERVIDOR WEB SISTEMA STREAMING")
	fmt.Println("====================================")
	fmt.Println("Servidor disponible en: http://localhost:8080")

	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		log.Println("Error al iniciar el servidor:", err)
	}
}

// Comprobar estado del servidor.
func EstadoServidor(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	respuesta := Respuesta{
		Mensaje: "SistemaStreaming API funcionando correctamente",
		Estado:  "Activo",
	}

	json.NewEncoder(w).Encode(respuesta)
}

package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"streaming/contenidos"
)

// Datos para registrar contenidos.
type ContenidoRequest struct {
	ID        int    `json:"id"`
	Nombre    string `json:"nombre"`
	Tipo      string `json:"tipo"`
	Categoria string `json:"categoria"`
	Duracion  string `json:"duracion"`
}

// Respuesta pública de los contenidos.
type ContenidoResponse struct {
	ID        int    `json:"id"`
	Nombre    string `json:"nombre"`
	Tipo      string `json:"tipo"`
	Categoria string `json:"categoria"`
	Duracion  string `json:"duracion"`
}

// GestionContenidos permite consultar, registrar y eliminar contenidos.
func GestionContenidos(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {

	case http.MethodGet:

		lista := contenidos.ListarContenidos()

		respuesta := make([]ContenidoResponse, 0, len(lista))

		for _, c := range lista {
			respuesta = append(respuesta, ContenidoResponse{
				ID:        c.GetID(),
				Nombre:    c.GetNombre(),
				Tipo:      c.GetTipo(),
				Categoria: c.GetCategoria(),
				Duracion:  c.GetDuracion(),
			})
		}

		json.NewEncoder(w).Encode(respuesta)

	case http.MethodPost:

		var datos ContenidoRequest

		err := json.NewDecoder(r.Body).Decode(&datos)

		if err != nil {
			http.Error(w, "Datos JSON invalidos", http.StatusBadRequest)
			return
		}

		err = contenidos.RegistrarContenido(
			datos.ID,
			datos.Nombre,
			datos.Tipo,
			datos.Categoria,
			datos.Duracion,
		)

		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(map[string]string{
			"mensaje": "Contenido registrado correctamente",
		})

	case http.MethodDelete:

		id, err := strconv.Atoi(r.URL.Query().Get("id"))

		if err != nil || id <= 0 {
			http.Error(w, "ID invalido", http.StatusBadRequest)
			return
		}

		err = contenidos.EliminarContenido(id)

		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"mensaje": "Contenido eliminado correctamente",
		})

	default:

		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
	}
}

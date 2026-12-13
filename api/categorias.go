package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"streaming/categorias"
)

type CategoriaResponse struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
}

func GestionCategorias(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	lista := categorias.ListarCategorias()

	// Consultar una categoria por ID.
	idParametro := r.URL.Query().Get("id")

	if idParametro != "" {
		id, err := strconv.Atoi(idParametro)

		if err != nil || id <= 0 {
			http.Error(w, "ID invalido", http.StatusBadRequest)
			return
		}

		for _, c := range lista {
			if c.GetID() == id {
				json.NewEncoder(w).Encode(CategoriaResponse{
					ID:     c.GetID(),
					Nombre: c.GetNombre(),
				})
				return
			}
		}

		http.Error(w, "Categoria no encontrada", http.StatusNotFound)
		return
	}

	// Consultar todas las categorias.
	respuesta := make([]CategoriaResponse, 0, len(lista))

	for _, c := range lista {
		respuesta = append(respuesta, CategoriaResponse{
			ID:     c.GetID(),
			Nombre: c.GetNombre(),
		})
	}

	json.NewEncoder(w).Encode(respuesta)
}

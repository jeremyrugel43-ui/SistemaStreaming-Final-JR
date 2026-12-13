package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"streaming/reproduccion"
)

type ReproduccionRequest struct {
	IDUsuario int    `json:"idUsuario"`
	Contenido string `json:"contenido"`
	Fecha     string `json:"fecha"`
}

type ReproduccionResponse struct {
	IDUsuario int    `json:"idUsuario"`
	Contenido string `json:"contenido"`
	Fecha     string `json:"fecha"`
}

func GestionReproduccion(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {

	case http.MethodGet:

		lista := reproduccion.ListarHistorial()

		idParametro := r.URL.Query().Get("idUsuario")

		if idParametro != "" {
			id, err := strconv.Atoi(idParametro)

			if err != nil || id <= 0 {
				http.Error(w, "ID de usuario invalido", http.StatusBadRequest)
				return
			}

			respuesta := make([]ReproduccionResponse, 0)

			for _, registro := range lista {
				if registro.GetIDUsuario() == id {
					respuesta = append(respuesta, ReproduccionResponse{
						IDUsuario: registro.GetIDUsuario(),
						Contenido: registro.GetContenido(),
						Fecha:     registro.GetFecha(),
					})
				}
			}

			json.NewEncoder(w).Encode(respuesta)
			return
		}

		respuesta := make([]ReproduccionResponse, 0, len(lista))

		for _, registro := range lista {
			respuesta = append(respuesta, ReproduccionResponse{
				IDUsuario: registro.GetIDUsuario(),
				Contenido: registro.GetContenido(),
				Fecha:     registro.GetFecha(),
			})
		}

		json.NewEncoder(w).Encode(respuesta)

	case http.MethodPost:

		var datos ReproduccionRequest

		err := json.NewDecoder(r.Body).Decode(&datos)

		if err != nil {
			http.Error(w, "Datos JSON invalidos", http.StatusBadRequest)
			return
		}

		err = reproduccion.RegistrarReproduccion(
			datos.IDUsuario,
			datos.Contenido,
			datos.Fecha,
		)

		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(map[string]string{
			"mensaje": "Reproduccion registrada correctamente",
		})

	default:
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
	}
}

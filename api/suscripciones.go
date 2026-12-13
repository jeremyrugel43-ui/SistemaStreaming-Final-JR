package api

import (
	"encoding/json"
	"net/http"

	"streaming/suscripciones"
)

type SuscripcionRequest struct {
	IDUsuario int    `json:"idUsuario"`
	Plan      string `json:"plan"`
}

type SuscripcionResponse struct {
	IDUsuario int     `json:"idUsuario"`
	Plan      string  `json:"plan"`
	Precio    float64 `json:"precio"`
	Estado    string  `json:"estado"`
}

func GestionSuscripciones(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {

	case http.MethodGet:

		lista := suscripciones.ListarSuscripciones()

		respuesta := make([]SuscripcionResponse, 0, len(lista))

		for _, s := range lista {
			respuesta = append(respuesta, SuscripcionResponse{
				IDUsuario: s.GetIDUsuario(),
				Plan:      s.GetPlan(),
				Precio:    s.GetPrecio(),
				Estado:    s.GetEstado(),
			})
		}

		json.NewEncoder(w).Encode(respuesta)

	case http.MethodPost:

		var datos SuscripcionRequest

		err := json.NewDecoder(r.Body).Decode(&datos)

		if err != nil {
			http.Error(w, "Datos JSON invalidos", http.StatusBadRequest)
			return
		}

		err = suscripciones.RegistrarSuscripcion(datos.IDUsuario, datos.Plan)

		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(map[string]string{
			"mensaje": "Suscripcion registrada correctamente",
		})

	default:
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
	}
}

package api

import (
	"encoding/json"
	"net/http"
	"streaming/usuarios"
)

// Datos para registrar usuarios.
type UsuarioRequest struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
	Plan   string `json:"plan"`
}

// Respuesta pública del usuario.
type UsuarioResponse struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
	Plan   string `json:"plan"`
}

// GestionUsuarios permite registrar y consultar usuarios.
func (api *ServidorAPI) GestionUsuarios(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {

	case http.MethodGet:

		api.mutex.RLock()
		lista := api.gestor.Listar()
		api.mutex.RUnlock()

		respuesta := make([]UsuarioResponse, 0, len(lista))

		for _, u := range lista {
			respuesta = append(respuesta, UsuarioResponse{
				ID:     u.GetID(),
				Nombre: u.GetNombre(),
				Correo: u.GetCorreo(),
				Plan:   u.GetPlan(),
			})
		}

		json.NewEncoder(w).Encode(respuesta)

	case http.MethodPost:

		var datos UsuarioRequest

		err := json.NewDecoder(r.Body).Decode(&datos)

		if err != nil {
			http.Error(w, "Datos JSON invalidos", http.StatusBadRequest)
			return
		}

		nuevo, err := usuarios.NuevoUsuario(
			datos.ID,
			datos.Nombre,
			datos.Correo,
			datos.Plan,
		)

		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		api.mutex.Lock()
		err = api.gestor.Registrar(nuevo)
		api.mutex.Unlock()

		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}

		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(map[string]string{
			"mensaje": "Usuario registrado correctamente",
		})

	default:

		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
	}
}

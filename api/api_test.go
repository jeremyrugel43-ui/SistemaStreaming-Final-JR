package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestEstadoServidor(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/estado", nil)
	rec := httptest.NewRecorder()

	EstadoServidor(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Se esperaba estado 200, se obtuvo %d", rec.Code)
	}
}

func TestListarCategoriasAPI(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/categorias", nil)
	rec := httptest.NewRecorder()

	GestionCategorias(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Se esperaba estado 200, se obtuvo %d", rec.Code)
	}

	var categorias []CategoriaResponse

	err := json.Unmarshal(rec.Body.Bytes(), &categorias)

	if err != nil {
		t.Fatalf("Error al interpretar JSON: %v", err)
	}

	if len(categorias) != 6 {
		t.Errorf("Se esperaban 6 categorias, se encontraron %d", len(categorias))
	}
}

func TestMetodoNoPermitidoCategorias(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/categorias", nil)
	rec := httptest.NewRecorder()

	GestionCategorias(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("Se esperaba estado 405, se obtuvo %d", rec.Code)
	}
}

func TestListarContenidosAPI(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/contenidos", nil)
	rec := httptest.NewRecorder()

	GestionContenidos(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Se esperaba estado 200, se obtuvo %d", rec.Code)
	}
}

func TestListarSuscripcionesAPI(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/suscripciones", nil)
	rec := httptest.NewRecorder()

	GestionSuscripciones(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Se esperaba estado 200, se obtuvo %d", rec.Code)
	}
}

func TestListarReproduccionAPI(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/reproduccion", nil)
	rec := httptest.NewRecorder()

	GestionReproduccion(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Se esperaba estado 200, se obtuvo %d", rec.Code)
	}
}

// Prueba de concurrencia para el registro de reproducciones.
func TestConcurrenciaReproducciones(t *testing.T) {
	var wg sync.WaitGroup

	for i := 1; i <= 50; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			datos := fmt.Sprintf(
				`{"idUsuario":%d,"contenido":"Pelicula de prueba","fecha":"12/12/2026"}`,
				id,
			)

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/reproduccion",
				strings.NewReader(datos),
			)

			rec := httptest.NewRecorder()

			GestionReproduccion(rec, req)

			if rec.Code != http.StatusCreated {
				t.Errorf("Error al registrar reproduccion: estado %d", rec.Code)
			}
		}(i)
	}

	wg.Wait()
}

// Prueba de concurrencia para consultar categorias.
func TestConcurrenciaCategorias(t *testing.T) {
	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			req := httptest.NewRequest(
				http.MethodGet,
				"/api/categorias",
				nil,
			)

			rec := httptest.NewRecorder()

			GestionCategorias(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("Error al consultar categorias: estado %d", rec.Code)
			}
		}()
	}

	wg.Wait()
}

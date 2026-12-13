# 🎬 SistemaStreaming

Sistema de gestión de una plataforma de streaming desarrollado en Go. Permite administrar usuarios, contenidos, categorías, suscripciones e historial de reproducción mediante una aplicación de consola y una API REST.

Creado por Jeremy Rugel André Crúz.

## 🚀 Tecnologías utilizadas

- Lenguaje de programación: Go.
- Servidor HTTP: paquete `net/http`.
- Formato de intercambio de datos: JSON.
- Pruebas automatizadas: paquete `testing`.
- Pruebas HTTP: paquete `net/http/httptest`.
- Concurrencia: goroutines, WaitGroup y mutex.
- Herramienta de pruebas de API: Postman.

## 📁 Estructura del proyecto

```text
SistemaStreaming/
│
├── api/
│   ├── servidor.go
│   ├── usuarios.go
│   ├── contenidos.go
│   ├── categorias.go
│   ├── suscripciones.go
│   ├── reproduccion.go
│   └── api_test.go
│
├── categorias/
├── contenidos/
├── reproduccion/
├── suscripciones/
├── usuarios/
│
├── main.go
├── go.mod
└── README.md
```

## ⚙️ Funcionalidades

### Gestión de usuarios
- Registrar usuarios.
- Consultar usuarios.
- Validar información.
- Manejar errores.

### Gestión de contenidos
- Registrar contenidos.
- Consultar contenidos.
- Eliminar contenidos.
- Administrar información de películas y otros contenidos.

### Gestión de categorías
- Consultar las categorías disponibles.
- Buscar categorías mediante su identificador.

### Gestión de suscripciones
- Registrar suscripciones.
- Consultar suscripciones.
- Validar planes disponibles.
- Controlar suscripciones activas.

### Historial de reproducción
- Registrar reproducciones.
- Consultar el historial.
- Consultar reproducciones por usuario.
- Validar fechas.

## 🌐 API REST

El sistema utiliza un servidor HTTP que funciona en:

`http://localhost:8080`

### Endpoints disponibles

| Método | Endpoint | Funcionalidad |
|---|---|---|
| GET | `/api/estado` | Consultar estado del servidor |
| GET | `/api/usuarios` | Listar usuarios |
| POST | `/api/usuarios` | Registrar usuario |
| GET | `/api/contenidos` | Listar contenidos |
| POST | `/api/contenidos` | Registrar contenido |
| DELETE | `/api/contenidos?id=1` | Eliminar contenido |
| GET | `/api/categorias` | Listar categorías |
| GET | `/api/categorias?id=1` | Consultar categoría |
| GET | `/api/suscripciones` | Listar suscripciones |
| POST | `/api/suscripciones` | Registrar suscripción |
| GET | `/api/reproduccion` | Consultar historial |
| POST | `/api/reproduccion` | Registrar reproducción |
| GET | `/api/reproduccion?idUsuario=101` | Consultar historial por usuario |

### Ejemplo de registro de usuario

Método: POST

Endpoint: `/api/usuarios`

```json
{
    "id": 101,
    "nombre": "Jeremy Rugel",
    "correo": "jeremy@gmail.com",
    "plan": "Premium"
}
```

### Ejemplo de registro de contenido

Método: POST

Endpoint: `/api/contenidos`

```json
{
    "id": 1,
    "nombre": "Interestelar",
    "tipo": "Pelicula",
    "categoria": "Ciencia Ficcion",
    "duracion": "2h 49min"
}
```

### Ejemplo de registro de suscripción

Método: POST

Endpoint: `/api/suscripciones`

```json
{
    "idUsuario": 101,
    "plan": "Premium"
}
```

### Ejemplo de registro de reproducción

Método: POST

Endpoint: `/api/reproduccion`

```json
{
    "idUsuario": 101,
    "contenido": "Interestelar",
    "fecha": "12/12/2026"
}
```

## 🔒 Concurrencia

Se incorporaron mecanismos de sincronización mediante mutex para proteger el acceso concurrente a estructuras de datos compartidas.

También se utilizaron goroutines y WaitGroup para ejecutar pruebas concurrentes.

## 🧪 Pruebas automatizadas

El proyecto incluye pruebas para verificar:

- Estado del servidor.
- Consulta de categorías.
- Validación de métodos HTTP.
- Consulta de contenidos.
- Consulta de suscripciones.
- Consulta del historial de reproducción.
- Registro concurrente de reproducciones.
- Consulta concurrente de categorías.

Para ejecutar las pruebas:

```bash
go test ./...
```

Para visualizar los resultados detallados:

```bash
go test -v ./...
```

Para detectar condiciones de carrera, cuando CGO y un compilador C estén configurados:

```bash
go test -race ./...
```

## ▶️ Instalación y ejecución

1. Clonar el repositorio:

```bash
git clone https://github.com/jeremyrugel43-ui/SistemaStreaming-2-.git
```

2. Ingresar a la carpeta:

```bash
cd SistemaStreaming-2-
```

3. Compilar el proyecto:

```bash
go build ./...
```

4. Ejecutar el sistema:

```bash
go run .
```

5. Abrir Postman y probar los endpoints disponibles en `http://localhost:8080`.

## 👨‍💻 Autor

**Jeremy Rugel**

Proyecto académico desarrollado en Go como parte de las actividades de programación y desarrollo de software.

---

**SistemaStreaming – Gestión de contenidos y servicios de streaming.**
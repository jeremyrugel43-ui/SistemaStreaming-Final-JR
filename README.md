# SistemaStreaming

## 1. Descripción del proyecto

SistemaStreaming es una aplicación desarrollada en el lenguaje de programación Go, cuyo propósito es gestionar las principales operaciones de una plataforma de streaming.

El sistema permite administrar usuarios, contenidos audiovisuales, categorías, suscripciones e historial de reproducción. Además, incorpora una API REST que permite acceder a las funcionalidades mediante servicios web e intercambiar información utilizando el formato JSON.

Este proyecto integra los conocimientos adquiridos durante las cuatro unidades de la asignatura.

## 2. Objetivo general

Desarrollar un sistema de gestión de streaming utilizando el lenguaje Go, aplicando programación modular, estructuras de datos, encapsulación, interfaces, polimorfismo, manejo de errores, servicios web, serialización JSON y mecanismos de concurrencia.

## 3. Datos del proyecto

- **Nombre:** SistemaStreaming.
- **Lenguaje:** Go.
- **Asignatura:** Generación de Servicios Web.
- **Integrantes:** [Agregar nombres completos del grupo].
- **Docente:** [Nombre del docente].
- **Fecha:** Diciembre de 2026.
- **Repositorio:** https://github.com/jeremyrugel43-ui/SistemaStreaming-Final-JR

## 4. Principales funcionalidades

### Gestión de usuarios
Permite registrar, consultar, buscar y administrar usuarios del sistema, aplicando validaciones y encapsulación de datos.

### Gestión de contenidos
Permite registrar, consultar y eliminar contenidos audiovisuales.

### Gestión de categorías
Permite consultar las categorías disponibles para organizar los contenidos.

### Gestión de suscripciones
Permite registrar y consultar las suscripciones de los usuarios, incluyendo los planes disponibles.

### Historial de reproducción
Permite registrar reproducciones y consultar el historial de contenidos reproducidos por los usuarios.

### API REST
El sistema incorpora servicios web que permiten realizar operaciones mediante solicitudes HTTP y respuestas en formato JSON.

### Concurrencia
Se utilizan mecanismos de sincronización mediante mutex para proteger el acceso concurrente a determinadas estructuras de datos.

### Pruebas automatizadas
Se implementan pruebas para verificar el funcionamiento de los servicios web, sus respuestas y el comportamiento concurrente.

## 5. Tecnologías utilizadas

- Go.
- Paquete net/http.
- JSON.
- Goroutines.
- Mutex y sincronización.
- Paquete testing.
- httptest.
- Postman.
- Git y GitHub.

## 6. Servicios web disponibles

| Funcionalidad | Método HTTP | Endpoint |
|---|---|---|
| Estado del sistema | GET | /api/estado |
| Consultar usuarios | GET | /api/usuarios |
| Registrar usuarios | POST | /api/usuarios |
| Consultar contenidos | GET | /api/contenidos |
| Registrar contenidos | POST | /api/contenidos |
| Eliminar contenidos | DELETE | /api/contenidos?id=1 |
| Consultar categorías | GET | /api/categorias |
| Consultar suscripciones | GET | /api/suscripciones |
| Registrar suscripciones | POST | /api/suscripciones |
| Consultar reproducciones | GET | /api/reproduccion |
| Registrar reproducciones | POST | /api/reproduccion |

También se permite consultar categorías por identificador y filtrar el historial de reproducción por usuario.

## 7. Estructura del proyecto

```text
SistemaStreaming/
│
├── api/
├── categorias/
├── contenidos/
├── reproduccion/
├── suscripciones/
├── usuarios/
├── postman/
├── .postman/
│
├── main.go
├── go.mod
└── README.md
```

## 8. Instalación y ejecución

Clonar el repositorio:

```bash
git clone https://github.com/jeremyrugel43-ui/SistemaStreaming-Final-JR.git
```

Ingresar a la carpeta:

```bash
cd SistemaStreaming-Final-JR
```

Compilar el proyecto:

```bash
go build ./...
```

Ejecutar las pruebas:

```bash
go test ./...
```

Ejecutar el sistema:

```bash
go run .
```

## 9. Pruebas de funcionamiento

Las funcionalidades de la API REST pueden probarse mediante Postman.

Las pruebas automatizadas permiten verificar las respuestas de los servicios, los métodos HTTP y el comportamiento concurrente.

## 10. Conclusión

El desarrollo de SistemaStreaming permitió integrar los conocimientos adquiridos durante las cuatro unidades de la asignatura, fortaleciendo las habilidades de programación en Go, organización modular, manejo de datos, desarrollo de servicios web y pruebas de software.

El proyecto representa una base funcional que puede ampliarse en el futuro mediante nuevas tecnologías como inteligencia artificial, computación en la nube y sistemas de recomendación personalizados.

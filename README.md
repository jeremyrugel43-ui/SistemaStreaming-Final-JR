# SistemaStreaming
  Por Jeremy Rugel 
## 1. Descripción del proyecto

SistemaStreaming es una aplicación desarrollada en el lenguaje de programación Go, cuyo propósito es gestionar las principales operaciones de una plataforma de streaming.

El sistema permite administrar usuarios, contenidos audiovisuales, categorías, suscripciones e historial de reproducción. Además, incorpora una API REST que permite acceder a las funcionalidades mediante servicios web e intercambiar información utilizando el formato JSON.

Este proyecto integra los conocimientos adquiridos durante las cuatro unidades de la asignatura Generación de Servicios Web, desde la planificación y diseño inicial hasta la implementación, integración y pruebas del producto final.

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

## 4. Alcance del proyecto

El proyecto contempla el desarrollo de un sistema de gestión de streaming que permite administrar las principales operaciones de una plataforma de entretenimiento digital.

Su alcance comprende:

- Gestión y registro de usuarios.
- Administración de contenidos audiovisuales.
- Organización de contenidos mediante categorías.
- Administración de planes y suscripciones.
- Registro y consulta del historial de reproducción.
- Implementación de programación funcional y modular.
- Aplicación de encapsulación, métodos, manejo de errores, interfaces y polimorfismo.
- Desarrollo de servicios web mediante una API REST.
- Intercambio de información mediante serialización JSON.
- Implementación de mecanismos de sincronización y concurrencia.
- Realización de pruebas automatizadas.
- Documentación técnica y publicación del proyecto en GitHub.

## 5. Planificación y cronograma del proyecto (semanas 1 a 8)

El proyecto integrador se desarrolló progresivamente durante ocho semanas, relacionando los ocho temas de la asignatura con las cuatro unidades de aprendizaje.

| Semana | Unidad | Tema | Actividades desarrolladas |
|---|---|---|---|
| S1 | Unidad 1 | Tema 1 | Selección del proyecto SistemaStreaming, identificación de la problemática, definición del objetivo general y reconocimiento de las funcionalidades del sistema. |
| S2 | Unidad 1 | Tema 2 | Diseño de la estructura del sistema, identificación de paquetes, organización de módulos y aplicación de programación funcional utilizando Go. |
| S3 | Unidad 2 | Tema 3 | Preparación del ambiente de desarrollo, creación del proyecto en Go y desarrollo de las primeras estructuras y funcionalidades del sistema. |
| S4 | Unidad 2 | Tema 4 | Desarrollo de los módulos de usuarios, contenidos, categorías, suscripciones y reproducción. Integración de las funcionalidades principales. |
| S5 | Unidad 3 | Tema 5 | Implementación de estructuras, encapsulación y métodos getters y setters. |
| S6 | Unidad 3 | Tema 6 | Incorporación del manejo de errores, interfaces, polimorfismo, comentarios y documentación del código. |
| S7 | Unidad 4 | Tema 7 | Desarrollo e integración de servicios web mediante una API REST. Implementación de métodos HTTP y respuestas en formato JSON. |
| S8 | Unidad 4 | Tema 8 | Realización de pruebas automatizadas, verificación de servicios web mediante Postman, documentación final, publicación en GitHub y presentación del proyecto integrador. |

### Integración de las cuatro unidades

| Etapa | Semanas | Resultado esperado |
|---|---|---|
| Planificación y diseño | S1 - S2 | Definición del proyecto, objetivos, módulos y estructura del sistema. |
| Desarrollo del sistema | S3 - S4 | Construcción de los módulos y funcionalidades principales. |
| Implementación de conceptos de programación | S5 - S6 | Incorporación de encapsulación, manejo de errores, interfaces y polimorfismo. |
| Integración de servicios web | S7 - S8 | Implementación de API REST, serialización JSON, pruebas y documentación final. |

### Actividades autónomas y entregables

**Actividad autónoma 1 – Unidad 1 (Temas 1 y 2)**

Se realizó la selección del sistema de gestión, identificación de objetivos, definición de módulos, selección de paquetes y diseño de la estructura inicial del proyecto.

**Actividad autónoma 2 – Unidades 2 y 3 (Temas 3, 4, 5 y 6)**

Se desarrolló el sistema de gestión utilizando Go, incorporando las funcionalidades principales, estructuras, encapsulación, manejo de errores, interfaces y polimorfismo.

**Proyecto integrador final – Unidad 4 (Temas 7 y 8)**

Se integraron los servicios web mediante una API REST, se implementó la serialización JSON, se realizaron pruebas automatizadas y verificaciones mediante Postman, y se completó la documentación y publicación del proyecto en GitHub.

## 6. Principales funcionalidades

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

## 7. Tecnologías utilizadas

- Go.
- Paquete net/http.
- JSON.
- Goroutines.
- Mutex y sincronización.
- Paquete testing.
- httptest.
- Postman.
- Git y GitHub.

## 8. Servicios web disponibles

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

## 9. Estructura del proyecto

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

## 10. Instalación y ejecución

### Clonar el repositorio

```bash
git clone https://github.com/jeremyrugel43-ui/SistemaStreaming-Final-JR.git
```

### Ingresar a la carpeta

```bash
cd SistemaStreaming-Final-JR
```

### Compilar el proyecto

```bash
go build ./...
```

### Ejecutar las pruebas

```bash
go test ./...
```

### Ejecutar el sistema

```bash
go run .
```

## 11. Pruebas de funcionamiento

Las funcionalidades de la API REST pueden probarse mediante Postman, utilizando solicitudes HTTP para consultar, registrar y eliminar información.

Las pruebas automatizadas permiten verificar las respuestas de los servicios, los métodos HTTP y el comportamiento concurrente.

Para ejecutar todas las pruebas se utiliza:

```bash
go test -v ./...
```

## 12. Resultado final del proyecto

Al finalizar las ocho semanas, se obtuvo un sistema de gestión de streaming desarrollado en Go, organizado mediante módulos independientes e integrado con una API REST.

El sistema permite administrar usuarios, contenidos, categorías, suscripciones e historial de reproducción. Además, incorpora respuestas JSON, mecanismos de concurrencia y pruebas automatizadas.

El producto final integra los conocimientos de las cuatro unidades de la asignatura y cuenta con documentación técnica y código fuente publicado en GitHub.

## 13. Conclusión

El desarrollo de SistemaStreaming permitió integrar los conocimientos adquiridos durante las cuatro unidades de la asignatura, fortaleciendo las habilidades de programación en Go, organización modular, manejo de datos, desarrollo de servicios web y pruebas de software.

Durante las ocho semanas se pasó desde la planificación y diseño inicial hasta la implementación de funcionalidades, aplicación de conceptos de programación y generación de servicios web.

El proyecto representa una base funcional que puede ampliarse en el futuro mediante nuevas tecnologías como inteligencia artificial, computación en la nube y sistemas de recomendación personalizados.

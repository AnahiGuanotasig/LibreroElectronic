# LibreroElectronic

Es una aplicación web para administrar y consultar una biblioteca de libros digitales. El backend está desarrollado en Go, usa PostgreSQL para persistir la información y sirve las páginas HTML de la carpeta `web`.

## Datos del proyecto

- **Nombre del estudiante:** Anahi Guanotasig
- **Curso o asignatura:** PROGRAMACION ORIENTADA A OBJETOS
- **Institución:** Universidad Internacional Del Ecuador
- **Docente:** HECTOR GUILLERMO AVALOS SILVA
- **Fecha:** 13/12/2026

## Objetivo del programa

Desarrollar una aplicación web que permita administrar un catálogo de libros digitales y facilitar su consulta, visualización y descarga. El sistema distingue entre lectores y administradores, organiza los libros por categorías y registra el historial de descargas de los usuarios.

## Funcionalidades principales

### Lectores

- Crear una cuenta. El registro público asigna automáticamente el rol `lector`.
- Iniciar sesión y consultar el perfil propio.
- Explorar los libros como una lista con título, autor, ISBN, categoría y fecha de publicación.
- Visualizar un libro en el navegador cuando el formato sea compatible, o descargarlo.
- Consultar el historial propio de descargas.

### Administradores

- Iniciar sesión en el panel de administración.
- Crear libros seleccionando un archivo desde el equipo. La aplicación lo envía y almacena como una cadena Base64 en `ruta_archivo`.
- Asociar cada libro a una categoría.
- Consultar, visualizar, descargar y eliminar libros.
- Abrir ventanas con la lista de usuarios registrados y el historial general de descargas.
- Crear o actualizar libros y crear categorías mediante las rutas administrativas correspondientes.

### Autenticación y datos

- Las contraseñas se almacenan usando hashes bcrypt.
- La autenticación utiliza tokens Bearer firmados, con una duración de 24 horas.
- Las rutas administrativas verifican el rol `admin`.
- Los historiales muestran el libro, el usuario correspondiente cuando aplica y la fecha del evento.

## Tecnologías

- Go
- PostgreSQL
- HTML, CSS y JavaScript
- `pgx` para la conexión con PostgreSQL
- bcrypt para el hash de contraseñas

## Estructura del proyecto

```text
cmd/api/       Inicio del servidor HTTP y registro de rutas
controllers/   Controladores HTTP, validación y autenticación
models/        Consultas y acceso a PostgreSQL
web/           Interfaz web: login, registro, libros, perfil y panel admin
```

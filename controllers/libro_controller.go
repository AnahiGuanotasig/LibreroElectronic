package controllers

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/AnahiGuanotasig/LibreroElectronic/models"
)

type LibroController struct {
	Libros    *models.LibroModel
	Descargas *models.DescargaModel
}

type libroRequest struct {
	Titulo           string  `json:"titulo"`
	Autor            string  `json:"autor"`
	ISBN             string  `json:"isbn"`
	CategoriaID      *int    `json:"categoria_id"`
	RutaArchivo      string  `json:"ruta_archivo"`
	ArchivoBase64    string  `json:"archivo_base64"`
	FechaPublicacion *string `json:"fecha_publicacion"`
}

func parsearLibroRequest(req libroRequest) (models.CrearLibroInput, string) {
	titulo := strings.TrimSpace(req.Titulo)
	autor := strings.TrimSpace(req.Autor)
	isbn := strings.TrimSpace(req.ISBN)
	ruta := strings.TrimSpace(req.RutaArchivo)
	if strings.TrimSpace(req.ArchivoBase64) != "" {
		ruta = strings.TrimSpace(req.ArchivoBase64)
	}

	if titulo == "" || autor == "" || isbn == "" || ruta == "" {
		return models.CrearLibroInput{}, "titulo, autor, isbn y archivo_base64 son obligatorios"
	}

	if strings.HasPrefix(ruta, "data:") {
		partes := strings.SplitN(ruta, ",", 2)
		if len(partes) != 2 || partes[1] == "" {
			return models.CrearLibroInput{}, "archivo_base64 no valido"
		}
		if _, err := base64.StdEncoding.DecodeString(partes[1]); err != nil {
			return models.CrearLibroInput{}, "archivo_base64 no valido"
		}
	}

	var fechaPtr *time.Time
	if req.FechaPublicacion != nil && strings.TrimSpace(*req.FechaPublicacion) != "" {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(*req.FechaPublicacion))
		if err != nil {
			return models.CrearLibroInput{}, "fecha_publicacion debe tener formato YYYY-MM-DD"
		}
		fechaPtr = &t
	}

	return models.CrearLibroInput{
		Titulo:           titulo,
		Autor:            autor,
		ISBN:             isbn,
		CategoriaID:      req.CategoriaID,
		RutaArchivo:      ruta,
		FechaPublicacion: fechaPtr,
	}, ""
}

func (c *LibroController) Listar(w http.ResponseWriter, r *http.Request) {
	var categoriaID *int

	if catParam := r.URL.Query().Get("categoria_id"); catParam != "" {
		parsedID, err := strconv.Atoi(catParam)
		if err != nil || parsedID <= 0 {
			escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "categoria_id inválido"})
			return
		}
		categoriaID = &parsedID
	}

	libros, err := c.Libros.Listar(r.Context(), categoriaID)
	if err != nil {
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "error al obtener libros"})
		return
	}

	escribirJSON(w, http.StatusOK, libros)
}

func (c *LibroController) ObtenerPorID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "id de libro inválido"})
		return
	}

	libro, err := c.Libros.ObtenerPorID(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrLibroNoEncontrado) {
			escribirJSON(w, http.StatusNotFound, map[string]string{"error": "libro no encontrado"})
			return
		}
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "error al consultar el libro"})
		return
	}

	escribirJSON(w, http.StatusOK, libro)
}

func (c *LibroController) Crear(w http.ResponseWriter, r *http.Request) {
	var req libroRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}

	input, msgError := parsearLibroRequest(req)
	if msgError != "" {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": msgError})
		return
	}

	libro, err := c.Libros.Crear(r.Context(), input)
	if err != nil {
		if errors.Is(err, models.ErrISBNDuplicado) {
			escribirJSON(w, http.StatusConflict, map[string]string{"error": "el isbn ya existe"})
			return
		}
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "no se pudo crear el libro"})
		return
	}

	escribirJSON(w, http.StatusCreated, libro)
}

func (c *LibroController) Actualizar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "id de libro inválido"})
		return
	}

	var req libroRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}

	input, msgError := parsearLibroRequest(req)
	if msgError != "" {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": msgError})
		return
	}

	libro, err := c.Libros.Actualizar(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, models.ErrLibroNoEncontrado) {
			escribirJSON(w, http.StatusNotFound, map[string]string{"error": "libro no encontrado"})
			return
		}
		if errors.Is(err, models.ErrISBNDuplicado) {
			escribirJSON(w, http.StatusConflict, map[string]string{"error": "el isbn ya existe"})
			return
		}
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "no se pudo actualizar el libro"})
		return
	}

	escribirJSON(w, http.StatusOK, libro)
}

func (c *LibroController) Eliminar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "id de libro inválido"})
		return
	}

	if err := c.Libros.Eliminar(r.Context(), id); err != nil {
		if errors.Is(err, models.ErrLibroNoEncontrado) {
			escribirJSON(w, http.StatusNotFound, map[string]string{"error": "libro no encontrado"})
			return
		}
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "no se pudo eliminar el libro"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (c *LibroController) DescargarArchivo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "id de libro inválido"})
		return
	}

	libro, err := c.Libros.ObtenerPorID(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrLibroNoEncontrado) {
			escribirJSON(w, http.StatusNotFound, map[string]string{"error": "libro no encontrado"})
			return
		}
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "error al consultar el libro"})
		return
	}

	if strings.HasPrefix(libro.RutaArchivo, "data:") {
		partes := strings.SplitN(libro.RutaArchivo, ",", 2)
		if len(partes) != 2 {
			escribirJSON(w, http.StatusNotFound, map[string]string{"error": "archivo del libro no disponible"})
			return
		}

		encabezado := strings.TrimPrefix(partes[0], "data:")
		tipoArchivo := strings.TrimSuffix(encabezado, ";base64")
		if tipoArchivo == "" {
			tipoArchivo = "application/octet-stream"
		}

		contenido, err := base64.StdEncoding.DecodeString(partes[1])
		if err != nil {
			escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "archivo del libro dañado"})
			return
		}

		nombreArchivo := libro.Titulo
		if extensiones, _ := mime.ExtensionsByType(tipoArchivo); len(extensiones) > 0 {
			nombreArchivo += extensiones[0]
		}
		nombreArchivo = filepath.Base(nombreArchivo)

		if uidParam := r.URL.Query().Get("usuario_id"); uidParam != "" {
			usuarioID, err := strconv.Atoi(uidParam)
			if err == nil && usuarioID > 0 && c.Descargas != nil {
				if _, err := c.Descargas.Registrar(r.Context(), usuarioID, libro.ID); err != nil {
					log.Printf("no se pudo registrar descarga desde archivo: %v", err)
				}
			}
		}

		disposition := "attachment"
		if r.URL.Query().Get("visualizar") == "1" {
			disposition = "inline"
		}
		w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": nombreArchivo}))
		w.Header().Set("Content-Type", tipoArchivo)
		http.ServeContent(w, r, nombreArchivo, time.Time{}, bytes.NewReader(contenido))
		return
	}

	info, err := os.Stat(libro.RutaArchivo)
	if err != nil || info.IsDir() {
		escribirJSON(w, http.StatusNotFound, map[string]string{"error": "archivo del libro no disponible en servidor"})
		return
	}

	if uidParam := r.URL.Query().Get("usuario_id"); uidParam != "" {
		usuarioID, err := strconv.Atoi(uidParam)
		if err != nil || usuarioID <= 0 {
			escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "usuario_id inválido"})
			return
		}
		if c.Descargas != nil {
			if _, err := c.Descargas.Registrar(r.Context(), usuarioID, libro.ID); err != nil {
				log.Printf("no se pudo registrar descarga desde archivo: %v", err)
			}
		}
	}

	disposition := "attachment"
	if r.URL.Query().Get("visualizar") == "1" {
		disposition = "inline"
	}
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": info.Name()}))
	http.ServeFile(w, r, libro.RutaArchivo)
}

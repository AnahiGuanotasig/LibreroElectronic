package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/AnahiGuanotasig/LibreroElectronic/internal/models"
)

type LibroController struct {
	Libros *models.LibroModel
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

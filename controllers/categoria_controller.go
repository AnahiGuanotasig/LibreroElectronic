package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/AnahiGuanotasig/LibreroElectronic/models"
)

type CategoriaController struct {
	Categorias *models.CategoriaModel
}

type crearCategoriaRequest struct {
	Nombre      string  `json:"nombre"`
	Descripcion *string `json:"descripcion"`
}

func (c *CategoriaController) Listar(w http.ResponseWriter, r *http.Request) {
	categorias, err := c.Categorias.Listar(r.Context())
	if err != nil {
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "error al obtener categorias"})
		return
	}

	escribirJSON(w, http.StatusOK, categorias)
}

func (c *CategoriaController) Crear(w http.ResponseWriter, r *http.Request) {
	var req crearCategoriaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}

	req.Nombre = strings.TrimSpace(req.Nombre)
	if req.Nombre == "" {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "el nombre de la categoria es obligatorio"})
		return
	}

	categoria, err := c.Categorias.Crear(r.Context(), req.Nombre, req.Descripcion)
	if err != nil {
		if errors.Is(err, models.ErrCategoriaDuplicada) {
			escribirJSON(w, http.StatusConflict, map[string]string{"error": "la categoria ya existe"})
			return
		}
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "no se pudo crear la categoria"})
		return
	}

	escribirJSON(w, http.StatusCreated, categoria)
}

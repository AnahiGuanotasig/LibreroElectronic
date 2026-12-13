package controllers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/AnahiGuanotasig/LibreroElectronic/models"
)

type DescargaController struct {
	Descargas *models.DescargaModel
}

type registrarDescargaRequest struct {
	UsuarioID int `json:"usuario_id"`
	LibroID   int `json:"libro_id"`
}

func escribirJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (c *DescargaController) Registrar(w http.ResponseWriter, r *http.Request) {
	var req registrarDescargaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}

	if req.UsuarioID <= 0 || req.LibroID <= 0 {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "usuario_id y libro_id deben ser mayores a 0"})
		return
	}

	descarga, err := c.Descargas.Registrar(r.Context(), req.UsuarioID, req.LibroID)
	if err != nil {
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "no se pudo registrar la descarga"})
		return
	}

	log.Printf("[AUDITORIA] Usuario %d descargo libro %d (registro #%d en PostgreSQL)",
		descarga.UsuarioID, descarga.LibroID, descarga.ID)

	escribirJSON(w, http.StatusCreated, descarga)
}

func (c *DescargaController) ListarPorUsuario(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(usuarioContextKey).(*UsuarioAuth)
	if !ok || claims == nil {
		escribirJSON(w, http.StatusUnauthorized, map[string]string{"error": "no autorizado"})
		return
	}

	idParam := r.PathValue("id")
	usuarioID, err := strconv.Atoi(idParam)
	if err != nil || usuarioID <= 0 {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "id de usuario inválido"})
		return
	}
	if claims.Rol != "admin" && claims.UserID != usuarioID {
		escribirJSON(w, http.StatusForbidden, map[string]string{"error": "no puedes consultar el historial de otro usuario"})
		return
	}

	historial, err := c.Descargas.ListarPorUsuario(r.Context(), usuarioID)
	if err != nil {
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "error al consultar historial"})
		return
	}

	escribirJSON(w, http.StatusOK, historial)
}

func (c *DescargaController) ListarTodas(w http.ResponseWriter, r *http.Request) {
	historial, err := c.Descargas.ListarTodas(r.Context())
	if err != nil {
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "no se pudo consultar el historial de descargas"})
		return
	}

	escribirJSON(w, http.StatusOK, historial)
}

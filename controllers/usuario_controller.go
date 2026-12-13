package controllers

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/AnahiGuanotasig/LibreroElectronic/models"
	"golang.org/x/crypto/bcrypt"
)

type contextKey string

const usuarioContextKey contextKey = "usuarioAuth"

type UsuarioAuth struct {
	UserID int    `json:"sub"`
	Rol    string `json:"rol"`
	Exp    int64  `json:"exp"`
}

type UsuarioController struct {
	Usuarios *models.UsuarioModel
	JWTClave []byte
	Duracion time.Duration
}

func NuevoUsuarioController(usuarios *models.UsuarioModel) *UsuarioController {
	secret := os.Getenv("JWT_SECRET")
	var clave []byte
	if secret != "" {
		clave = []byte(secret)
	} else {
		clave = make([]byte, 32)
		if _, err := rand.Read(clave); err != nil {
			clave = []byte("clave-desarrollo-cambiar-en-produccion")
		}
	}

	return &UsuarioController{
		Usuarios: usuarios,
		JWTClave: clave,
		Duracion: 24 * time.Hour,
	}
}

type registroRequest struct {
	Nombre   string `json:"nombre"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (c *UsuarioController) firmarToken(userID int, rol string) (string, error) {
	payload := UsuarioAuth{
		UserID: userID,
		Rol:    rol,
		Exp:    time.Now().Add(c.Duracion).Unix(),
	}
	rawPayload, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	encodedPayload := base64.RawURLEncoding.EncodeToString(rawPayload)
	mac := hmac.New(sha256.New, c.JWTClave)
	mac.Write([]byte(encodedPayload))
	encodedSig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return encodedPayload + "." + encodedSig, nil
}

func (c *UsuarioController) verificarToken(token string) (*UsuarioAuth, error) {
	partes := strings.Split(token, ".")
	if len(partes) != 2 {
		return nil, errors.New("formato de token inválido")
	}

	mac := hmac.New(sha256.New, c.JWTClave)
	mac.Write([]byte(partes[0]))
	firmaEsperada := mac.Sum(nil)

	firmaRecibida, err := base64.RawURLEncoding.DecodeString(partes[1])
	if err != nil || !hmac.Equal(firmaEsperada, firmaRecibida) {
		return nil, errors.New("firma de token inválida")
	}

	rawPayload, err := base64.RawURLEncoding.DecodeString(partes[0])
	if err != nil {
		return nil, errors.New("payload inválido")
	}

	var claims UsuarioAuth
	if err := json.Unmarshal(rawPayload, &claims); err != nil {
		return nil, errors.New("claims inválidos")
	}

	if time.Now().Unix() > claims.Exp {
		return nil, errors.New("token expirado")
	}

	return &claims, nil
}

func (c *UsuarioController) Autenticar(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			escribirJSON(w, http.StatusUnauthorized, map[string]string{"error": "token Bearer requerido"})
			return
		}

		tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		claims, err := c.verificarToken(tokenStr)
		if err != nil {
			escribirJSON(w, http.StatusUnauthorized, map[string]string{"error": fmt.Sprintf("no autorizado: %v", err)})
			return
		}

		ctx := context.WithValue(r.Context(), usuarioContextKey, claims)
		next(w, r.WithContext(ctx))
	}
}

func (c *UsuarioController) RequiereRol(rol string, next http.HandlerFunc) http.HandlerFunc {
	return c.Autenticar(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(usuarioContextKey).(*UsuarioAuth)
		if !ok || claims == nil || claims.Rol != rol {
			escribirJSON(w, http.StatusForbidden, map[string]string{"error": "se requiere rol " + rol})
			return
		}
		next(w, r)
	})
}

func (c *UsuarioController) Registrar(w http.ResponseWriter, r *http.Request) {
	var req registroRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}

	req.Nombre = strings.TrimSpace(req.Nombre)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if req.Nombre == "" || req.Email == "" || len(req.Password) < 6 {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "nombre, email y password (mínimo 6 caracteres) son obligatorios"})
		return
	}

	usuario, err := c.Usuarios.Crear(r.Context(), req.Nombre, req.Email, req.Password, "lector")
	if err != nil {
		if errors.Is(err, models.ErrEmailDuplicado) {
			escribirJSON(w, http.StatusConflict, map[string]string{"error": "el email ya esta registrado"})
			return
		}
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "no se pudo registrar el usuario"})
		return
	}

	token, err := c.firmarToken(usuario.ID, usuario.Rol)
	if err != nil {
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "no se pudo generar el token"})
		return
	}

	escribirJSON(w, http.StatusCreated, map[string]any{
		"token":   token,
		"usuario": usuario,
	})
}

func (c *UsuarioController) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" || req.Password == "" {
		escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "email y password obligatorios"})
		return
	}

	usuario, err := c.Usuarios.ObtenerPorEmail(r.Context(), req.Email)
	if err != nil {
		escribirJSON(w, http.StatusUnauthorized, map[string]string{"error": "credenciales inválidas"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(usuario.PasswordHash), []byte(req.Password)); err != nil {
		escribirJSON(w, http.StatusUnauthorized, map[string]string{"error": "credenciales inválidas"})
		return
	}

	token, err := c.firmarToken(usuario.ID, usuario.Rol)
	if err != nil {
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "no se pudo generar el token"})
		return
	}

	escribirJSON(w, http.StatusOK, map[string]any{
		"token":   token,
		"usuario": usuario,
	})
}

func (c *UsuarioController) Perfil(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(usuarioContextKey).(*UsuarioAuth)
	if !ok || claims == nil {
		escribirJSON(w, http.StatusUnauthorized, map[string]string{"error": "no autorizado"})
		return
	}

	usuario, err := c.Usuarios.ObtenerPorID(r.Context(), claims.UserID)
	if err != nil {
		escribirJSON(w, http.StatusNotFound, map[string]string{"error": "usuario no encontrado"})
		return
	}

	escribirJSON(w, http.StatusOK, usuario)
}

func (c *UsuarioController) Listar(w http.ResponseWriter, r *http.Request) {
	usuarios, err := c.Usuarios.Listar(r.Context())
	if err != nil {
		escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "no se pudieron obtener los usuarios"})
		return
	}

	escribirJSON(w, http.StatusOK, usuarios)
}

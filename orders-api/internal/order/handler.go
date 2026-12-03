// Rutas HTTP de pedidos.
package order

import (
	"encoding/json" // encoding/json: convierte JSON <-> structs de Go
	"errors"
	"log"
	"net/http" // net/http: rutas y respuestas HTTP
	"strconv"
)

// Handler usa la interfaz Repository: no sabe si detrás hay SQLite o DynamoDB
type Handler struct{ repo Repository }

func NewHandler(repo Repository) *Handler { return &Handler{repo: repo} }

// Register define las rutas de pedidos (método + ruta).
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /orders", h.list)                       // READ: listar pedidos
	mux.HandleFunc("POST /orders", h.create)                    // CREATE: crear pedido
	mux.HandleFunc("GET /orders/{id}", h.get)                   // READ: pedido por ID
	mux.HandleFunc("PATCH /orders/{id}/status", h.updateStatus) // UPDATE: cambiar estado
	mux.HandleFunc("DELETE /orders/{id}", h.delete)             // DELETE: eliminar pedido
}

// writeJSON responde con JSON y un código HTTP
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError responde con un mensaje de error
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// fail convierte un error en 404 o 500 según el caso.
func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	log.Printf("internal error: %v", err)
	writeError(w, http.StatusInternalServerError, "error interno")
}

// pathID lee el {id} de la URL y valida que sea un número
func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id inválido")
		return 0, false
	}
	return id, true
}

// decode lee el JSON del body (máx. 1 MB, sin campos desconocidos)
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return false
	}
	return true
}

func (h *Handler) list(w http.ResponseWriter, _ *http.Request) {
	orders, err := h.repo.List()
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	o, err := h.repo.Get(id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in CreateInput
	if !decode(w, r, &in) {
		return
	}
	if err := in.Validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	o, err := h.repo.Create(in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, o)
}

func (h *Handler) updateStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in StatusInput
	if !decode(w, r, &in) {
		return
	}
	if err := in.Validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	o, err := h.repo.UpdateStatus(id, in.Status)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.repo.Delete(id); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

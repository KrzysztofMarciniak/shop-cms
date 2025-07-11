package respond 

import (
	"net/http"
	"encoding/json"
)
func Respond(w http.ResponseWriter, status int, langCode string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"lang_code": langCode,
	})
}


func JSON(w http.ResponseWriter, status int, data map[string]string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func OK(w http.ResponseWriter, langCode string) {
	Respond(w, http.StatusOK, langCode)
}

func Created(w http.ResponseWriter, langCode string) {
	Respond(w, http.StatusCreated, langCode)
}

func BadRequest(w http.ResponseWriter, langCode string) {
	Respond(w, http.StatusBadRequest, langCode)
}

func Unauthorized(w http.ResponseWriter, langCode string) {
	Respond(w, http.StatusUnauthorized, langCode)
}

func Conflict(w http.ResponseWriter, langCode string) {
	Respond(w, http.StatusConflict, langCode)
}

func MethodNotAllowed(w http.ResponseWriter, langCode string) {
	Respond(w, http.StatusMethodNotAllowed, langCode)
}

func ServerError(w http.ResponseWriter, langCode string) {
	Respond(w, http.StatusInternalServerError, langCode)
}

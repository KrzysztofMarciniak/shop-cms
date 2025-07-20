package respond

import (
	"encoding/json"
	"net/http"
)

func respond(w http.ResponseWriter, status int, langCode ...string) {
	w.WriteHeader(status)
	if len(langCode) > 0 {
		json.NewEncoder(w).Encode(map[string]string{
			"lang_code": langCode[0],
		})
	}
}

func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func OK(w http.ResponseWriter, langCode ...string) {
	respond(w, http.StatusOK, langCode...)
}

func Created(w http.ResponseWriter, langCode ...string) {
	respond(w, http.StatusCreated, langCode...)
}

func BadRequest(w http.ResponseWriter, langCode ...string) {
	respond(w, http.StatusBadRequest, langCode...)
}

func InvalidAfterParam(w http.ResponseWriter) {
	BadRequest(w, "Generic_Error_InvalidAfterParam")
}

func Unauthorized(w http.ResponseWriter, langCode ...string) {
	respond(w, http.StatusUnauthorized, langCode...)
}

func UnauthorizedWithText(w http.ResponseWriter) {
	Unauthorized(w, "Generic_Error_Unauthorized")
}

func Conflict(w http.ResponseWriter, langCode ...string) {
	respond(w, http.StatusConflict, langCode...)
}

func MethodNotAllowed(w http.ResponseWriter, langCode ...string) {
	respond(w, http.StatusMethodNotAllowed, langCode...)
}

func MethodNotAllowedWithText(w http.ResponseWriter) {
	MethodNotAllowed(w, "Generic_MethodNotAllowed")
}

func ServerError(w http.ResponseWriter, langCode ...string) {
	respond(w, http.StatusInternalServerError, langCode...)
}

func ServerErrorWithText(w http.ResponseWriter) {
	ServerError(w, "Generic_Error_Server")
}

func Debug(w http.ResponseWriter) {
	ServerError(w, "DEBUG HIT.")
}

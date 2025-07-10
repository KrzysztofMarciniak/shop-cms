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

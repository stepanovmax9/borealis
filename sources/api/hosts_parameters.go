package api

import (
	"borealis/toolkit"
	"errors"
	"net/http"
)

func saveHostsParametersHandler(o *toolkit.Orchestrator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := o.SaveHostsParameters()
		if err != nil {
			var coreErr *toolkit.CoreError
			if errors.As(err, &coreErr) {
				sendJSON(w, http.StatusInternalServerError, response{Message: coreErr.Message, Details: coreErr.Error()})
				return
			}
			sendJSON(w, http.StatusInternalServerError, response{Message: "непредвиденное поведение ядра", Details: err.Error()})
			return
		}

		sendJSON(w, http.StatusOK, response{Message: "параметры хостов успешно сохранены"})
	}
}

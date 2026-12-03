package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"borealis/toolkit"
)

func executeOnClusterHostsHandler(o *toolkit.Orchestrator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clusterName := r.PathValue("clusterName")

		var requestData struct {
			HostNames []string `json:"host_names"`
			toolkit.ExecutionOptions
		}

		decoder := json.NewDecoder(r.Body)

		err := decoder.Decode(&requestData)
		if err != nil {
			sendJSON(w, http.StatusBadRequest, response{Message: invalidBody})
			return
		}

		if clusterName == "" || requestData.HostNames == nil {
			sendJSON(w, http.StatusBadRequest, response{Message: missingData})
			return
		}

		if !o.ClusterExists(clusterName) {
			sendJSON(w, http.StatusNotFound, response{Message: clusterNotFound})
			return
		}

		for _, hostName := range requestData.HostNames {
			if !o.HostExists(clusterName, hostName) {
				sendJSON(w, http.StatusNotFound, response{Message: fmt.Sprintf(hostNotFound, hostName)})
				return
			}

			if !o.HostConnected(clusterName, hostName) {
				sendJSON(w, http.StatusConflict, response{Message: fmt.Sprintf("хост %s не имеет подключенного клиента", hostName)})
				return
			}
		}

		options := requestData.ExecutionOptions

		if options.Command == "" || options.Mode == "" {
			sendJSON(w, http.StatusBadRequest, response{Message: missingData})
			return
		}

		if options.Mode != "launch" && options.Mode != "wait" && options.Mode != "output" {
			sendJSON(w, http.StatusBadRequest, response{Message: incorrectExecutionMode})
			return
		}

		results := o.ExecuteOnClusterHosts(clusterName, requestData.HostNames, options)

		streamNDJSON(w, results)
	}
}

func executeOnHostHandler(o *toolkit.Orchestrator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clusterName := r.PathValue("clusterName")
		hostName := r.PathValue("hostName")

		if clusterName == "" || hostName == "" {
			sendJSON(w, http.StatusBadRequest, response{Message: missingData})
			return
		}

		if !o.ClusterExists(clusterName) {
			sendJSON(w, http.StatusNotFound, response{Message: clusterNotFound})
			return
		}

		if !o.HostExists(clusterName, hostName) {
			sendJSON(w, http.StatusNotFound, response{Message: hostNotFoundWithoutName})
			return
		}

		if !o.HostConnected(clusterName, hostName) {
			sendJSON(w, http.StatusConflict, response{Message: hostNotConnectedWithoutName})
			return
		}

		var options toolkit.ExecutionOptions

		decoder := json.NewDecoder(r.Body)

		err := decoder.Decode(&options)
		if err != nil {
			sendJSON(w, http.StatusBadRequest, response{Message: invalidBody})
			return
		}

		if options.Command == "" || options.Mode == "" {
			sendJSON(w, http.StatusBadRequest, response{Message: missingData})
			return
		}

		if options.Mode != "launch" && options.Mode != "wait" && options.Mode != "output" {
			sendJSON(w, http.StatusBadRequest, response{Message: incorrectExecutionMode})
			return
		}

		result := o.ExecuteOnHost(clusterName, hostName, options)

		sendJSON(w, http.StatusOK, result)
	}
}

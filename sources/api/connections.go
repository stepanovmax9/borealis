package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"borealis/toolkit"
)

func connectClusterHostsHandler(o *toolkit.Orchestrator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clusterName := r.PathValue("clusterName")

		var requestData struct {
			HostNames []string `json:"host_names"`
			toolkit.ConnectionOptions
		}

		decoder := json.NewDecoder(r.Body)

		err := decoder.Decode(&requestData)
		if err != nil {
			sendJSON(w, http.StatusBadRequest, response{Message: invalidBody})
			return
		}

		options := requestData.ConnectionOptions

		if clusterName == "" {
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

			if o.HostConnected(clusterName, hostName) {
				sendJSON(w, http.StatusConflict, response{Message: fmt.Sprintf("хост %s уже подключен", hostName)})
				return
			}
		}

		if requestData.KeyType == "" || requestData.SecurityPolicy == "" {
			sendJSON(w, http.StatusBadRequest, response{Message: missingData})
			return
		}

		if requestData.KeyType != "insecure" && requestData.KeyType != "passphrase" && requestData.KeyType != "agent" {
			sendJSON(w, http.StatusBadRequest, response{Message: incorrectKeyType})
			return
		}

		if options.SecurityPolicy != "insecure" && options.SecurityPolicy != "known_hosts" {
			sendJSON(w, http.StatusBadRequest, response{Message: incorrectSecurityPolicy})
			return
		}

		if options.KeyType == "passphrase" && options.Passphrase == "" {
			sendJSON(w, http.StatusBadRequest, response{Message: missingData})
			return
		}

		results := o.ConnectClusterHosts(clusterName, requestData.HostNames, options)

		streamNDJSON(w, results)
	}
}

func connectHostHandler(o *toolkit.Orchestrator) http.HandlerFunc {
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

		if o.HostConnected(clusterName, hostName) {
			sendJSON(w, http.StatusConflict, response{Message: "указанный хост уже подключен"})
			return
		}

		var options toolkit.ConnectionOptions

		decoder := json.NewDecoder(r.Body)

		err := decoder.Decode(&options)
		if err != nil {
			sendJSON(w, http.StatusBadRequest, response{Message: invalidBody})
			return
		}

		if options.KeyType == "" || options.SecurityPolicy == "" {
			sendJSON(w, http.StatusBadRequest, response{Message: missingData})
			return
		}

		if options.KeyType != "insecure" && options.KeyType != "passphrase" && options.KeyType != "agent" {
			sendJSON(w, http.StatusBadRequest, response{Message: incorrectKeyType})
			return
		}

		if options.SecurityPolicy != "insecure" && options.SecurityPolicy != "known_hosts" {
			sendJSON(w, http.StatusBadRequest, response{Message: incorrectSecurityPolicy})
			return
		}

		if options.KeyType == "passphrase" && options.Passphrase == "" {
			sendJSON(w, http.StatusBadRequest, response{Message: missingData})
			return
		}

		result := o.ConnectHost(clusterName, hostName, options)

		sendJSON(w, http.StatusOK, result)
	}
}

func disconnectClusterHostsHandler(o *toolkit.Orchestrator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clusterName := r.PathValue("clusterName")

		var requestData struct {
			HostNames []string `json:"host_names"`
		}

		decoder := json.NewDecoder(r.Body)

		err := decoder.Decode(&requestData)
		if err != nil {
			sendJSON(w, http.StatusBadRequest, response{Message: invalidBody})
			return
		}

		if clusterName == "" {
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
				sendJSON(w, http.StatusConflict, response{Message: fmt.Sprintf(hostNotConnected, hostName)})
				return
			}
		}

		results := o.DisconnectClusterHosts(clusterName, requestData.HostNames)

		streamNDJSON(w, results)
	}
}

func disconnectHostHandler(o *toolkit.Orchestrator) http.HandlerFunc {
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

		result := o.DisconnectHost(clusterName, hostName)

		sendJSON(w, http.StatusOK, result)
	}
}

func forceDisconnectClusterHostsHandler(o *toolkit.Orchestrator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clusterName := r.PathValue("clusterName")

		var requestData struct {
			HostNames []string `json:"host_names"`
		}

		decoder := json.NewDecoder(r.Body)

		err := decoder.Decode(&requestData)
		if err != nil {
			sendJSON(w, http.StatusBadRequest, response{Message: invalidBody})
			return
		}

		if clusterName == "" {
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
				sendJSON(w, http.StatusConflict, response{Message: fmt.Sprintf(hostNotConnected, hostName)})
				return
			}
		}

		results := o.ForceDisconnectClusterHosts(clusterName, requestData.HostNames)

		streamNDJSON(w, results)
	}
}

func forceDisconnectHostHandler(o *toolkit.Orchestrator) http.HandlerFunc {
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

		result := o.ForceDisconnectHostClient(clusterName, hostName)

		sendJSON(w, http.StatusOK, result)
	}
}

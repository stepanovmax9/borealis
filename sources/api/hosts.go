package api

import (
	"encoding/json"
	"net/http"

	"borealis/toolkit"
)

func getHostDataHandler(o *toolkit.Orchestrator) http.HandlerFunc {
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

		sendJSON(w, http.StatusOK, o.GetHostData(clusterName, hostName))
	}
}

func getClusterHostsHandler(o *toolkit.Orchestrator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clusterName := r.PathValue("clusterName")
		if clusterName == "" {
			sendJSON(w, http.StatusBadRequest, response{Message: missingData})
			return
		}

		if !o.ClusterExists(clusterName) {
			sendJSON(w, http.StatusNotFound, response{Message: clusterNotFound})
			return
		}

		sendJSON(w, http.StatusOK, o.GetClusterHosts(clusterName))
	}
}

func createHostHandler(o *toolkit.Orchestrator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clusterName := r.PathValue("clusterName")

		var requestData struct {
			HostName string `json:"host_name"`
			Address  string `json:"address"`
			User     string `json:"user"`
			Key      string `json:"key"`
		}

		decoder := json.NewDecoder(r.Body)

		err := decoder.Decode(&requestData)
		if err != nil {
			sendJSON(w, http.StatusBadRequest, response{Message: invalidBody})
			return
		}

		if clusterName == "" || requestData.HostName == "" || requestData.Address == "" || requestData.User == "" || requestData.Key == "" {
			sendJSON(w, http.StatusBadRequest, response{Message: missingData})
			return
		}

		if !o.ClusterExists(clusterName) {
			sendJSON(w, http.StatusNotFound, response{Message: clusterNotFound})
			return
		}

		if o.HostExists(clusterName, requestData.HostName) {
			sendJSON(w, http.StatusConflict, response{Message: "хост с указанным именем уже присутствует в кластере"})
			return
		}

		o.CreateHost(clusterName, requestData.HostName, requestData.Address, requestData.User, requestData.Key)

		sendJSON(w, http.StatusCreated, response{Message: "хост успешно создан"})
	}
}

func deleteHostHandler(o *toolkit.Orchestrator) http.HandlerFunc {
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
			sendJSON(w, http.StatusConflict, response{Message: "клиент указанного хоста подключен"})
			return
		}

		o.DeleteHost(clusterName, hostName)

		sendJSON(w, http.StatusOK, response{Message: "хост успешно удален"})
	}
}

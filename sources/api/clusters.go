package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"borealis/toolkit"
)

func getClustersHandler(o *toolkit.Orchestrator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sendJSON(w, http.StatusOK, o.GetClusters())
	}
}

func getClusterDataHandler(o *toolkit.Orchestrator) http.HandlerFunc {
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

		sendJSON(w, http.StatusOK, o.GetClusterData(clusterName))
	}
}

func createClusterHandler(o *toolkit.Orchestrator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var requestData struct {
			ClusterName string `json:"cluster_name"`
		}

		decoder := json.NewDecoder(r.Body)

		err := decoder.Decode(&requestData)
		if err != nil {
			sendJSON(w, http.StatusBadRequest, response{Message: invalidBody})
			return
		}

		if requestData.ClusterName == "" {
			sendJSON(w, http.StatusBadRequest, response{Message: missingData})
			return
		}

		if o.ClusterExists(requestData.ClusterName) {
			sendJSON(w, http.StatusConflict, response{Message: "кластер с указанным именем уже существует"})
			return
		}

		o.CreateCluster(requestData.ClusterName)

		sendJSON(w, http.StatusCreated, response{Message: "кластер успешно создан"})
	}
}

func deleteClusterHandler(o *toolkit.Orchestrator) http.HandlerFunc {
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

		for _, hostName := range o.GetClusterHosts(clusterName) {
			if o.HostConnected(clusterName, hostName) {
				sendJSON(w, http.StatusConflict, response{Message: fmt.Sprintf("клиент хоста %s подключен", hostName)})
				return
			}
		}

		o.DeleteCluster(clusterName)

		sendJSON(w, http.StatusOK, response{Message: "кластер успешно удален"})
	}
}

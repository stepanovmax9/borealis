package api

import (
	"net/http"

	"borealis/toolkit"
)

func CreateRouter(o *toolkit.Orchestrator) *http.ServeMux {
	r := http.NewServeMux()

	r.HandleFunc("GET /clusters", getClustersHandler(o))
	r.HandleFunc("POST /clusters", createClusterHandler(o))

	r.HandleFunc("GET /clusters/{clusterName}", getClusterDataHandler(o))
	r.HandleFunc("DELETE /clusters/{clusterName}", deleteClusterHandler(o))

	r.HandleFunc("POST /clusters/{clusterName}/connect", connectClusterHostsHandler(o))
	r.HandleFunc("POST /clusters/{clusterName}/disconnect", disconnectClusterHostsHandler(o))
	r.HandleFunc("POST /clusters/{clusterName}/force_disconnect", forceDisconnectClusterHostsHandler(o))
	r.HandleFunc("POST /clusters/{clusterName}/execute", executeOnClusterHostsHandler(o))

	r.HandleFunc("GET /clusters/{clusterName}/hosts", getClusterHostsHandler(o))
	r.HandleFunc("POST /clusters/{clusterName}/hosts", createHostHandler(o))

	r.HandleFunc("GET /clusters/{clusterName}/hosts/{hostName}", getHostDataHandler(o))
	r.HandleFunc("DELETE /clusters/{clusterName}/hosts/{hostName}", deleteHostHandler(o))

	r.HandleFunc("POST /clusters/{clusterName}/hosts/{hostName}/connect", connectHostHandler(o))
	r.HandleFunc("POST /clusters/{clusterName}/hosts/{hostName}/disconnect", disconnectHostHandler(o))
	r.HandleFunc("POST /clusters/{clusterName}/hosts/{hostName}/force_disconnect", forceDisconnectHostHandler(o))
	r.HandleFunc("POST /clusters/{clusterName}/hosts/{hostName}/execute", executeOnHostHandler(o))

	r.HandleFunc("POST /save_hosts_parameters", saveHostsParametersHandler(o))

	return r
}

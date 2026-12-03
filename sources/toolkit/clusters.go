package toolkit

func (o *Orchestrator) ClusterExists(clusterName string) bool {
	o.hostsMutex.RLock()
	defer o.hostsMutex.RUnlock()

	_, ok := o.hosts[clusterName]

	return ok && o.hosts[clusterName] != nil
}

func (o *Orchestrator) GetClusters() []string {
	o.hostsMutex.RLock()
	defer o.hostsMutex.RUnlock()

	data := make([]string, 0, len(o.hosts))
	for clusterName := range o.hosts {
		data = append(data, clusterName)
	}

	return data
}

func (o *Orchestrator) GetClusterHosts(clusterName string) []string {
	o.hostsMutex.RLock()
	defer o.hostsMutex.RUnlock()

	data := make([]string, 0, len(o.hosts[clusterName]))
	for hostName := range o.hosts[clusterName] {
		data = append(data, hostName)
	}

	return data
}

func (o *Orchestrator) GetClusterData(clusterName string) map[string]HostData {
	o.hostsMutex.RLock()
	defer o.hostsMutex.RUnlock()

	data := make(map[string]HostData)

	for hostName := range o.hosts[clusterName] {
		data[hostName] = o.GetHostData(clusterName, hostName)
	}

	return data
}

func (o *Orchestrator) CreateCluster(clusterName string) {
	o.hostsMutex.Lock()
	defer o.hostsMutex.Unlock()

	o.hosts[clusterName] = make(map[string]*host)
}

func (o *Orchestrator) DeleteCluster(clusterName string) {
	o.hostsMutex.Lock()
	defer o.hostsMutex.Unlock()

	delete(o.hosts, clusterName)
}

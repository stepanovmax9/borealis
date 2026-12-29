package toolkit

type HostData struct {
	Address   string `json:"address"`
	User      string `json:"user"`
	Key       string `json:"key"`
	Connected bool   `json:"connected"`
}

func (o *Orchestrator) HostExists(clusterName string, hostName string) bool {
	o.hostsMutex.RLock()
	defer o.hostsMutex.RUnlock()

	_, ok := o.hosts[clusterName][hostName]

	return ok && o.hosts[clusterName][hostName] != nil
}

func (o *Orchestrator) GetHostData(clusterName string, hostName string) HostData {
	o.hostsMutex.RLock()
	defer o.hostsMutex.RUnlock()

	data := o.getHostData(clusterName, hostName)

	return data
}

func (o *Orchestrator) getHostData(clusterName string, hostName string) HostData {
	data := HostData{
		Address:   o.hosts[clusterName][hostName].Address,
		User:      o.hosts[clusterName][hostName].User,
		Key:       o.hosts[clusterName][hostName].Key,
		Connected: o.hosts[clusterName][hostName].client != nil,
	}

	return data
}

func (o *Orchestrator) CreateHost(clusterName string, hostName string, address string, user string, key string) {
	o.hostsMutex.Lock()
	defer o.hostsMutex.Unlock()

	o.hosts[clusterName][hostName] = &host{
		Address: address,
		User:    user,
		Key:     key,
	}
}

func (o *Orchestrator) DeleteHost(clusterName string, hostName string) {
	o.hostsMutex.Lock()
	defer o.hostsMutex.Unlock()

	delete(o.hosts[clusterName], hostName)
}

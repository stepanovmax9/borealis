package toolkit

import (
	"sync"
)

type ExecutionOptions struct {
	Command string `json:"command"`
	Mode    string `json:"mode"`
}

type ExecutionResult struct {
	ClusterName string `json:"cluster_name,omitempty"`
	HostName    string `json:"host_name,omitempty"`
	Code        int    `json:"code"`
	Message     string `json:"message"`
	Details     string `json:"details,omitempty"`
	Output      string `json:"output,omitempty"`
}

func (o *Orchestrator) ExecuteOnClusterHosts(clusterName string, hostNames []string, options ExecutionOptions) <-chan ExecutionResult {
	o.hostsMutex.RLock()

	results := make(chan ExecutionResult, len(hostNames))
	var wg sync.WaitGroup

	for _, hostName := range hostNames {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			results <- o.execute(clusterName, name, options)
		}(hostName)
	}

	go func() {
		wg.Wait()
		close(results)

		o.hostsMutex.RUnlock()
	}()

	return results
}

func (o *Orchestrator) ExecuteOnHost(clusterName string, hostName string, options ExecutionOptions) ExecutionResult {
	o.hostsMutex.RLock()
	defer o.hostsMutex.RUnlock()

	result := o.execute(clusterName, hostName, options)
	result.ClusterName = ""
	result.HostName = ""

	return result
}

func (o *Orchestrator) execute(clusterName string, hostName string, options ExecutionOptions) ExecutionResult {
	client := o.hosts[clusterName][hostName].client

	session, err := client.NewSession()
	if err != nil {
		return ExecutionResult{
			ClusterName: clusterName,
			HostName:    hostName,
			Code:        500,
			Message:     "не удалось начать выполнение команды",
			Details:     err.Error(),
		}
	}

	switch options.Mode {
	case "output":
		defer session.Close()

		output, err := session.CombinedOutput(options.Command)
		if err != nil {
			return ExecutionResult{
				ClusterName: clusterName,
				HostName:    hostName,
				Code:        500,
				Message:     "команда завершилась с ошибкой",
				Details:     err.Error(),
				Output:      string(output),
			}
		}

		return ExecutionResult{
			ClusterName: clusterName,
			HostName:    hostName,
			Code:        200,
			Message:     "команда успешно выполнена",
			Output:      string(output),
		}
	case "launch":
		err := session.Start(options.Command)
		if err != nil {
			return ExecutionResult{
				ClusterName: clusterName,
				HostName:    hostName,
				Code:        500,
				Message:     "не удалось начать выполнение команды",
				Details:     err.Error(),
			}
		}

		go func() {
			session.Wait()
			session.Close()
		}()

		return ExecutionResult{
			ClusterName: clusterName,
			HostName:    hostName,
			Code:        200,
			Message:     "команда успешно запущена",
		}
	case "wait":
		defer session.Close()

		err := session.Run(options.Command)
		if err != nil {
			return ExecutionResult{
				ClusterName: clusterName,
				HostName:    hostName,
				Code:        500,
				Message:     "команда завершилась с ошибкой",
				Details:     err.Error(),
			}
		}

		return ExecutionResult{
			ClusterName: clusterName,
			HostName:    hostName,
			Code:        200,
			Message:     "команда успешно выполнена",
		}
	}
	return ExecutionResult{
		ClusterName: clusterName,
		HostName:    hostName,
		Code:        500,
		Message:     "непредвиденное поведение ядра",
	}
}

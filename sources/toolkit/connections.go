package toolkit

import (
	"bytes"
	"errors"
	"net"
	"os"
	"sync"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/crypto/ssh/knownhosts"
)

type ConnectionOptions struct {
	KeyType        string `json:"key_type"`
	SecurityPolicy string `json:"security_policy"`
	Passphrase     string `json:"passphrase,omitempty"`
}

type ConnectionResult struct {
	ClusterName string `json:"cluster_name,omitempty"`
	HostName    string `json:"host_name,omitempty"`
	Code        int    `json:"code"`
	Message     string `json:"message"`
	Details     string `json:"details,omitempty"`
}

func (o *Orchestrator) HostConnected(clusterName string, hostName string) bool {
	o.hostsMutex.RLock()
	defer o.hostsMutex.RUnlock()

	return o.hosts[clusterName][hostName].client != nil
}

func (o *Orchestrator) ConnectClusterHosts(clusterName string, hostNames []string, options ConnectionOptions) <-chan ConnectionResult {
	results := make(chan ConnectionResult, len(hostNames))
	var wg sync.WaitGroup

	for _, hostName := range hostNames {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			results <- o.connect(clusterName, name, options)
		}(hostName)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

func (o *Orchestrator) ConnectHost(clusterName string, hostName string, options ConnectionOptions) ConnectionResult {
	result := o.connect(clusterName, hostName, options)
	result.ClusterName = ""
	result.HostName = ""
	return result
}

func (o *Orchestrator) connect(clusterName string, hostName string, options ConnectionOptions) ConnectionResult {
	o.hostsMutex.RLock()
	address := o.hosts[clusterName][hostName].Address
	user := o.hosts[clusterName][hostName].User
	key := o.hosts[clusterName][hostName].Key
	o.hostsMutex.RUnlock()

	var signer ssh.Signer
	var err error

	switch options.KeyType {
	case "insecure":
		signer, err = getSignerInsecure(key)
	case "passphrase":
		signer, err = getSignerPassphrase(key, options.Passphrase)
	case "agent":
		signer, err = getSignerAgent(key)
	}

	if err != nil {
		var coreErr *CoreError
		if errors.As(err, &coreErr) {
			return ConnectionResult{
				ClusterName: clusterName,
				HostName:    hostName,
				Code:        500,
				Message:     coreErr.Message,
				Details:     coreErr.Error(),
			}
		} else {
			return ConnectionResult{
				ClusterName: clusterName,
				HostName:    hostName,
				Code:        500,
				Message:     "непредвиденное поведение ядра",
				Details:     err.Error(),
			}
		}
	}

	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
	}

	switch options.SecurityPolicy {
	case "insecure":
		config.HostKeyCallback = ssh.InsecureIgnoreHostKey()

	case "known_hosts":
		callback, err := knownhosts.New(o.Config.Security.KnownHostsPath)
		if err != nil {
			return ConnectionResult{
				ClusterName: clusterName,
				HostName:    hostName,
				Code:        500,
				Message:     "не удалось считать файл known_hosts",
				Details:     err.Error(),
			}
		}

		config.HostKeyCallback = callback
	}

	client, err := ssh.Dial("tcp", address, config)
	if err != nil {
		return ConnectionResult{
			ClusterName: clusterName,
			HostName:    hostName,
			Code:        500,
			Message:     "не удалось установить соединение с указанным хостом",
			Details:     err.Error(),
		}
	}

	o.hostsMutex.Lock()
	defer o.hostsMutex.Unlock()

	o.hosts[clusterName][hostName].client = client

	return ConnectionResult{
		ClusterName: clusterName,
		HostName:    hostName,
		Code:        200,
		Message:     "указанный хост успешно подключен",
	}
}

func (o *Orchestrator) DisconnectClusterHosts(clusterName string, hostNames []string) <-chan ConnectionResult {
	results := make(chan ConnectionResult, len(hostNames))
	var wg sync.WaitGroup

	for _, hostName := range hostNames {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			results <- o.disconnect(clusterName, name)
		}(hostName)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

func (o *Orchestrator) DisconnectHost(clusterName string, hostName string) ConnectionResult {
	result := o.disconnect(clusterName, hostName)

	result.ClusterName = ""
	result.HostName = ""

	return result
}

func (o *Orchestrator) disconnect(clusterName string, hostName string) ConnectionResult {
	o.hostsMutex.Lock()
	defer o.hostsMutex.Unlock()

	err := o.hosts[clusterName][hostName].client.Close()
	if err != nil {
		return ConnectionResult{
			ClusterName: clusterName,
			HostName:    hostName,
			Code:        500,
			Message:     "не удалось отключить указанный хост",
			Details:     err.Error(),
		}
	}

	o.hosts[clusterName][hostName].client = nil

	return ConnectionResult{
		ClusterName: clusterName,
		HostName:    hostName,
		Code:        200,
		Message:     "указанный хост успешно отключен",
	}
}

func (o *Orchestrator) ForceDisconnectClusterHosts(clusterName string, hostNames []string) <-chan ConnectionResult {
	results := make(chan ConnectionResult, len(hostNames))
	var wg sync.WaitGroup

	for _, hostName := range hostNames {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			results <- o.forceDisconnect(clusterName, name)
		}(hostName)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

func (o *Orchestrator) ForceDisconnectHostClient(clusterName string, hostName string) ConnectionResult {
	result := o.forceDisconnect(clusterName, hostName)

	result.ClusterName = ""
	result.HostName = ""

	return result
}

func (o *Orchestrator) forceDisconnect(clusterName string, hostName string) ConnectionResult {
	o.hostsMutex.Lock()
	defer o.hostsMutex.Unlock()

	o.hosts[clusterName][hostName].client = nil

	return ConnectionResult{
		ClusterName: clusterName,
		HostName:    hostName,
		Code:        200,
		Message:     "указанный хост успешно отключен принудительно",
	}
}

func getSignerInsecure(path string) (ssh.Signer, error) {
	keyBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, &CoreError{
			Message: "не удалось считать файл ключа",
			Err:     err,
		}
	}

	signer, err := ssh.ParsePrivateKey(keyBytes)
	if err != nil {
		return nil, &CoreError{
			Message: "не удалось обработать содержимое файла ключа",
			Err:     err,
		}
	}

	return signer, nil
}

func getSignerPassphrase(path string, passphrase string) (ssh.Signer, error) {
	keyBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, &CoreError{
			Message: "не удалось считать файл ключа",
			Err:     err,
		}
	}

	signer, err := ssh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(passphrase))
	if err != nil {
		return nil, &CoreError{
			Message: "не удалось обработать содержимое файла ключа",
			Err:     err,
		}
	}

	return signer, nil
}

func getSignerAgent(path string) (ssh.Signer, error) {
	socket := os.Getenv("SSH_AUTH_SOCK")
	if socket == "" {
		return nil, &CoreError{
			Message: "не удалось получить расположение сокета SSH-Agent",
			Err:     errors.New("переменная SSH_AUTH_SOCK не установлена"),
		}
	}

	connection, err := net.Dial("unix", socket)
	if err != nil {
		return nil, &CoreError{
			Message: "не удалось подключиться к сокету SSH-Agent",
			Err:     err,
		}
	}
	defer connection.Close()

	client := agent.NewClient(connection)

	keysData, err := client.List()
	if err != nil {
		return nil, &CoreError{
			Message: "не удалось получить данные ключей из SSH-Agent",
			Err:     err,
		}
	}

	var targetKey *agent.Key
	for _, key := range keysData {
		if key.Comment == path {
			targetKey = key
		}
	}

	if targetKey == nil {
		return nil, &CoreError{
			Message: "не удалось найти данные указанного ключ в SSH-Agent",
			Err:     errors.New("в SSH-Agent не найдена запись о ключе с таким путем"),
		}
	}

	signers, err := client.Signers()
	if err != nil {
		return nil, &CoreError{
			Message: "не удалось получить ключи из SSH-Agent",
			Err:     err,
		}
	}

	var targetSigner ssh.Signer
	for _, signer := range signers {
		if bytes.Equal(signer.PublicKey().Marshal(), targetKey.Blob) {
			targetSigner = signer
		}
	}

	if targetSigner == nil {
		return nil, &CoreError{
			Message: "не удалось найти указанный ключ в SSH-Agent",
			Err:     errors.New("в SSH-Agent не найден ключ с таким путем"),
		}
	}

	return targetSigner, nil
}

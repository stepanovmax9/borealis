package toolkit

import (
	"encoding/json"
	"os"
)

type SocketConfig struct {
	Path string `json:"path"`
}

type HostsParametersConfig struct {
	Path string `json:"path"`
}

type SecurityConfig struct {
	KnownHostsPath string `json:"known_hosts_path"`
}

type OrchestratorConfig struct {
	Socket          SocketConfig          `json:"socket"`
	HostsParameters HostsParametersConfig `json:"hosts_parameters"`
	Security        SecurityConfig        `json:"security"`
}

func (o *Orchestrator) LoadConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return &CoreError{
			Message: "не удалось считать файл конфигурации ядра",
			Err:     err,
		}
	}

	err = json.Unmarshal(data, &o.Config)
	if err != nil {
		return &CoreError{
			Message: "не удалось обработать содержимое файла конфигурации ядра",
			Err:     err,
		}
	}

	return nil
}

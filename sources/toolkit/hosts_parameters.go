package toolkit

import (
	"encoding/json"
	"os"
)

func (o *Orchestrator) LoadHostsParameters() error {
	o.hostsMutex.Lock()
	defer o.hostsMutex.Unlock()

	data, err := os.ReadFile(o.Config.HostsParameters.Path)
	if err != nil {
		return &CoreError{
			Message: "не удалось считать файл параметров хостов",
			Err:     err,
		}
	}

	err = json.Unmarshal(data, &o.hosts)
	if err != nil {
		return &CoreError{
			Message: "не удалось обработать содержимое файла параметров хостов",
			Err:     err,
		}
	}

	return nil
}

func (o *Orchestrator) SaveHostsParameters() error {
	o.hostsMutex.RLock()
	defer o.hostsMutex.RUnlock()

	data, err := json.MarshalIndent(o.hosts, "", "  ")
	if err != nil {
		return &CoreError{
			Message: "не удалось обработать текущие параметры хостов",
			Err:     err,
		}
	}

	err = os.WriteFile(o.Config.HostsParameters.Path, data, 0644)
	if err != nil {
		return &CoreError{
			Message: "не удалось записать изменения в файл параметров хостов",
			Err:     err,
		}
	}

	return nil
}

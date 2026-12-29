package toolkit

import (
	"sync"

	"golang.org/x/crypto/ssh"
)

type host struct {
	Address string `json:"address"`
	User    string `json:"user"`
	Key     string `json:"key"`
	client  *ssh.Client
}

type Orchestrator struct {
	Config OrchestratorConfig

	hosts map[string](map[string]*host)

	hostsMutex sync.RWMutex
}

func CreateOrchestrator() *Orchestrator {
	return &Orchestrator{
		hosts: make(map[string]map[string]*host),
	}
}

package temporal

import (
	"fmt"
	"os"
	"os/user"

	"github.com/kfurfles/hfa/config"
	"go.temporal.io/sdk/client"
)

// NewClient creates a new Temporal client using the provided configuration
func NewClient(cfg config.TemporalClientConfig) (client.Client, error) {
	options := client.Options{
		HostPort:  cfg.Address,
		Namespace: cfg.Namespace,
		Identity:  clientIdentity(),
	}

	// Create Temporal client
	tClient, err := client.Dial(options)
	if err != nil {
		return nil, fmt.Errorf("failed to create Temporal client: %w", err)
	}

	return tClient, nil
}

// clientIdentity generates a unique identity for the client
func clientIdentity() string {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown-host"
	}
	username := "unknown-user"
	if u, err := user.Current(); err == nil {
		username = u.Username
	}
	return "homefinder-ai" + username + "@" + hostname
}

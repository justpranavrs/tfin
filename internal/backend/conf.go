package backend

import (
	"fmt"

	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// SetSSLKeylogFile sets the TLS key log file preference in sharkd.
func SetSSLKeylogFile(client *sharkd.SharkdClient, path string) error {
	if client == nil {
		return fmt.Errorf("set tls keylog file: sharkd client is not running")
	}
	if _, err := client.SetConf(sharkd.SetConfParams{
		Name:  "tls.keylog_file",
		Value: path,
	}); err != nil {
		return fmt.Errorf("set tls keylog file: %w", err)
	}
	return nil
}

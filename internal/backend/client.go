package backend

import (
	"context"

	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// NewClient starts a sharkd session.
func NewClient(ctx context.Context) (*sharkd.SharkdClient, error) {
	return sharkd.NewSharkdClient(ctx)
}

// Close ends the sharkd session.
func Close(client *sharkd.SharkdClient) error {
	if client == nil {
		return nil
	}
	return client.Close()
}

// Load loads the packet trace file at filename into sharkd.
func Load(client *sharkd.SharkdClient, filename string) error {
	_, err := client.Load(filename)
	return err
}

// Status gets basic information about the loaded file.
func Status(client *sharkd.SharkdClient) (*sharkd.StatusResponse, error) {
	return client.Status()
}

// Info gets format and statistics information types available to sharkd
// clients.
func Info(client *sharkd.SharkdClient) (*sharkd.InfoResponse, error) {
	return client.Info()
}

// Check checks the validity of a filter expression.
func Check(client *sharkd.SharkdClient, filter string) error {
	_, err := client.Check(sharkd.CheckParams{Filter: filter})
	return err
}

// Complete fetches the fields matching a partial or complete field reference.
func Complete(client *sharkd.SharkdClient, field string) ([]sharkd.CompleteField, error) {
	response, err := client.Complete(sharkd.CompleteParams{Field: field})
	if err != nil {
		return nil, err
	}
	return response.Result.Field, nil
}

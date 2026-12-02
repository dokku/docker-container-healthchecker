package appjson

import (
	"context"
	"testing"

	container_types "github.com/moby/moby/api/types/container"
)

func TestHealthcheck_listeningCheckUsesNetstatRunner(t *testing.T) {
	container := container_types.InspectResponse{
		ID:    "abc123",
		State: &container_types.State{Running: true, Pid: 4321},
	}

	tests := []struct {
		name    string
		result  NetstatResult
		wantErr bool
	}{
		{
			name: "process listening on the expected port",
			result: NetstatResult{
				Stdout: "tcp        0      0 0.0.0.0:5000            0.0.0.0:*               LISTEN      1/python\n",
			},
			wantErr: false,
		},
		{
			name: "process listening on another port",
			result: NetstatResult{
				Stdout: "tcp        0      0 0.0.0.0:5001            0.0.0.0:*               LISTEN      1/python\n",
			},
			wantErr: true,
		},
		{
			name: "netstat missing in the namespace",
			result: NetstatResult{
				Stderr:   "nsenter: failed to execute netstat: No such file or directory",
				ExitCode: 1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calledWith string
			runner := func(ctx context.Context, c container_types.InspectResponse) (NetstatResult, error) {
				calledWith = c.ID
				return tt.result, nil
			}

			h := Healthcheck{Port: 5000}
			err := h.listeningCheck(container, runner)
			if (err != nil) != tt.wantErr {
				t.Errorf("Healthcheck.listeningCheck() error = %v, wantErr %v", err, tt.wantErr)
			}

			if calledWith != "abc123" {
				t.Errorf("netstat runner called with %q, want %q", calledWith, "abc123")
			}
		})
	}
}

func TestHealthcheck_validateAddresses(t *testing.T) {
	type fields struct {
		Port int
	}
	tests := []struct {
		name      string
		fields    fields
		addresses map[string]bool
		wantErr   bool
	}{
		{
			name:      "when addresses are empty",
			fields:    fields{},
			addresses: map[string]bool{},
			wantErr:   false,
		},
		{
			name:      "when addresses are not empty",
			fields:    fields{Port: 5000},
			addresses: map[string]bool{":::5000": true},
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := Healthcheck{
				Port: tt.fields.Port,
			}
			err := h.validateAddresses(tt.addresses)
			if (err != nil) != tt.wantErr {
				t.Errorf("Healthcheck.determineErrorFor() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

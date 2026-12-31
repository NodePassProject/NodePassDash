package nodepass

import (
	"NodePassDash/internal/models"
	"testing"
)

func TestTunnelToMapNameUpdate(t *testing.T) {
	tunnel := &models.Tunnel{Name: ""}
	updates := TunnelToMap(tunnel)
	if _, ok := updates["name"]; ok {
		t.Fatal("empty tunnel name must not be written to updates")
	}

	tunnel.Name = "example"
	updates = TunnelToMap(tunnel)
	if got := updates["name"]; got != "example" {
		t.Fatalf("expected name update to be %q, got %v", "example", got)
	}
}

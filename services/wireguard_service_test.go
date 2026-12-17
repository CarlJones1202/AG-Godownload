package services

import "testing"

func TestShouldUseWireGuardForIndexxx(t *testing.T) {
	if !ShouldUseWireGuard("https://www.indexxx.com/m/model-name") {
		t.Fatal("ShouldUseWireGuard() = false for Indexxx URL, want true")
	}
}

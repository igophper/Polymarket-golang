package web3

import (
	"testing"

	"github.com/igophper/Polymarket-golang/polymarket"
)

func TestGetRelayHeadersUsesRelayerCredsWhenPresent(t *testing.T) {
	client := &PolymarketGaslessWeb3Client{
		builderCreds: &polymarket.ApiCreds{
			APIKey:        "builder-key",
			APISecret:     "builder-secret",
			APIPassphrase: "builder-passphrase",
		},
	}
	client.SetRelayerCreds(&polymarket.RelayerCreds{
		APIKey:        "relay-key",
		APIKeyAddress: "0x00000000000000000000000000000000000000AA",
	})

	headers, err := client.getRelayHeaders(&RelaySubmitRequest{Type: "PROXY"})
	if err != nil {
		t.Fatal(err)
	}

	if got := headers[polymarket.RelayerAPIKeyHeader]; got != "relay-key" {
		t.Fatalf("RELAYER_API_KEY = %q, want %q", got, "relay-key")
	}
	if got := headers[polymarket.RelayerAPIKeyAddressHeader]; got != "0x00000000000000000000000000000000000000AA" {
		t.Fatalf("RELAYER_API_KEY_ADDRESS = %q, want %q", got, "0x00000000000000000000000000000000000000AA")
	}
	if len(headers) != 2 {
		t.Fatalf("expected exactly 2 relayer headers, got %+v", headers)
	}
}

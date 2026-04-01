# v0.3.2 Release Notes

## Summary

This release adds `Relayer API Key` support to `PolymarketGaslessWeb3Client` and updates the gasless examples to use relayer credentials directly.

## Highlights

- Added `RelayerCreds` to the SDK
- Added `CreateRelayerHeaders()` for relay submission headers
- Added `SetRelayerCreds()` to `PolymarketGaslessWeb3Client`
- Relay auth priority is now:
  - `Relayer API Key`
  - `Builder credentials`
  - Polymarket signing server fallback
- Updated gasless examples and README docs
- Added regression coverage for relayer header precedence

## Upgrade

```bash
go get github.com/igophper/Polymarket-golang@v0.3.2
```

## Usage

```go
client, err := web3.NewPolymarketGaslessWeb3Client(
    privateKey,
    web3.SignatureTypePolyProxy,
    nil,
    137,
    rpcURL,
)
if err != nil {
    panic(err)
}

client.SetRelayerCreds(&polymarket.RelayerCreds{
    APIKey:        "your-relayer-api-key",
    APIKeyAddress: "0xYourRelayerApiKeyAddress",
})
```

## Environment Variables Used By Updated Examples

- `RELAYER_API_KEY`
- `RELAYER_API_KEY_ADDRESS`
- `BUILDER_API_KEY`
- `BUILDER_API_SECRET`
- `BUILDER_API_PASSPHRASE`

If both relayer and builder credentials are set, the SDK will use the relayer credentials.

## Notes

- This release does not change the constructor signature of `NewPolymarketGaslessWeb3Client`.
- Existing builder-based integrations remain compatible.

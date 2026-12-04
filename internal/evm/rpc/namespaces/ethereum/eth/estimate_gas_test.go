package eth

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/rpc"
	"github.com/stretchr/testify/require"

	"github.com/InjectiveLabs/evm-gateway/internal/evm/rpc/backend"
	rpctypes "github.com/InjectiveLabs/evm-gateway/internal/evm/rpc/types"
)

type stubEstimateGasBackend struct {
	backend.EVMBackend
	gotBlockNr   *rpctypes.BlockNumber
	gotOverrides *json.RawMessage
	retGas       hexutil.Uint64
}

func (s *stubEstimateGasBackend) WithContext(_ context.Context) backend.EVMBackend {
	return s
}

func (s *stubEstimateGasBackend) EstimateGas(
	_ rpctypes.TransactionArgs,
	blockNrOptional *rpctypes.BlockNumber,
	overrides *json.RawMessage,
) (hexutil.Uint64, error) {
	s.gotBlockNr = blockNrOptional
	s.gotOverrides = overrides
	return s.retGas, nil
}

func TestEstimateGasJSONRPCParams(t *testing.T) {
	stub := &stubEstimateGasBackend{retGas: hexutil.Uint64(0x5a4d)}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := rpc.NewServer()
	t.Cleanup(srv.Stop)
	require.NoError(t, srv.RegisterName("eth", NewPublicAPI(logger, stub)))

	callRPC := func(body string) map[string]any {
		t.Helper()
		req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		var out map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		return out
	}

	t.Run("1 arg", func(t *testing.T) {
		stub.gotBlockNr, stub.gotOverrides = nil, nil
		resp := callRPC(`{"jsonrpc":"2.0","id":1,"method":"eth_estimateGas","params":[{"to":"0x1111111111111111111111111111111111111111"}]}`)
		require.Nil(t, resp["error"])
		require.Equal(t, "0x5a4d", resp["result"])
		require.Nil(t, stub.gotBlockNr)
		require.Nil(t, stub.gotOverrides)
	})

	t.Run("2 args", func(t *testing.T) {
		stub.gotBlockNr, stub.gotOverrides = nil, nil
		resp := callRPC(`{"jsonrpc":"2.0","id":1,"method":"eth_estimateGas","params":[{"to":"0x1111111111111111111111111111111111111111"},"latest"]}`)
		require.Nil(t, resp["error"])
		require.Equal(t, "0x5a4d", resp["result"])
		require.NotNil(t, stub.gotBlockNr)
		require.Equal(t, rpctypes.EthLatestBlockNumber, *stub.gotBlockNr)
		require.Nil(t, stub.gotOverrides)
	})

	t.Run("3 args with state overrides", func(t *testing.T) {
		stub.gotBlockNr, stub.gotOverrides = nil, nil
		rawOverrides := `{"0x1111111111111111111111111111111111111111":{"code":"0x600054600a57600080fd5b00","stateDiff":{"0x0000000000000000000000000000000000000000000000000000000000000000":"0x0000000000000000000000000000000000000000000000000000000000000001"}}}`
		body := `{"jsonrpc":"2.0","id":1,"method":"eth_estimateGas","params":[{"from":"0x000000000000000000000000000000000000dEaD","to":"0x1111111111111111111111111111111111111111","data":"0x"},"latest",` + rawOverrides + `]}`
		resp := callRPC(body)
		require.Nil(t, resp["error"])
		require.Equal(t, "0x5a4d", resp["result"])
		require.NotNil(t, stub.gotBlockNr)
		require.Equal(t, rpctypes.EthLatestBlockNumber, *stub.gotBlockNr)
		require.NotNil(t, stub.gotOverrides)
		require.JSONEq(t, rawOverrides, string(*stub.gotOverrides))
	})

	t.Run("3 args with null overrides", func(t *testing.T) {
		stub.gotBlockNr, stub.gotOverrides = nil, nil
		resp := callRPC(`{"jsonrpc":"2.0","id":1,"method":"eth_estimateGas","params":[{"to":"0x1111111111111111111111111111111111111111"},"latest",null]}`)
		require.Nil(t, resp["error"])
		require.Equal(t, "0x5a4d", resp["result"])
		require.Nil(t, stub.gotOverrides)
	})
}

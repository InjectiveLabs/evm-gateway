package backend

import (
	"context"
	"encoding/json"
	"math/big"
	"testing"

	cmtclientmocks "github.com/cometbft/cometbft/rpc/client/mocks"
	cmrpctypes "github.com/cometbft/cometbft/rpc/core/types"
	cmttypes "github.com/cometbft/cometbft/types"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	appconfig "github.com/InjectiveLabs/evm-gateway/internal/config"
	"github.com/InjectiveLabs/evm-gateway/internal/evm/rpc/backend/mocks"
	rpctypes "github.com/InjectiveLabs/evm-gateway/internal/evm/rpc/types"
	evmtypes "github.com/InjectiveLabs/sdk-go/chain/evm/types"
)

func TestBackendEstimateGasForwardsOverrides(t *testing.T) {
	height := int64(100)
	cmtMock := &cmtclientmocks.Client{}
	cmtMock.On("Block", mock.Anything, &height).Return(&cmrpctypes.ResultBlock{
		Block: &cmttypes.Block{
			Header: cmttypes.Header{
				Height:          height,
				ProposerAddress: cmttypes.Address("proposer-addr-123456"),
			},
		},
	}, nil)

	rawOverrides := json.RawMessage(`{"0x1111111111111111111111111111111111111111":{"code":"0x600054600a57600080fd5b00","stateDiff":{"0x0000000000000000000000000000000000000000000000000000000000000000":"0x0000000000000000000000000000000000000000000000000000000000000001"}}}`)

	var capturedReq *evmtypes.EthCallRequest
	queryMock := &mocks.EVMQueryClient{}
	queryMock.On("EstimateGas", mock.Anything, mock.AnythingOfType("*types.EthCallRequest")).
		Run(func(args mock.Arguments) {
			capturedReq = args.Get(1).(*evmtypes.EthCallRequest)
		}).
		Return(&evmtypes.EstimateGasResponse{Gas: 0x5a4d}, nil)

	cfg := appconfig.DefaultConfig()
	b := &Backend{
		ctx:           context.Background(),
		clientCtx:     client.Context{Client: cmtMock},
		queryClient:   &rpctypes.QueryClient{QueryClient: queryMock},
		chainID:       big.NewInt(1776),
		cfg:           cfg,
		baseTraceTags: newBackendTraceTags(),
	}

	to := common.HexToAddress("0x1111111111111111111111111111111111111111")
	bn := rpctypes.BlockNumber(height)
	gas, err := b.EstimateGas(rpctypes.TransactionArgs{To: &to}, &bn, &rawOverrides)
	require.NoError(t, err)
	require.Equal(t, hexutil.Uint64(0x5a4d), gas)
	require.NotNil(t, capturedReq)
	require.JSONEq(t, string(rawOverrides), string(capturedReq.Overrides))
}

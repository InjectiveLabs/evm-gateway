package debug

import (
	"context"
	"log/slog"

	"github.com/pkg/errors"
	"upd.dev/xlab/gotracer"

	"github.com/InjectiveLabs/evm-gateway/internal/evm/rpc/backend"
	rpctypes "github.com/InjectiveLabs/evm-gateway/internal/evm/rpc/types"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/rlp"
)

// API is the debug namespace. go-ethereum's RPC server registers every
// exported method of the type as debug_<method>, so every exported method
// here is public on the gateway's JSON-RPC port. Only read-only chain data
// methods belong here: debug_traceTransaction, debug_traceBlockByNumber,
// debug_traceBlockByHash, debug_traceCall, debug_storageRangeAt,
// debug_getHeaderRlp and debug_getBlockRlp. Profiling, tracing-to-file and
// runtime tuning methods took caller-supplied file paths or changed process
// settings, and were removed (TestAPIExposesOnlyChainDataMethods).
type API struct {
	logger  *slog.Logger
	backend backend.EVMBackend
}

// NewAPI creates a new API definition for the tracing methods of the Ethereum service.
func NewAPI(
	logger *slog.Logger,
	evmBackend backend.EVMBackend,
) *API {
	return &API{
		logger:  logger.With("module", "debug"),
		backend: evmBackend,
	}
}

// TraceTransaction returns the structured logs created during the execution of EVM
// and returns them as a JSON object.
func (a *API) TraceTransaction(ctx context.Context, hash common.Hash, config *rpctypes.TraceConfig) (interface{}, error) {
	defer gotracer.Trace(&ctx)()
	a.logger.Debug("debug_traceTransaction", "hash", hash)
	return a.backend.WithContext(ctx).TraceTransaction(hash, config)
}

// TraceBlockByNumber returns the structured logs created during the execution of
// EVM and returns them as a JSON object.
func (a *API) TraceBlockByNumber(ctx context.Context, height rpctypes.BlockNumber, config *rpctypes.TraceConfig) ([]*rpctypes.TxTraceResult, error) {
	defer gotracer.Trace(&ctx)()
	a.logger.Debug("debug_traceBlockByNumber", "height", height)
	if height == 0 {
		return nil, errors.New("genesis is not traceable")
	}
	return a.backend.WithContext(ctx).TraceBlock(height, config, nil)
}

// TraceBlockByHash returns the structured logs created during the execution of
// EVM and returns them as a JSON object.
func (a *API) TraceBlockByHash(ctx context.Context, hash common.Hash, config *rpctypes.TraceConfig) ([]*rpctypes.TxTraceResult, error) {
	defer gotracer.Trace(&ctx)()
	a.logger.Debug("debug_traceBlockByHash", "hash", hash)
	backend := a.backend.WithContext(ctx)
	height, err := backend.BlockNumberFromTendermintByHash(hash)
	if err != nil {
		a.logger.Debug("get block failed", "hash", hash.Hex(), "error", err.Error())
		return nil, errors.New("block not found")
	}
	return backend.TraceBlock(rpctypes.NewBlockNumber(height), config, nil)
}

// TraceCall returns the structured logs created during the execution of EVM call
// and returns them as a JSON object.
func (a *API) TraceCall(
	ctx context.Context,
	args rpctypes.TransactionArgs,
	blockNrOrHash rpctypes.BlockNumberOrHash,
	config *rpctypes.TraceConfig,
) (interface{}, error) {
	defer gotracer.Trace(&ctx)()
	a.logger.Debug("debug_traceCall", "args", args.String(), "block number or hash", blockNrOrHash)
	return a.backend.WithContext(ctx).TraceCall(args, blockNrOrHash, config)
}

// StorageRangeAt returns storage entries at the given block state for a contract.
func (a *API) StorageRangeAt(
	ctx context.Context,
	blockNrOrHash rpctypes.BlockNumberOrHash,
	txIndex int,
	address common.Address,
	keyStart hexutil.Bytes,
	maxResult int,
) (rpctypes.StorageRangeResult, error) {
	defer gotracer.Trace(&ctx)()
	a.logger.Debug("debug_storageRangeAt", "block number or hash", blockNrOrHash, "txIndex", txIndex, "address", address.Hex())
	return a.backend.WithContext(ctx).StorageRangeAt(blockNrOrHash, txIndex, address, keyStart, maxResult)
}

// GetHeaderRlp retrieves the RLP encoded for of a single header.
func (a *API) GetHeaderRlp(number uint64) (hexutil.Bytes, error) {
	header, err := a.backend.HeaderByNumber(rpctypes.BlockNumber(number))
	if err != nil {
		return nil, err
	}

	return rlp.EncodeToBytes(header)
}

// GetBlockRlp retrieves the RLP encoded for of a single block.
func (a *API) GetBlockRlp(number uint64) (hexutil.Bytes, error) {
	block, err := a.backend.EthBlockByNumber(rpctypes.BlockNumber(number))
	if err != nil {
		return nil, err
	}

	return rlp.EncodeToBytes(block)
}

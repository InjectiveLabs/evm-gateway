package debug

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/rpc"
)

// allowedMethods is the complete debug namespace the gateway serves. Every
// exported method of API becomes a public debug_<method> through go-ethereum's
// reflection-based registration, so adding one here exposes it on the
// gateway's JSON-RPC port.
var allowedMethods = []string{
	"GetBlockRlp",
	"GetHeaderRlp",
	"StorageRangeAt",
	"TraceBlockByHash",
	"TraceBlockByNumber",
	"TraceCall",
	"TraceTransaction",
}

func TestAPIExposesOnlyChainDataMethods(t *testing.T) {
	apiType := reflect.TypeOf(&API{})
	got := make([]string, 0, apiType.NumMethod())
	for i := 0; i < apiType.NumMethod(); i++ {
		got = append(got, apiType.Method(i).Name)
	}
	sort.Strings(got)

	if !reflect.DeepEqual(got, allowedMethods) {
		t.Fatalf("debug API exported methods = %v, want %v", got, allowedMethods)
	}
}

func TestRemovedDebugMethodsAreNotServed(t *testing.T) {
	server := rpc.NewServer()
	defer server.Stop()
	api := NewAPI(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	if err := server.RegisterName("debug", api); err != nil {
		t.Fatalf("register debug API: %v", err)
	}
	client := rpc.DialInProc(server)
	defer client.Close()

	dir := t.TempDir()
	for _, tc := range []struct {
		method string
		params []interface{}
	}{
		{method: "debug_writeBlockProfile", params: []interface{}{dir + "/block.pprof"}},
		{method: "debug_writeMemProfile", params: []interface{}{dir + "/heap.pprof"}},
		{method: "debug_writeMutexProfile", params: []interface{}{dir + "/mutex.pprof"}},
		{method: "debug_blockProfile", params: []interface{}{dir + "/block_timed.pprof", 0}},
		{method: "debug_mutexProfile", params: []interface{}{dir + "/mutex_timed.pprof", 0}},
		{method: "debug_cPUProfile", params: []interface{}{dir + "/cpu.pprof", 0}},
		{method: "debug_startCPUProfile", params: []interface{}{dir + "/cpu_manual.pprof"}},
		{method: "debug_stopCPUProfile", params: nil},
		{method: "debug_goTrace", params: []interface{}{dir + "/trace.out", 0}},
		{method: "debug_startGoTrace", params: []interface{}{dir + "/trace_manual.out"}},
		{method: "debug_stopGoTrace", params: nil},
		{method: "debug_gcStats", params: nil},
		{method: "debug_memStats", params: nil},
		{method: "debug_stacks", params: nil},
		{method: "debug_setGCPercent", params: []interface{}{100}},
		{method: "debug_setBlockProfileRate", params: []interface{}{0}},
		{method: "debug_setMutexProfileFraction", params: []interface{}{0}},
		{method: "debug_freeOSMemory", params: nil},
		{method: "debug_printBlock", params: []interface{}{1}},
		{method: "debug_intermediateRoots", params: []interface{}{"0x0000000000000000000000000000000000000000000000000000000000000000", nil}},
	} {
		t.Run(tc.method, func(t *testing.T) {
			var result interface{}
			err := client.Call(&result, tc.method, tc.params...)
			var rpcErr rpc.Error
			if !errors.As(err, &rpcErr) || rpcErr.ErrorCode() != -32601 {
				t.Fatalf("%s: got error %v, want method not found (-32601)", tc.method, err)
			}
			if !strings.Contains(err.Error(), "does not exist") {
				t.Fatalf("%s: unexpected error text %q", tc.method, err.Error())
			}
		})
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read temp dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("removed debug methods wrote %d files to %s", len(entries), dir)
	}
}

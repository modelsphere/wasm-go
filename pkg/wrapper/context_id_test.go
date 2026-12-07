// Copyright (c) 2022 Alibaba Group Holding Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package wrapper

import (
	"testing"

	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm"
	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm/proxytest"
	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm/types"
	"github.com/stretchr/testify/require"
)

type contextIDer interface{ ContextID() uint32 }

// Each stream reports the id the host gave it, and a tick can use that id to
// reach the stream again.
func TestHttpContextID(t *testing.T) {
	seen := map[string]uint32{}
	var target uint32
	vm := NewCommonVmCtx[struct{}](
		"context-id-test",
		ProcessRequestHeaders(func(ctx HttpContext, _ struct{}) types.Action {
			c, ok := ctx.(contextIDer)
			require.True(t, ok, "HttpContext does not expose ContextID")
			path, _ := proxywasm.GetHttpRequestHeader(":path")
			seen[path] = c.ContextID()
			return types.ActionContinue
		}),
	)
	host, reset := proxytest.NewHostEmulator(proxytest.NewEmulatorOption().WithVMContext(vm))
	defer reset()
	host.RegisterForeignFunction("get_log_level", func([]byte) []byte { return make([]byte, 4) })
	require.Equal(t, types.OnPluginStartStatusOK, host.StartPlugin())

	idA := host.InitializeHttpContext()
	idB := host.InitializeHttpContext()
	require.NotEqual(t, idA, idB)
	host.CallOnRequestHeaders(idA, [][2]string{{":path", "/a"}, {":authority", "test.com"}}, false)
	host.CallOnRequestHeaders(idB, [][2]string{{":path", "/b"}, {":authority", "test.com"}}, false)
	require.Equal(t, idA, seen["/a"])
	require.Equal(t, idB, seen["/b"])

	// From outside any stream callback, the id selects that stream.
	target = seen["/b"]
	require.NoError(t, proxywasm.SetEffectiveContext(target))
	path, err := proxywasm.GetHttpRequestHeader(":path")
	require.NoError(t, err)
	require.Equal(t, "/b", path)
}

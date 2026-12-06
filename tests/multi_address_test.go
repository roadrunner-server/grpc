//go:build linux || darwin || freebsd

package grpc_test

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tests/helpers"

	"github.com/stretchr/testify/require"
)

func TestMultiAddressServe(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "rr-grpc-multi-")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })

	addr4 := freeTCPAddr(t, "tcp4", "127.0.0.1:0")
	sockPath := filepath.Join(dir, "grpc.sock")
	listenAddrs := []string{"tcp://" + addr4, "unix://" + sockPath}
	dialTargets := []string{addr4, "unix://" + sockPath}

	if ln6, err6 := new(net.ListenConfig).Listen(t.Context(), "tcp6", "[::1]:0"); err6 == nil {
		addr6 := ln6.Addr().String()
		_ = ln6.Close()
		listenAddrs = append(listenAddrs, "tcp://"+addr6)
		dialTargets = append(dialTargets, addr6)
	}

	var listenYAML string
	for _, a := range listenAddrs {
		listenYAML += fmt.Sprintf("    - %q\n", a)
	}

	contents := fmt.Sprintf(`version: "3"
server:
  command: "php php_test_files/worker-grpc.php"
grpc:
  listen:
%s  proto:
    - "proto/service/service.proto"
  unix_socket:
    mode: "0660"
  pool:
    debug: true
    destroy_timeout: 5s
`, listenYAML)
	cfgPath := filepath.Join(t.TempDir(), ".rr.yaml")
	require.NoError(t, os.WriteFile(cfgPath, []byte(contents), 0o600))

	_, stop := helpers.Start(t, cfgPath, grpcPlugins(), helpers.WithTCPProbe(addr4))

	info, err := os.Stat(sockPath)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o660), info.Mode().Perm())

	for _, target := range dialTargets {
		got, errPing := ping(t, helpers.Dial(t, target), "PING:"+target)
		require.NoError(t, errPing)
		require.Equal(t, strings.ToUpper("PING:"+target), got)
	}

	stop()
	require.NoFileExists(t, sockPath)
}

func freeTCPAddr(t *testing.T, network, address string) string {
	t.Helper()
	ln, err := new(net.ListenConfig).Listen(t.Context(), network, address)
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return addr
}

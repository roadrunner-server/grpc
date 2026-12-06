package grpc

import (
	"path/filepath"
	"testing"

	"github.com/roadrunner-server/tcplisten"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const separator = string(filepath.Separator)

func TestInitDefaults(t *testing.T) {
	c := Config{}
	assert.Error(t, c.InitDefaults())

	c.Listen = tcplisten.NewAddresses("localhost:1234")
	assert.NoError(t, c.InitDefaults())

	c.Proto = []string{""}
	assert.NoError(t, c.InitDefaults())
	assert.Empty(t, c.Proto)

	c.Proto = []string{"parser/pong.proto"}
	assert.NoError(t, c.InitDefaults())
	assert.Equal(t, []string{"parser/pong.proto"}, c.Proto)

	c.Proto = []string{"parser/nonexitent*.notproto"}
	assert.NoError(t, c.InitDefaults())
	assert.Empty(t, c.Proto)

	c.Proto = []string{"config.go", "parser/*.proto"}
	assert.NoError(t, c.InitDefaults())
	assert.Equal(t, []string{
		"config.go",
		"parser" + separator + "message.proto",
		"parser" + separator + "pong.proto",
		"parser" + separator + "test.proto",
		"parser" + separator + "test_import.proto",
	}, c.Proto)

	c.Proto = []string{"parser/?est.proto"}
	assert.NoError(t, c.InitDefaults())
	assert.Equal(t, []string{"parser" + separator + "test.proto"}, c.Proto)

	c.Proto = []string{"parser/[tb]est.proto"}
	assert.NoError(t, c.InitDefaults())
	assert.Equal(t, []string{"parser" + separator + "test.proto"}, c.Proto)

	c.Proto = []string{"parser/test_nested/**/*.proto"}
	assert.NoError(t, c.InitDefaults())
	assert.Equal(t, []string{
		"parser" + separator + "test_nested" + separator + "message.proto",
		"parser" + separator + "test_nested" + separator + "pong.proto",
		"parser" + separator + "test_nested" + separator + "test_import.proto",
		"parser" + separator + "test_nested" + separator + "sub" + separator + "deep.proto",
	}, c.Proto)

	c.Proto = []string{"parser/{message,pong}.proto"}
	assert.NoError(t, c.InitDefaults())
	assert.Equal(t, []string{
		"parser" + separator + "message.proto",
		"parser" + separator + "pong.proto",
	}, c.Proto)

	c.Proto = []string{"parser/{*_import.proto,pong.proto}"}
	assert.NoError(t, c.InitDefaults())
	assert.Equal(t, []string{
		"parser" + separator + "pong.proto",
		"parser" + separator + "test_import.proto",
	}, c.Proto)

	c.Proto = []string{"[[[error"}
	assert.Error(t, c.InitDefaults())
}

func TestInitDefaultsMultiAddress(t *testing.T) {
	tests := []struct {
		name       string
		listen     tcplisten.Addresses
		unixSocket *tcplisten.UnixSocketOptions
		wantErr    string
	}{
		{
			name:   "multiple tcp addresses",
			listen: tcplisten.NewAddresses("127.0.0.1:9001", "[::1]:9001"),
		},
		{
			name:       "mixed tcp and unix with options",
			listen:     tcplisten.NewAddresses("127.0.0.1:9001", "unix:///tmp/grpc.sock"),
			unixSocket: &tcplisten.UnixSocketOptions{Mode: "0660"},
		},
		{
			name:    "empty addresses",
			listen:  tcplisten.NewAddresses(),
			wantErr: "at least one listen address is required",
		},
		{
			name:    "duplicate addresses",
			listen:  tcplisten.NewAddresses("127.0.0.1:9001", "tcp://127.0.0.1:9001"),
			wantErr: "duplicate listen address",
		},
		{
			name:    "malformed entry in list",
			listen:  tcplisten.NewAddresses("127.0.0.1:9001", "bad-addr"),
			wantErr: "malformed grpc address",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Config{Listen: tt.listen, UnixSocket: tt.unixSocket}
			err := c.InitDefaults()
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}

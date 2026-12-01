package proxy

import (
	stderr "errors"
	"log/slog"
	"testing"

	"github.com/roadrunner-server/errors"
	"github.com/roadrunner-server/grpc/v6/codec"
	"github.com/roadrunner-server/pool/v2/payload"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/grpc/metadata"
)

func TestWrapError(t *testing.T) {
	msg := "7|:|Unauthorized access `index`|:|\n(type.googleapis.com/google.rpc.ErrorInfo\u0012_\n\u0010PermissionDenied\u0012#app.ServiceName\u001a&\n\u0007message\u0012\u001bUnauthorized access `index`"
	err := stderr.New(msg)
	newErr := wrapError(err)
	require.Equal(t, "rpc error: code = PermissionDenied desc = Unauthorized access `index`", newErr.Error())
}

func err() error {
	return err2()
}

func err2() error {
	return errors.E("some_operation", err3())
}

func err3() error {
	return errors.E("some_operation", errors.NoFreeWorkers)
}

func err4() error {
	return errors.E(err5())
}

func err5() error {
	return nil
}

func TestWrapDifferentError(t *testing.T) {
	newErr := wrapError(err())
	require.Contains(t, newErr.Error(), "NoFreeWorkers:\n\tsome_operation")
}

func TestWrapNilError(t *testing.T) {
	newErr := wrapError(err4())
	require.Contains(t, newErr.Error(), "rpc error: code = Internal desc = unknown type <nil>, value <nil> in error call")
}

func TestRRErrorPackage(t *testing.T) {
	msg := "7|:|Unauthorized access `index`|:|\n(type.googleapis.com/google.rpc.ErrorInfo\u0012_\n\u0010PermissionDenied\u0012#app.ServiceName\u001a&\n\u0007message\u0012\u001bUnauthorized access `index`"
	const op1 = errors.Op("foo_op")
	const op2 = errors.Op("foo2_op")
	err := errors.E(errors.Str(msg), errors.SkipFile)
	err = errors.E(err, op1, errors.Undefined)
	err = errors.E(err, op2, errors.Retry)

	retErr := wrapError(err)
	require.Equal(t, "rpc error: code = PermissionDenied desc = Unauthorized access `index`", retErr.Error())
}

func TestMakePayloadJSON(t *testing.T) {
	tests := []struct {
		name        string
		key         string
		value       string
		wantContext string
	}{
		{name: "text metadata", key: "key", value: "<value>", wantContext: `{"service":"test","method":"method","context":{"key":["<value>"]}}`},
		{name: "binary metadata", key: "key-bin", value: "\xff", wantContext: `{"service":"test","method":"method","context":{"key-bin":["�"]}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Proxy{name: "test", prop: propagation.TraceContext{}}
			ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs(tt.key, tt.value))
			pld := &payload.Payload{}
			err := p.makePayload(ctx, "method", &codec.RawMessage{}, pld)
			require.NoError(t, err)
			require.Equal(t, tt.wantContext, string(pld.Context))
		})
	}
}

type mockServerTransportStream struct {
	headers  metadata.MD
	trailers metadata.MD
}

func (m *mockServerTransportStream) Method() string {
	return "/test/method"
}

func (m *mockServerTransportStream) SetHeader(md metadata.MD) error {
	m.headers = metadata.Join(m.headers, md)
	return nil
}

func (m *mockServerTransportStream) SendHeader(md metadata.MD) error {
	return m.SetHeader(md)
}

func (m *mockServerTransportStream) SetTrailer(md metadata.MD) error {
	m.trailers = metadata.Join(m.trailers, md)
	return nil
}

func TestResponseMetadataJSON(t *testing.T) {
	tests := []struct {
		name         string
		context      []byte
		wantHeaders  metadata.MD
		wantTrailers metadata.MD
	}{
		{
			name:        "legacy binary metadata",
			context:     []byte("{\"key-bin\":\"\xff\"}"),
			wantHeaders: metadata.MD{"key-bin": {"\ufffd"}},
		},
		{
			name:        "new api binary header",
			context:     []byte("{\"headers\":\"{\\\"x-bin\\\":\\\"\xff\\\"}\"}"),
			wantHeaders: metadata.MD{"x-bin": {"\ufffd"}},
		},
		{
			name:         "new api binary trailer",
			context:      []byte("{\"trailers\":\"{\\\"t-bin\\\":\\\"\xff\\\"}\"}"),
			wantTrailers: metadata.MD{"t-bin": {"\ufffd"}},
		},
		{
			name:        "new api text header",
			context:     []byte("{\"headers\":\"{\\\"x-key\\\":\\\"<val>\\\"}\"}"),
			wantHeaders: metadata.MD{"x-key": {"<val>"}},
		},
		{
			name:        "new api nested invalid utf-8 header",
			context:     []byte(`{"headers":"{\"x-bin\":\"\\ud800\"}"}`),
			wantHeaders: metadata.MD{"x-bin": {"\ufffd"}},
		},
		{
			name:         "new api nested invalid utf-8 trailer",
			context:      []byte(`{"trailers":"{\"t-bin\":\"\\ud800\"}"}`),
			wantTrailers: metadata.MD{"t-bin": {"\ufffd"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Proxy{name: "test", log: slog.New(slog.DiscardHandler)}
			st := &mockServerTransportStream{}
			err := p.responseMetadata(st, &payload.Payload{Context: tt.context})
			require.NoError(t, err)
			require.Equal(t, tt.wantHeaders, st.headers)
			require.Equal(t, tt.wantTrailers, st.trailers)
		})
	}
}

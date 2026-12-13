package client

import (
	"context"
	"net/http"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/session"
	"github.com/diamondburned/arikawa/v3/state"
	"github.com/diamondburned/arikawa/v3/state/store/defaultstore"
	"github.com/diamondburned/arikawa/v3/utils/handler"
	"github.com/diamondburned/arikawa/v3/utils/httputil/httpdriver"
	"github.com/diamondburned/arikawa/v3/utils/ws"
	"github.com/diamondburned/ningen/v3"
	"github.com/gorilla/websocket"
)

func newState(id gateway.Identifier) (*ningen.State, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	address, err := id.QueryGateway(ctx)
	if err != nil {
		return nil, err
	}
	dialer := websocket.Dialer{Proxy: http.ProxyFromEnvironment, HandshakeTimeout: 10 * time.Second, ReadBufferSize: 1 << 15, WriteBufferSize: 1 << 15, EnableCompression: true, NetDialTLSContext: chromeDial}
	socket := ws.NewCustomWebsocket(ws.NewConnWithDialer(ws.NewCodec(gateway.OpUnmarshalers), dialer), gateway.AddGatewayParams(address))
	gw := gateway.FromWebsocketGateway(ws.NewGateway(socket, &gateway.DefaultGatewayOpts), gateway.State{Identifier: id})
	sess := session.NewWithGateway(gw, handler.New())
	rest := api.NewClient(id.Token)
	rest.Client.Client = httpdriver.WrapClient(http.Client{Transport: chromeTransport(), Timeout: 30 * time.Second})
	sess.Client = rest
	return ningen.FromState(state.NewFromSession(sess, defaultstore.New())), nil
}

package proxy

import (
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GRPCClients struct {
	UserConn         *grpc.ClientConn
	FriendConn       *grpc.ClientConn
	ChatConn         *grpc.ClientConn
	MessageConn      *grpc.ClientConn
	MediaConn        *grpc.ClientConn
	CallConn         *grpc.ClientConn
	NotificationConn *grpc.ClientConn
}

func NewGRPCClients(userAddr, friendAddr, chatAddr, messageAddr, mediaAddr, callAddr, notificationAddr string) (*GRPCClients, error) {
	conns := make([]*grpc.ClientConn, 7)
	addrs := []string{userAddr, friendAddr, chatAddr, messageAddr, mediaAddr, callAddr, notificationAddr}

	for i, addr := range addrs {
		conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			return nil, fmt.Errorf("failed to connect to %s: %v", addr, err)
		}
		conns[i] = conn
	}

	return &GRPCClients{
		UserConn:         conns[0],
		FriendConn:       conns[1],
		ChatConn:         conns[2],
		MessageConn:      conns[3],
		MediaConn:        conns[4],
		CallConn:         conns[5],
		NotificationConn: conns[6],
	}, nil
}

func (c *GRPCClients) Close() {
	conns := []*grpc.ClientConn{
		c.UserConn, c.FriendConn, c.ChatConn,
		c.MessageConn, c.MediaConn, c.CallConn,
		c.NotificationConn,
	}

	for _, conn := range conns {
		if conn != nil {
			conn.Close()
		}
	}
}

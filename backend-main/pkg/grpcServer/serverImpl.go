package grpc

import (
	"net"
	"time"

	pb "github.com/socialhooksocial/backend/internal/rpc/auth"
	"github.com/socialhooksocial/backend/pkg/errors"
	"github.com/socialhooksocial/backend/pkg/log"
	"github.com/socialhooksocial/backend/services/auth/rpc"

	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
)

const (
	FAILED_TO_LISTEN = "failed to listen"
)

type GRPCServerConfig struct {
	GRPCHost string
	GRPCPort string
}

type GRPCServerImpl struct {
	GRPCServerConfig *GRPCServerConfig
	RPCServer        rpc.RPCServerImpl
}

func NewGRPCServerImpl(GRPCServerConfig *GRPCServerConfig, RPCServer rpc.RPCServerImpl) (*GRPCServerImpl, error) {
	log.Print("gRPC server starting")

	listner, err := net.Listen("tcp", GRPCServerConfig.GRPCPort) //creates server
	if err != nil {
		log.Print(err)
		return nil, errors.New(FAILED_TO_LISTEN)
	}

	log.Printf("gRPC Server Listening on %s ", GRPCServerConfig.GRPCPort)

	s := grpc.NewServer(grpc.KeepaliveParams(keepalive.ServerParameters{
		MaxConnectionAge: 10 * time.Second, // this kills connection 10s after connected
	})) // creates new grpc server which has no service registered and has not started to accept requests yet.

	pb.RegisterAuthServer(s, &RPCServer)

	//Serve accepts incoming connections on the listener lis, creating a new ServerTransport and service goroutine for each.
	//The service goroutines read gRPC requests and then call the registered handlers to reply to them.
	if err = s.Serve(listner); err != nil {
		return nil, errors.New("gRPC failed to serve")
	}

	return &GRPCServerImpl{}, nil
}

func (server *GRPCServerImpl) Run() *GRPCServerImpl {
	return &GRPCServerImpl{}
}

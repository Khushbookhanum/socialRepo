package grpc

import (
	"fmt"
	"strconv"

	pb "github.com/socialhooksocial/backend/internal/rpc/auth"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type RPCImpl struct {
}

func NewRPCImpl(rpc *RPCImpl) Server {
	return &RPCImpl{}
}

type GRPCClientConfig struct {
	Host string
	Port int
}

func NewgRPCClientImpl(GRPCClientConfig *GRPCClientConfig) pb.AuthClient {

	addr := fmt.Sprintf("%s:%s", GRPCClientConfig.Host, strconv.Itoa(GRPCClientConfig.Port))
	serverAddress := addr //"0.0.0.0:4433"

	conn, err := grpc.Dial(serverAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		return nil
	}

	c := pb.NewAuthClient(conn)

	return c

}

func (rpc *RPCImpl) Run() {
	fmt.Println("Server started running for grpc client")
}

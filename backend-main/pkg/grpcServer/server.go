package grpc

type GRPCServer interface {
	Run() *GRPCServerImpl
}

type Server interface {
	Run()
}

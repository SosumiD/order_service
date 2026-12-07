package statuspb

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9
const StatusService_Check_FullMethodName = "/orders.status.v1.StatusService/Check"

type StatusServiceClient interface {
	Check(ctx context.Context, in *TransitionRequest, opts ...grpc.CallOption) (*TransitionResponse, error)
}
type statusServiceClient struct{ cc grpc.ClientConnInterface }

func NewStatusServiceClient(cc grpc.ClientConnInterface) StatusServiceClient {
	return &statusServiceClient{cc}
}
func (c *statusServiceClient) Check(ctx context.Context, in *TransitionRequest, opts ...grpc.CallOption) (*TransitionResponse, error) {
	out := new(TransitionResponse)
	err := c.cc.Invoke(ctx, StatusService_Check_FullMethodName, in, out, append([]grpc.CallOption{grpc.StaticMethod()}, opts...)...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type StatusServiceServer interface {
	Check(context.Context, *TransitionRequest) (*TransitionResponse, error)
	mustEmbedUnimplementedStatusServiceServer()
}
type UnimplementedStatusServiceServer struct{}

func (UnimplementedStatusServiceServer) Check(context.Context, *TransitionRequest) (*TransitionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Check not implemented")
}
func (UnimplementedStatusServiceServer) mustEmbedUnimplementedStatusServiceServer() {}
func (UnimplementedStatusServiceServer) testEmbeddedByValue()                       {}

type UnsafeStatusServiceServer interface{ mustEmbedUnimplementedStatusServiceServer() }

func RegisterStatusServiceServer(s grpc.ServiceRegistrar, srv StatusServiceServer) {
	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&StatusService_ServiceDesc, srv)
}
func _StatusService_Check_Handler(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	in := new(TransitionRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatusServiceServer).Check(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: StatusService_Check_FullMethodName}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(StatusServiceServer).Check(ctx, req.(*TransitionRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var StatusService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "orders.status.v1.StatusService", HandlerType: (*StatusServiceServer)(nil),
	Methods: []grpc.MethodDesc{{MethodName: "Check", Handler: _StatusService_Check_Handler}},
	Streams: []grpc.StreamDesc{}, Metadata: "proto/status.proto",
}

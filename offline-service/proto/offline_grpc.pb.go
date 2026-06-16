package proto

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	OfflineService_StoreOfflineMessage_FullMethodName = "/offline.OfflineService/StoreOfflineMessage"
	OfflineService_GetOfflineMessages_FullMethodName  = "/offline.OfflineService/GetOfflineMessages"
	OfflineService_MarkAsDelivered_FullMethodName     = "/offline.OfflineService/MarkAsDelivered"
	OfflineService_DeleteOldMessages_FullMethodName   = "/offline.OfflineService/DeleteOldMessages"
)

type OfflineServiceClient interface {
	StoreOfflineMessage(ctx context.Context, in *StoreOfflineMessageRequest, opts ...grpc.CallOption) (*EmptyResponse, error)
	GetOfflineMessages(ctx context.Context, in *GetOfflineMessagesRequest, opts ...grpc.CallOption) (*GetOfflineMessagesResponse, error)
	MarkAsDelivered(ctx context.Context, in *MarkAsDeliveredRequest, opts ...grpc.CallOption) (*EmptyResponse, error)
	DeleteOldMessages(ctx context.Context, in *DeleteOldMessagesRequest, opts ...grpc.CallOption) (*EmptyResponse, error)
}

type offlineServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewOfflineServiceClient(cc grpc.ClientConnInterface) OfflineServiceClient {
	return &offlineServiceClient{cc}
}

func (c *offlineServiceClient) StoreOfflineMessage(ctx context.Context, in *StoreOfflineMessageRequest, opts ...grpc.CallOption) (*EmptyResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(EmptyResponse)
	err := c.cc.Invoke(ctx, OfflineService_StoreOfflineMessage_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *offlineServiceClient) GetOfflineMessages(ctx context.Context, in *GetOfflineMessagesRequest, opts ...grpc.CallOption) (*GetOfflineMessagesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetOfflineMessagesResponse)
	err := c.cc.Invoke(ctx, OfflineService_GetOfflineMessages_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *offlineServiceClient) MarkAsDelivered(ctx context.Context, in *MarkAsDeliveredRequest, opts ...grpc.CallOption) (*EmptyResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(EmptyResponse)
	err := c.cc.Invoke(ctx, OfflineService_MarkAsDelivered_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *offlineServiceClient) DeleteOldMessages(ctx context.Context, in *DeleteOldMessagesRequest, opts ...grpc.CallOption) (*EmptyResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(EmptyResponse)
	err := c.cc.Invoke(ctx, OfflineService_DeleteOldMessages_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type OfflineServiceServer interface {
	StoreOfflineMessage(context.Context, *StoreOfflineMessageRequest) (*EmptyResponse, error)
	GetOfflineMessages(context.Context, *GetOfflineMessagesRequest) (*GetOfflineMessagesResponse, error)
	MarkAsDelivered(context.Context, *MarkAsDeliveredRequest) (*EmptyResponse, error)
	DeleteOldMessages(context.Context, *DeleteOldMessagesRequest) (*EmptyResponse, error)
	mustEmbedUnimplementedOfflineServiceServer()
}

type UnimplementedOfflineServiceServer struct{}

func (UnimplementedOfflineServiceServer) StoreOfflineMessage(context.Context, *StoreOfflineMessageRequest) (*EmptyResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method StoreOfflineMessage not implemented")
}
func (UnimplementedOfflineServiceServer) GetOfflineMessages(context.Context, *GetOfflineMessagesRequest) (*GetOfflineMessagesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetOfflineMessages not implemented")
}
func (UnimplementedOfflineServiceServer) MarkAsDelivered(context.Context, *MarkAsDeliveredRequest) (*EmptyResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method MarkAsDelivered not implemented")
}
func (UnimplementedOfflineServiceServer) DeleteOldMessages(context.Context, *DeleteOldMessagesRequest) (*EmptyResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method DeleteOldMessages not implemented")
}
func (UnimplementedOfflineServiceServer) mustEmbedUnimplementedOfflineServiceServer() {}
func (UnimplementedOfflineServiceServer) testEmbeddedByValue()                        {}

type UnsafeOfflineServiceServer interface {
	mustEmbedUnimplementedOfflineServiceServer()
}

func RegisterOfflineServiceServer(s grpc.ServiceRegistrar, srv OfflineServiceServer) {
	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&OfflineService_ServiceDesc, srv)
}

func _OfflineService_StoreOfflineMessage_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(StoreOfflineMessageRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(OfflineServiceServer).StoreOfflineMessage(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: OfflineService_StoreOfflineMessage_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(OfflineServiceServer).StoreOfflineMessage(ctx, req.(*StoreOfflineMessageRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _OfflineService_GetOfflineMessages_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetOfflineMessagesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(OfflineServiceServer).GetOfflineMessages(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: OfflineService_GetOfflineMessages_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(OfflineServiceServer).GetOfflineMessages(ctx, req.(*GetOfflineMessagesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _OfflineService_MarkAsDelivered_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(MarkAsDeliveredRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(OfflineServiceServer).MarkAsDelivered(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: OfflineService_MarkAsDelivered_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(OfflineServiceServer).MarkAsDelivered(ctx, req.(*MarkAsDeliveredRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _OfflineService_DeleteOldMessages_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DeleteOldMessagesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(OfflineServiceServer).DeleteOldMessages(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: OfflineService_DeleteOldMessages_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(OfflineServiceServer).DeleteOldMessages(ctx, req.(*DeleteOldMessagesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var OfflineService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "offline.OfflineService",
	HandlerType: (*OfflineServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "StoreOfflineMessage",
			Handler:    _OfflineService_StoreOfflineMessage_Handler,
		},
		{
			MethodName: "GetOfflineMessages",
			Handler:    _OfflineService_GetOfflineMessages_Handler,
		},
		{
			MethodName: "MarkAsDelivered",
			Handler:    _OfflineService_MarkAsDelivered_Handler,
		},
		{
			MethodName: "DeleteOldMessages",
			Handler:    _OfflineService_DeleteOldMessages_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "proto/offline.proto",
}

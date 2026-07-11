package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"

	commonv1 "github.com/chaleaoch/hellogrpc/gen/common/v1"
	helloworldv1 "github.com/chaleaoch/hellogrpc/gen/helloworld/v1"
)

type greeterServer struct {
	helloworldv1.UnimplementedGreeterServer
}

func (s *greeterServer) SayHello(ctx context.Context, req *helloworldv1.HelloRequest) (*helloworldv1.HelloReply, error) {
	name := "world"
	if req.GetUser() != nil && req.GetUser().GetName() != "" {
		name = req.GetUser().GetName()
	}

	msg := req.GetMessage()
	if msg == "" {
		msg = "Hello"
	}

	now := time.Now()
	return &helloworldv1.HelloReply{
		Message: msg + ", " + name + "!",
		User:    req.GetUser(),
		RepliedAt: &commonv1.Timestamp{
			Seconds: now.Unix(),
			Nanos:   int32(now.Nanosecond()),
		},
	}, nil
}

func (s *greeterServer) SayHelloStream(req *helloworldv1.HelloRequest, stream helloworldv1.Greeter_SayHelloStreamServer) error {
	for i := 0; i < 3; i++ {
		reply, err := s.SayHello(stream.Context(), req)
		if err != nil {
			return err
		}
		reply.Message = fmt.Sprintf("%s #%d", reply.GetMessage(), i+1)
		if err := stream.Send(reply); err != nil {
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	s := grpc.NewServer()
	helloworldv1.RegisterGreeterServer(s, &greeterServer{})

	log.Println("greeter server listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

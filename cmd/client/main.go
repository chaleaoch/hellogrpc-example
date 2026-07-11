package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	commonv1 "github.com/chaleaoch/hellogrpc/gen/common/v1"
	helloworldv1 "github.com/chaleaoch/hellogrpc/gen/helloworld/v1"
)

func main() {
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	client := helloworldv1.NewGreeterClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := &helloworldv1.HelloRequest{
		User: &commonv1.User{
			Id:    "u-1",
			Name:  "Alice",
			Email: "alice@example.com",
		},
		Message: "Hello",
	}

	reply, err := client.SayHello(ctx, req)
	if err != nil {
		log.Fatalf("SayHello: %v", err)
	}
	fmt.Printf("SayHello => %s (user=%s, at=%d)\n",
		reply.GetMessage(),
		reply.GetUser().GetName(),
		reply.GetRepliedAt().GetSeconds(),
	)

	stream, err := client.SayHelloStream(ctx, req)
	if err != nil {
		log.Fatalf("SayHelloStream: %v", err)
	}
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("stream recv: %v", err)
		}
		fmt.Printf("SayHelloStream => %s\n", msg.GetMessage())
	}
}

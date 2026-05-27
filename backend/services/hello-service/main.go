package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"

	hellov1 "hello-service/gen/hello/v1"
)

// helloServer implements the generated hellov1.HelloServiceServer interface.
type helloServer struct {
	hellov1.UnimplementedHelloServiceServer
}

func (s *helloServer) SayHello(ctx context.Context, req *hellov1.HelloRequest) (*hellov1.HelloResponse, error) {
	// Auth-checker set these headers; Envoy forwarded them as gRPC metadata.
	md, _ := metadata.FromIncomingContext(ctx)
	userID := mdFirst(md, "x-user-id")
	role := mdFirst(md, "x-user-role")

	log.Printf("[hello] SayHello name=%q  user=%q  role=%q", req.Name, userID, role)

	return &hellov1.HelloResponse{
		Message: "Hello, " + req.Name + "!",
		UserId:  userID,
		Role:    role,
	}, nil
}

func mdFirst(md metadata.MD, key string) string {
	if v := md.Get(key); len(v) > 0 {
		return v[0]
	}
	return ""
}

func main() {
	srv := grpc.NewServer()

	// Generated registration function — wires your impl to the gRPC server.
	hellov1.RegisterHelloServiceServer(srv, &helloServer{})

	// Reflection lets grpcurl discover and call methods without a proto file.
	reflection.Register(srv)

	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Println("hello-service (gRPC) listening on :9090")
	log.Fatal(srv.Serve(lis))
}

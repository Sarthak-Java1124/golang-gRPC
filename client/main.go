package main

import (
	pb "golang-rpc/proto"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const port = "8089"

func main() {
	conn, err := grpc.NewClient("localhost:"+port, grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		log.Fatal("The Server responsed with an error", err)
	}
	client := pb.NewGreetServiceClient(conn)
	names := &pb.NamesList{
		Names: []string{"Akhil", "Alice", "Bob"},
	}
	defer conn.Close()

	// callSayHello(client)
	// callSayHelloServerStream(client, names)
	callSayHelloClientStream(client, names)

}

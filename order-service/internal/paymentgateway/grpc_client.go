package paymentgateway

import (
	"context"
	"errors"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	pb "github.com/OkaSher/assignment-generated/payment"
)

type grpcPaymentGateway struct {
	client pb.PaymentServiceClient
	conn   *grpc.ClientConn
}

func NewGRPCPaymentGateway(target string, timeout time.Duration) (PaymentGateway, error) {
	conn, err := grpc.Dial(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := pb.NewPaymentServiceClient(conn)
	return &grpcPaymentGateway{
		client: client,
		conn:   conn,
	}, nil
}

func (g *grpcPaymentGateway) ProcessPayment(ctx context.Context, orderID string, amount int64) (string, error) {
	req := &pb.PaymentRequest{
		OrderId: orderID,
		Amount:  amount,
	}

	// Create a context with timeout for the RPC call
	rpcCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := g.client.ProcessPayment(rpcCtx, req)
	if err != nil {
		return "", errors.New("failed to process payment in external service: " + err.Error())
	}

	return resp.Status, nil
}

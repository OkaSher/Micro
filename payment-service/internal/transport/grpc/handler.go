package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/OkaSher/assignment-generated/payment"
	"payment-service/internal/usecase"
)

type PaymentServer struct {
	pb.UnimplementedPaymentServiceServer
	useCase usecase.PaymentUseCase
}

func NewPaymentServer(uc usecase.PaymentUseCase) *PaymentServer {
	return &PaymentServer{useCase: uc}
}

func (s *PaymentServer) ProcessPayment(ctx context.Context, req *pb.PaymentRequest) (*pb.PaymentResponse, error) {
	payment, err := s.useCase.ProcessPayment(req.GetOrderId(), req.GetAmount())
	if err != nil {
		if err.Error() == "payment failed" {
			return nil, status.Errorf(codes.Internal, "failed to process payment: %v", err)
		}
		return nil, status.Errorf(codes.Internal, "internal error: %v", err)
	}

	return &pb.PaymentResponse{
		TransactionId: payment.TransactionID,
		Status:        payment.Status,
		OrderId:       payment.OrderID,
		ProcessedAt:   timestamppb.Now(),
	}, nil
}

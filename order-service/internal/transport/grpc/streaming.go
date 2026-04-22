package grpc

import (
	"log"
	"strings"
	"time"

	"github.com/lib/pq"
	pb "github.com/OkaSher/assignment-generated/order"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type OrderTrackingServer struct {
	pb.UnimplementedOrderTrackingServiceServer
	dbConnStr string
}

func NewOrderTrackingServer(dbConnStr string) *OrderTrackingServer {
	return &OrderTrackingServer{
		dbConnStr: dbConnStr,
	}
}

func (s *OrderTrackingServer) SubscribeToOrderUpdates(req *pb.OrderRequest, stream pb.OrderTrackingService_SubscribeToOrderUpdatesServer) error {
	orderID := req.GetOrderId()

	reportProblem := func(ev pq.ListenerEventType, err error) {
		if err != nil {
			log.Printf("Listener error: %v", err)
		}
	}

	listener := pq.NewListener(s.dbConnStr, 10*time.Second, time.Minute, reportProblem)
	err := listener.Listen("order_updates")
	if err != nil {
		return err
	}
	defer listener.Close()

	log.Printf("gRPC Stream started for order: %s", orderID)

	for {
		select {
		case <-stream.Context().Done():
			log.Printf("Client disconnected from stream for order: %s", orderID)
			return nil
		case n := <-listener.Notify:
			if n == nil {
				continue
			}

			// Expected payload: "order_id:status"
			parts := strings.Split(n.Extra, ":")
			if len(parts) != 2 {
				continue
			}

			updatedOrderID := parts[0]
			status := parts[1]

			if updatedOrderID == orderID {
				update := &pb.OrderStatusUpdate{
					OrderId:   updatedOrderID,
					Status:    status,
					UpdatedAt: timestamppb.Now(),
				}

				if err := stream.Send(update); err != nil {
					log.Printf("Failed to send update to stream: %v", err)
					return err
				}
			}
		}
	}
}

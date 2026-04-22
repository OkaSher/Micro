package main

import (
	"database/sql"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"net"

	pb "github.com/OkaSher/assignment-generated/order"
	"order-service/internal/paymentgateway"
	"order-service/internal/repository"
	grpctransport "order-service/internal/transport/grpc"
	httptransport "order-service/internal/transport/http"
	"order-service/internal/usecase"
)

func main() {
	dbConnStr := os.Getenv("DATABASE_URL")
	if dbConnStr == "" {
		dbConnStr = "postgres://postgres:1111@localhost:5432/order_db?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	createTableIfNotExists(db)
	createTriggerIfNotExists(db)

	paymentServiceURL := os.Getenv("PAYMENT_SERVICE_URL")
	if paymentServiceURL == "" {
		paymentServiceURL = "localhost:50051" // Default gRPC port
	}

	repo := repository.NewPostgresOrderRepository(db)

	pg, err := paymentgateway.NewGRPCPaymentGateway(paymentServiceURL, 2*time.Second)
	if err != nil {
		log.Fatalf("Failed to initialize gRPC payment gateway: %v", err)
	}
	
	uc := usecase.NewOrderUseCase(repo, pg)
	handler := httptransport.NewOrderHandler(uc)

	router := gin.Default()
	handler.RegisterRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "50052"
	}

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("failed to listen on gRPC port: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterOrderTrackingServiceServer(grpcServer, grpctransport.NewOrderTrackingServer(dbConnStr))

	go func() {
		log.Printf("Starting Order Service gRPC Stream on port %s", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve gRPC stream: %v", err)
		}
	}()

	log.Printf("Starting Order Service HTTP on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}

func createTableIfNotExists(db *sql.DB) {
	query := `
		CREATE TABLE IF NOT EXISTS orders (
			id VARCHAR(36) PRIMARY KEY,
			customer_id VARCHAR(36) NOT NULL,
			item_name VARCHAR(100) NOT NULL,
			amount BIGINT NOT NULL,
			status VARCHAR(20) NOT NULL,
			created_at TIMESTAMP NOT NULL
		);
	`
	if _, err := db.Exec(query); err != nil {
		log.Fatalf("Failed to create orders table: %v", err)
	}
}

func createTriggerIfNotExists(db *sql.DB) {
	functionQuery := `
		CREATE OR REPLACE FUNCTION notify_order_update()
		RETURNS trigger AS $$
		BEGIN
			PERFORM pg_notify('order_updates', NEW.id || ':' || NEW.status);
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql;
	`
	if _, err := db.Exec(functionQuery); err != nil {
		log.Fatalf("Failed to create function: %v", err)
	}

	triggerQuery := `
		DO $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'order_update_trigger') THEN
				CREATE TRIGGER order_update_trigger
				AFTER UPDATE OF status ON orders
				FOR EACH ROW
				EXECUTE PROCEDURE notify_order_update();
			END IF;
		END
		$$;
	`
	if _, err := db.Exec(triggerQuery); err != nil {
		log.Fatalf("Failed to create trigger: %v", err)
	}
}

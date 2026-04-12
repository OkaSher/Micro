  # Two-Service Order & Payment Platform

This project implements a simplified synchronous e-commerce flow using two microservices: **Order Service** and **Payment Service**, communicating via REST over HTTP. Both services follow Clean Architecture principles.

## Architecture Diagram

```mermaid
graph TD
    Client[Client / API Gateway]
    
    subgraph Order Service Context
        OrderAPI[Order REST API :8080]
        OrderUC[Order Use Case Layer]
        OrderRepo[(Order DB - Postgres)]
        PaymentPort[Payment HTTP Client Adapter]
    end

    subgraph Payment Service Context
        PaymentAPI[Payment REST API :8081]
        PaymentUC[Payment Use Case Layer]
        PaymentRepo[(Payment DB - Postgres)]
    end

    Client -- "POST /orders" --> OrderAPI
    Client -- "GET /orders/:id" --> OrderAPI
    Client -- "PATCH /orders/:id/cancel" --> OrderAPI

    OrderAPI -.-> OrderUC
    OrderUC -.-> OrderRepo
    OrderUC -.-> PaymentPort

    PaymentPort -- "Sync HTTP (Timeout: 2s)\nPOST /payments" --> PaymentAPI
    
    PaymentAPI -.-> PaymentUC
    PaymentUC -.-> PaymentRepo
```

## Architecture Decisions & Clean Architecture

- **Clean Architecture:** Each microservice is internally structured following Clean Architecture.
  - *Domain Layer:* Contains core entities (`Order` and `Payment`) without framework or transport dependencies.
  - *Use Case Layer:* Orchestrates business rules (e.g., payment limit of `100000`, cancel only `Pending` orders). Depends only on interface ports (`Repository`, `PaymentGateway`).
  - *Repository Layer:* Contains standard `database/sql` PostgreSQL implementations.
  - *Transport Layer:* Standard HTTP Delivery mechanism powered by Gin HTTP Framework. Kept "thin."
  - *Composition Root:* Manual Dependency Injection is wired in `cmd/<service>/main.go`. Everything required to serve connections is initialized here. 

- **Bounded Contexts:** Order state and logic belongs wholly to the Order Service. Payment processing and authorization boundaries belong to the Payment Service.
  - *Database per Service:* There are two separate PostgreSQL databases (`order_db` and `payment_db`).
  - *No Shared Entities:* `Order` and `Payment` structs are distinct in each project's domains; no "common" package is shared between them to maintain strict decoupling.

## Failure Handling & Resiliency

- **Synchronous Call Restrictions:** The Order Service synchronously requests the Payment Service. If the Payment Service is delayed or unavailable, the system prevents cascading failures by implementing an outbound HTTP Client with a strict **2-second timeout**.
- **State Reconciliation on Failure:** If the payment request fails or times out, the Order transitions to the `"Failed"` state instantly, and the `POST /orders` api returns a `503 Service Unavailable` with the partial payload so the client knows it didn't pass authorization.
- **Idempotency Bonus:** A simple in-memory cache is placed in the Order Service's POST handler. It checks for the `Idempotency-Key` header. Requests bearing the same key will bypass execution and return the cached Order result.

## Setup and Running

1. **Start Database:**
   ```bash
   docker-compose up -d
   ```
   This springs up PostgreSQL 15, creates `order_db` and `payment_db` from `init-dbs.sql`.

2. **Run Payment Service (Port 8081):**
   ```bash
   cd payment-service
   go run ./cmd/payment-service/main.go
   ```

3. **Run Order Service (Port 8080):**
   ```bash
   cd order-service
    go run ./cmd/order-service/main.go
   ```

## API Examples

### Postman
A ready-to-use collection is provided in the root: `postman_collection.json`. 
Import it into Postman to have all requests pre-configured.
GET/PATCH: http://localhost:8080/orders/{id}
payment check: http://localhost:8081/payments/{order_id}
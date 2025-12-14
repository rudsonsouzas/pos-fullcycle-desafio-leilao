# Full Cycle Auction Go

This project implements an auction system using Go and MongoDB. This README provides instructions on how to set up and run the project in a development environment.

## Prerequisites

Before you begin, ensure you have the following installed on your system:

-   **Docker:** [Install Docker](https://docs.docker.com/get-docker/)
-   **Docker Compose:** [Install Docker Compose](https://docs.docker.com/compose/install/)

## Getting Started

Follow these steps to get your development environment up and running.

### 1. Clone the Repository

If you haven't already, clone the project repository to your local machine:

```bash
git clone <repository_url>
cd pos-fullcycle-desafio-leilao
```

### 2. Configure Environment Variables

The application and MongoDB services use environment variables for configuration. Create an `.env` file in the `cmd/auction/` directory with the necessary variables.

Example `cmd/auction/.env` file:

```
MONGODB_URL=mongodb://root:rootpassword@mongodb:27017
MONGODB_DB=auction_db
MONGODB_TIMEOUT=30000
AUCTION_INTERVAL=5m
```

-   `MONGODB_URL`: Connection string for MongoDB.
-   `MONGODB_DB`: The name of the MongoDB database to use.
-   `MONGODB_TIMEOUT`: MongoDB connection timeout in milliseconds.
-   `AUCTION_INTERVAL`: The duration after which an auction will automatically close (e.g., `5m` for 5 minutes, `1h` for 1 hour).

### 3. Start the Services

Navigate to the root of the project and start the services using Docker Compose:

```bash
docker-compose up --build -d
```

This command will:
-   Build the `app` service using the `Dockerfile`.
-   Start the `app` (Go application) and `mongodb` services in detached mode.
-   Create a Docker network and volumes as defined in `docker-compose.yml`.

### 4. Verify Services

You can check the status of your running services with:

```bash
docker-compose ps
```

You should see both `app` and `mongodb` services running.

### 5. Access the Application

The Go application (API) will be accessible on `http://localhost:8080`.

## Stopping the Services

To stop and remove the running Docker containers, networks, and volumes:

```bash
docker-compose down -v
```

This will stop the containers and remove any anonymous volumes attached to them.

## Running Tests

Some tests, particularly those interacting with the database, require a running MongoDB instance. The test suite is configured to automatically manage a dedicated MongoDB container using `docker-compose`.

To run the tests:

1.  **Ensure Docker Compose is running** (or can be started by the tests).
2.  **Execute the tests** from the project root:

    ```bash
    go test -v ./internal/infra/database/auction/...
    ```

    The `TestMain` function in `internal/infra/database/auction/create_auction_test.go` will automatically:
    -   Start the `mongodb_test` service from `docker-compose.yml` before tests run.
    -   Connect the tests to this temporary MongoDB instance.
    -   Tear down the `mongodb_test` service after tests complete.

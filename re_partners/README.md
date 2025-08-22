# Pack Calculator Service

This Go application calculates the optimal number of packs to ship for an order based on a configurable set of pack sizes. It exposes an HTTP API and provides a simple web interface for interaction.

The calculation logic adheres to the following rules in order:
1.  Only whole packs can be sent.
2.  Send the least total number of items that is greater than or equal to the order amount.
3.  Given rule #2 is met, send the fewest number of packs possible.

## Features

-   **Calculate Packs**: Determines the optimal pack combination for a given order size.
-   **Configurable Pack Sizes**: Pack sizes can be updated at runtime via an API endpoint.
-   **HTTP API**: Simple RESTful endpoints for interacting with the service.
-   **Web UI**: A basic web interface to use the calculator and update pack sizes.
-   **Containerized**: Includes a multi-stage `Dockerfile` for a small and secure production image.

## API Endpoints

| Method | Path             | Description                       | Request Body                  | Response Body                               |
|--------|------------------|-----------------------------------|-------------------------------|---------------------------------------------|
| `POST` | `/api/calculate` | Calculates packs for an order.    | `{"items": 501}`              | `{"packs": {"250": 1, "500": 1}}`            |
| `GET`  | `/api/packs`     | Retrieves the current pack sizes. | N/A                           | `{"sizes": [250, 500, 1000, 2000, 5000]}`   |
| `PUT`  | `/api/packs`     | Updates the available pack sizes. | `{"sizes": [100, 200, 300]}`  | `{"message": "Pack sizes updated..."}`      |
| `GET`  | `/`              | Serves the web UI.                | N/A                           | HTML content                                |


## How to Run

### Prerequisites

-   Go (version 1.22 or later)
-   Docker

### Running Locally (without Docker)

1.  Clone the repository.
2.  Navigate to the project's root directory.
3.  Run the application:
    ```sh
    go run ./cmd/server/main.go
    ```
4.  The service will be available at `http://localhost:8080`.

### Running with Docker

This is the recommended method for a consistent environment.

1.  **Build the Docker image:**
    From the project root, run the following command:
    ```sh
    docker build -t pack-calculator .
    ```

2.  **Run the Docker container:**
    ```sh
    docker run -p 8080:8080 pack-calculator
    ```

3.  **Access the application:**
    Once the container is running, open your web browser and navigate to:
    `http://localhost:8080`
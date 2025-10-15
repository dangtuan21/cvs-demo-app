# Healthcare Prescription Management System

A comprehensive RESTful API service for managing prescriptions in a healthcare system, built with Go and PostgreSQL.

## Features

- Patient, Physician, and Drug management
- Prescription creation with role-based validation
- Analytics for top prescribed drugs
- Role-based access control (RBAC)
- Interactive Swagger documentation
- Docker support
- Optimized database queries

## Project Structure

```
backend/
├── main.go            # Application entry point
├── handlers/          # HTTP request handlers
├── middleware/        # RBAC middleware
├── models/           # Data models
├── database/         # Database schemas and migrations
├── docs/            # Swagger documentation
└── docker-compose.yml # Docker compose configuration
```

## Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose (recommended)
- PostgreSQL 14 or higher (if not using Docker)

## Start with Docker

Note: This project uses Git version control at the root level (`cvs-demo-app/`), not in the backend directory.

1. Navigate to the backend directory:
   ```bash
   cd cvs-demo-app/backend
   ```

2. Start the PostgreSQL database:
   ```bash
   docker-compose up -d
   ```

3. Install dependencies and run the application:
   ```bash
   go mod tidy
   go run main.go
   ```

The server will start at `http://localhost:8080` with Swagger UI at `/swagger/index.html`

## Configuration

### Environment Variables

1. Create a `.env` file in the backend directory:
   ```bash
   cp .env.example .env
   ```
   Or create it manually with these variables:
   ```
   POSTGRES_USER=postgres
   POSTGRES_PASSWORD=postgres
   POSTGRES_DB=cvs_demo
   ```

2. Application environment variables:
   - `PORT`: Server port (default: 8080)
   - `DATABASE_URL`: PostgreSQL connection string for development
     - Default with Docker: `postgres://postgres:postgres@localhost:5432/cvs_demo?sslmode=disable`
     - Default without Docker: `postgres://postgres:postgres@localhost:5432/cvs_demo?sslmode=disable`
   - `TEST_DATABASE_URL`: PostgreSQL connection string for tests
     - Default with Docker: `postgres://postgres:postgres@localhost:5434/cvs_demo_test?sslmode=disable`

### Database Configuration

Docker setup includes two databases:

Development Database:
- Host: localhost
- Port: 5432
- Database: cvs_demo
- Username: postgres
- Password: postgres

Test Database:
- Host: localhost
- Port: 5434
- Database: cvs_demo_test
- Username: postgres
- Password: postgres

Note: The database credentials are configured through the `.env` file and used by both the application and Docker Compose.

## Swagger documentation

Swagger UI is available at: `http://localhost:8080/swagger/index.html`

## API Documentation
### Authentication
All endpoints require the `X-Role` header with one of the following values:
- `admin`: Full access to all endpoints
- `physician`: Can create prescriptions for linked patients
- `patient`: Can view own prescriptions in analytics

### Endpoints

#### 1. Create Prescription
```http
POST /prescriptions
X-Role: physician|admin
Content-Type: application/json

{
    "patient_id": 1,
    "physician_id": 1,
    "drug_id": 1,
    "quantity": 30,
    "sig": "Take one tablet daily"
}
```

**Response:**
- 201: Prescription created
- 400: Invalid input
- 403: Unauthorized access
- 500: Server error

#### 2. Get Top Drugs Analytics
```http
GET /analytics/top-drugs?from=10/14/2025&to=10/14/2025&limit=10
X-Role: admin|physician|patient
```

Parameters:
- `from`: Start date (mm/dd/yyyy format, optional)
- `to`: End date (mm/dd/yyyy format, optional)
- `limit`: Maximum number of results (default: 10)

**Response:**
- 200: Success
- 400: Invalid parameters
- 403: Unauthorized access
- 500: Server error

## Development

### Running Tests
```bash
# Run tests
go test ./...
```

Note: Tests use a separate database (cvs_demo_test) on port 5434 to ensure they don't affect the development database. The test suite automatically cleans up the test data before each test to ensure consistent test execution.

### Regenerate Swagger Documentation
```bash
swag init -g main.go
```

## Database Schema

The system uses the following tables:
- `patients`: Patient records
- `physicians`: Physician information
- `drugs`: Drug catalog
- `prescriptions`: Prescription records
- `physician_patients`: Many-to-many relationship between physicians and patients

### Indexes
- `idx_prescriptions_created_at`: Optimizes date range queries
- `idx_prescriptions_drug_id`: Improves drug analytics performance
- `idx_physician_patients_patient_id`: Speeds up patient-physician relationship lookups

## Security and Access Control

### Role-Based Access (RBAC)
1. Admin Role:
   - Full access to all endpoints
   - Unrestricted analytics view

2. Physician Role:
   - Can create prescriptions only for linked patients
   - Can view analytics for their prescriptions

3. Patient Role:
   - Cannot create prescriptions
   - Can view analytics limited to their own prescriptions

## Error Handling

The API returns appropriate HTTP status codes and descriptive messages:
- 200: Success
- 201: Resource created
- 400: Bad request - Invalid input
- 401: Unauthorized - Missing role
- 403: Forbidden - Invalid role or unauthorized access
- 500: Internal server error
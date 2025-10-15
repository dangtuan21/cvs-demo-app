# Healthcare Prescription Management System

A full-stack application for managing healthcare prescriptions with role-based access control, built with Go (backend) and React (frontend).

## Project Structure

```
cvs-demo-app/
├── backend/              # Go backend service
│   ├── handlers/        # HTTP request handlers
│   ├── middleware/      # RBAC middleware
│   ├── models/         # Data models
│   ├── database/       # Database schemas and migrations
│   └── docs/          # Swagger documentation
├── frontend/
│   └── cvs-demo-web/   # React frontend application
```

## Prerequisites

### Backend Requirements
- Go 1.21 or higher
- PostgreSQL 14 or higher
- Docker and Docker Compose (recommended)

### Frontend Requirements
- Node.js 16.x or higher
- npm or yarn

## Quick Start

### 1. Start Backend Services

#### Step 1. Navigate to the backend directory:
```bash
cd backend
```

#### Step 2. Create environment file:
```bash
cp .env.example .env
```

Default configuration:
```
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=cvs_demo
```

#### Step 3. Start PostgreSQL containers using Docker:
```bash
docker-compose up -d
```

This creates:
- Development database: `cvs_demo` on port 5432
- Test database: `cvs_demo_test` on port 5434

#### Step 4. Initialize the databases with schema and seed data:
```bash
bash database/initdbs.sh
```

#### Step 5. Start the backend server:
```bash
go mod tidy
go run main.go
```

The backend server will start at `http://localhost:8080`

#### Step 6. Swagger API Documentation

Swagger UI is available at: `http://localhost:8080/swagger/index.html`

##### Test analytics endpoint:
```bash
# As admin (no user_id needed)
curl -X 'GET' 'http://localhost:8080/analytics/top-drugs?limit=10' \
  -H 'accept: application/json' \
  -H 'X-Role: admin'

# Response example:
[
  {
    "drug_id": 2,
    "drug_name": "Amoxicillin",
    "prescriptions_count": 2,
    "total_quantity": 51
  },
  ...
]
```
You can test with other roles: physician, patient with appropriate **user_id**

##### Test create prescription:
```http
POST /prescriptions
Headers:
  X-Role: physician|admin
Content-Type: application/json

{
    "patient_id": 5,     # John Doe (patient1)
    "physician_id": 3,   # Dr. Smith (physician1)
    "drug_id": 1,        # Aspirin
    "quantity": 30,
    "sig": "Take one tablet daily"
}
```

You can test with other roles: physician, patient with appropriate **physician_id** and **patient_id** (make sure to have their relationship valid)

For more detail, quickly refer to **physician_patients** table 
```
physician_patients (physician_id, patient_id) 
    (3, 5),  -- Dr. Smith (physician1) - John Doe (patient1)
    (3, 6),  -- Dr. Smith (physician1) - Jane Smith (patient2)
    (4, 5),  -- Dr. Johnson (physician2) - John Doe (patient1)
    (4, 6);  -- Dr. Johnson (physician2) - Jane Smith (patient2)
```

### 2. Start Frontend Application

#### Step 1. Navigate to the frontend directory:
```bash
cd frontend/cvs-demo-web
```

#### Step 2. Install dependencies:
```bash
npm install
# or
yarn install
```

#### Step 3. Start the development server:
```bash
npm run dev
# or
yarn dev
```

The frontend application will start at `http://localhost:5173`

#### Step 4. Test Users

The application comes with predefined test users:

##### Admins
- Username: admin1
- Username: admin2

##### Physicians
- Username: physician1 (Dr. Smith)
- Username: physician2 (Dr. Johnson)

##### Patients
- Username: patient1 (John Doe)
- Username: patient2 (Jane Smith)

*Note: For testing purposes, any password is Ok.*

## Features

### Backend
- RESTful API with Go
- Role-based access control (RBAC)
- PostgreSQL database
- Swagger documentation
- Docker support
- Optimized database queries

### Frontend
- React with TypeScript
- Interactive analytics dashboard
- Role-based UI
- Date range filtering
- Responsive design
- Accessibility features


## Key Endpoints
- The call from FrontEnd to Backend is **real**, not **mock**
- Analytics endpoint (`/analytics/top-drugs`):
  - Admin role: No user_id required, sees all data
  - Physician/Patient roles: Requires user_id parameter
- Migration in compose. This requirement is not clear enough so I defer it ;-)


## Development

### Backend Development

Run tests:
```bash
cd backend
go test ./...
```

Regenerate Swagger docs:
```bash
swag init -g main.go
```

### Frontend Development

Run development server:
```bash
cd frontend/cvs-demo-web
npm run dev
```

Build for production:
```bash
npm run build
```

## Troubleshooting

1. Database Connection Issues
   - Verify PostgreSQL containers are running: `docker ps`
   - Check database logs: `docker-compose logs`
   - Ensure correct database credentials in `.env`

2. Frontend API Connection
   - Verify backend is running on port 8080
   - Check CORS settings in backend
   - Verify API endpoints in frontend code

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## License

MIT License
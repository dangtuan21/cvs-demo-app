package handlers_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/SelfMadeEngineerCode/cvs-demo-app/backend/handlers"
	"github.com/SelfMadeEngineerCode/cvs-demo-app/backend/models"
	_ "github.com/lib/pq"
)

var testDB *sql.DB

func cleanTestData(t *testing.T) {
	_, err := testDB.Exec(`
		TRUNCATE TABLE prescriptions CASCADE;
		TRUNCATE TABLE physician_patients CASCADE;
		TRUNCATE TABLE physicians CASCADE;
		TRUNCATE TABLE patients CASCADE;
		TRUNCATE TABLE drugs CASCADE;
	`)
	if err != nil {
		t.Fatalf("Failed to clean test data: %v", err)
	}
}

func TestMain(m *testing.M) {
	// Setup test database connection
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		// Use a separate test database
		dbURL = "postgres://postgres:postgres@localhost:5434/cvs_demo_test?sslmode=disable"
	}

	var err error
	testDB, err = sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to test database: %v", err)
	}
	defer testDB.Close()

	// Run tests
	code := m.Run()

	os.Exit(code)
}

func TestGetTopDrugs(t *testing.T) {
	cleanTestData(t)

	var err error
	// Insert test data directly
	_, err = testDB.Exec(`
		INSERT INTO drugs (id, name, description) VALUES 
		(1, 'Test Drug 1', 'Test Description 1'),
		(2, 'Test Drug 2', 'Test Description 2');

		INSERT INTO patients (id, name, dob) VALUES 
		(1, 'Test Patient 1', '1990-01-01'),
		(2, 'Test Patient 2', '1990-01-01');

		INSERT INTO physicians (id, name, specialty) VALUES 
		(1, 'Test Physician 1', 'General');

		INSERT INTO physician_patients (physician_id, patient_id) VALUES 
		(1, 1),
		(1, 2);
		
		INSERT INTO prescriptions (drug_id, physician_id, patient_id, quantity, sig, created_at) VALUES 
		(1, 1, 1, 30, 'Test sig 1', '2024-12-01 00:00:00'),
		(1, 1, 2, 30, 'Test sig 2', '2024-12-01 00:00:00'),
		(2, 1, 1, 30, 'Test sig 3', '2024-12-01 00:00:00');
	`)
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}

	tests := []struct {
		name          string
		role          string
		userID        int
		from          string
		to            string
		limit         string
		expectedCode  int
		expectedCount int
	}{
		{
			name:          "Valid admin request",
			role:          "admin",
			from:          "10/14/2024",
			to:            "10/14/2025",
			limit:         "10",
			expectedCode:  http.StatusOK,
			expectedCount: 2, // Should see all drugs
		},
		{
			name:          "Patient can only see their prescriptions",
			role:          "patient",
			userID:        1, // Patient 1
			from:          "10/14/2024",
			to:            "10/14/2025",
			limit:         "10",
			expectedCode:  http.StatusOK,
			expectedCount: 2, // Should only see drugs prescribed to them
		},
		{
			name:          "Physician can only see their prescriptions",
			role:          "physician",
			userID:        1, // Physician 1
			from:          "10/14/2024",
			to:            "10/14/2025",
			limit:         "10",
			expectedCode:  http.StatusOK,
			expectedCount: 2, // Should only see drugs they prescribed
		},
		{
			name:          "Invalid date format",
			role:          "admin",
			from:          "invalid-date",
			to:            "10/14/2025",
			limit:         "10",
			expectedCode:  http.StatusBadRequest,
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", "/analytics/top-drugs", nil)
			if err != nil {
				t.Fatal(err)
			}

			q := req.URL.Query()
			q.Add("from", tt.from)
			q.Add("to", tt.to)
			q.Add("limit", tt.limit)
			// Add user_id for patient and physician roles
			if tt.role == "patient" || tt.role == "physician" {
				q.Add("user_id", strconv.Itoa(tt.userID))
				log.Printf("Adding user_id=%d for role %s\n", tt.userID, tt.role)
			}
			req.URL.RawQuery = q.Encode()
			log.Printf("Final URL: %s\n", req.URL.String())

			req.Header.Set("X-Role", tt.role)
			rr := httptest.NewRecorder()

			// Create handler with test DB
			h := handlers.NewHandler(testDB)
			ctx := context.WithValue(req.Context(), "role", tt.role)
			// Add user_id for patient and physician roles

			h.GetTopDrugs(rr, req.WithContext(ctx))

			if status := rr.Code; status != tt.expectedCode {
				t.Errorf("handler returned wrong status code: got %v want %v",
					status, tt.expectedCode)
			}

			if tt.expectedCode == http.StatusOK {
				var response []models.TopDrugAnalytics
				if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
					t.Fatal(err)
				}

				if len(response) != tt.expectedCount {
					t.Errorf("handler returned wrong number of items: got %v want %v",
						len(response), tt.expectedCount)
				}
			}
		})
	}
}

func TestCreatePrescription(t *testing.T) {
	cleanTestData(t)

	var err error
	// Insert test data directly
	_, err = testDB.Exec(`
		INSERT INTO drugs (id, name, description) VALUES 
		(1, 'Test Drug 1', 'Test Description 1');

		INSERT INTO patients (id, name, dob) VALUES 
		(1, 'Test Patient 1', '1990-01-01'),
		(2, 'Test Patient 2', '1990-01-01');

		INSERT INTO physicians (id, name, specialty) VALUES 
		(1, 'Test Physician 1', 'General'),
		(2, 'Test Physician 2', 'Specialist');

		INSERT INTO physician_patients (physician_id, patient_id) VALUES 
		(1, 1); -- Only physician 1 is linked to patient 1
	`)
	if err != nil {
		t.Fatalf("Failed to set up test data: %v", err)
	}

	tests := []struct {
		name         string
		role         string
		physicianID  int
		prescription models.PrescriptionRequest
		expectedCode int
	}{
		{
			name:        "Valid prescription by authorized physician",
			role:        "physician",
			physicianID: 1,
			prescription: models.PrescriptionRequest{
				PatientID:   1,
				PhysicianID: 1,
				DrugID:      1,
				Quantity:    30,
				Sig:         "Take one tablet daily",
			},
			expectedCode: http.StatusCreated,
		},
		{
			name:        "Unauthorized physician (not linked to patient)",
			role:        "physician",
			physicianID: 2,
			prescription: models.PrescriptionRequest{
				PatientID:   1,
				PhysicianID: 2,
				DrugID:      1,
				Quantity:    30,
				Sig:         "Take one tablet daily",
			},
			expectedCode: http.StatusForbidden,
		},
		{
			name:        "Patient role cannot create prescription",
			role:        "patient",
			physicianID: 1,
			prescription: models.PrescriptionRequest{
				PatientID:   1,
				PhysicianID: 1,
				DrugID:      1,
				Quantity:    30,
				Sig:         "Take one tablet daily",
			},
			expectedCode: http.StatusForbidden,
		},
		{
			name:        "Invalid quantity",
			role:        "physician",
			physicianID: 1,
			prescription: models.PrescriptionRequest{
				PatientID:   1,
				PhysicianID: 1,
				DrugID:      1,
				Quantity:    -1,
				Sig:         "Take one tablet daily",
			},
			expectedCode: http.StatusBadRequest,
		},
		{
			name:        "Missing required field (sig)",
			role:        "physician",
			physicianID: 1,
			prescription: models.PrescriptionRequest{
				PatientID:   1,
				PhysicianID: 1,
				DrugID:      1,
				Quantity:    30,
				Sig:         "",
			},
			expectedCode: http.StatusBadRequest,
		},
		{
			name:        "Admin can create prescription",
			role:        "admin",
			physicianID: 1,
			prescription: models.PrescriptionRequest{
				PatientID:   1,
				PhysicianID: 1,
				DrugID:      1,
				Quantity:    30,
				Sig:         "Take one tablet daily",
			},
			expectedCode: http.StatusCreated,
		},
		{
			name:        "Non-existent drug ID",
			role:        "physician",
			physicianID: 1,
			prescription: models.PrescriptionRequest{
				PatientID:   1,
				PhysicianID: 1,
				DrugID:      999,
				Quantity:    30,
				Sig:         "Take one tablet daily",
			},
			expectedCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Convert prescription to JSON
			body, err := json.Marshal(tt.prescription)
			if err != nil {
				t.Fatalf("Failed to marshal prescription: %v", err)
			}

			// Create request
			req, err := http.NewRequest("POST", "/prescriptions", bytes.NewBuffer(body))
			if err != nil {
				t.Fatal(err)
			}

			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Role", tt.role)
			rr := httptest.NewRecorder()

			// Create handler with test DB
			h := handlers.NewHandler(testDB)
			ctx := context.WithValue(req.Context(), "role", tt.role)
			h.CreatePrescription(rr, req.WithContext(ctx))

			if status := rr.Code; status != tt.expectedCode {
				t.Errorf("handler returned wrong status code: got %v want %v, body: %v",
					status, tt.expectedCode, rr.Body.String())
			}

			// For successful creation, verify the prescription was actually created
			if tt.expectedCode == http.StatusCreated {
				var created bool
				err := testDB.QueryRow(`
					SELECT EXISTS(
						SELECT 1 FROM prescriptions 
						WHERE patient_id = $1 
						AND physician_id = $2 
						AND drug_id = $3
						AND quantity = $4
						AND sig = $5
					)`,
					tt.prescription.PatientID,
					tt.prescription.PhysicianID,
					tt.prescription.DrugID,
					tt.prescription.Quantity,
					tt.prescription.Sig,
				).Scan(&created)

				if err != nil {
					t.Fatalf("Failed to verify prescription creation: %v", err)
				}

				if !created {
					t.Error("Prescription was not created in database")
				}
			}
		})
	}
}

package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SelfMadeEngineerCode/cvs-demo-app/backend/internal/handlers"
	"github.com/SelfMadeEngineerCode/cvs-demo-app/backend/internal/models"
)

func TestGetTopDrugs(t *testing.T) {
	tests := []struct {
		name          string
		role          string
		from          string
		to            string
		limit         string
		expectedCode  int
		expectedCount int
	}{
		{
			name:          "Valid admin request",
			role:          "admin",
			from:          time.Now().AddDate(0, -1, 0).Format(time.RFC3339),
			to:            time.Now().Format(time.RFC3339),
			limit:         "10",
			expectedCode:  http.StatusOK,
			expectedCount: 3,
		},
		{
			name:          "Invalid date format",
			role:          "admin",
			from:          "invalid-date",
			to:            time.Now().Format(time.RFC3339),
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
			req.URL.RawQuery = q.Encode()

			req.Header.Set("X-Role", tt.role)
			rr := httptest.NewRecorder()

			// Create handler with test DB
			h := handlers.NewHandler(testDB)
			ctx := context.WithValue(req.Context(), "role", tt.role)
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

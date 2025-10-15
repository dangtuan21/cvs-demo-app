package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/SelfMadeEngineerCode/cvs-demo-app/backend/common"
	"github.com/SelfMadeEngineerCode/cvs-demo-app/backend/models"
)

// DB interface to allow both *sql.DB and *sql.Tx
type DB interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
	Query(query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(query string, args ...interface{}) *sql.Row
}

type Handler struct {
	db DB
}

func NewHandler(db DB) *Handler {
	return &Handler{db: db}
}

// CreatePrescription godoc
// @Summary Create a new prescription
// @Description Create a new prescription with the provided details
// @Tags prescriptions
// @Accept json
// @Produce json
// @Param X-Role header string true "User role (admin or physician only)" Enums(admin,physician) default(physician)
// @Param prescription body models.PrescriptionRequest true "Prescription information"
// @Success 201 {object} models.Prescription
// @Failure 400 {object} map[string]string "Bad request - Invalid input"
// @Failure 403 {object} map[string]string "Forbidden - Invalid role or unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /prescriptions [post]
// @Security RoleAuth
func (h *Handler) CreatePrescription(w http.ResponseWriter, r *http.Request) {
	role := common.Role(r.Context().Value("role").(string))
	if role == common.RolePatient {
		http.Error(w, "Patients cannot create prescriptions", http.StatusForbidden)
		return
	}

	var request models.PrescriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validate required fields and values
	if request.PatientID <= 0 || request.PhysicianID <= 0 ||
		request.DrugID <= 0 || request.Quantity <= 0 || request.Sig == "" {
		http.Error(w, "Invalid or missing required fields", http.StatusBadRequest)
		return
	}

	// Verify patient exists
	var patientExists bool
	err := h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM patients WHERE id = $1)", request.PatientID).Scan(&patientExists)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if !patientExists {
		http.Error(w, "Patient not found", http.StatusBadRequest)
		return
	}

	// Verify physician exists
	var physicianExists bool
	err = h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM physicians WHERE id = $1)", request.PhysicianID).Scan(&physicianExists)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if !physicianExists {
		http.Error(w, "Physician not found", http.StatusBadRequest)
		return
	}

	// Verify drug exists
	var drugExists bool
	err = h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM drugs WHERE id = $1)", request.DrugID).Scan(&drugExists)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if !drugExists {
		http.Error(w, "Drug not found", http.StatusBadRequest)
		return
	} // For physicians, verify they can prescribe to this patient
	if role == common.RolePhysician {
		var exists bool
		err := h.db.QueryRow(
			"SELECT EXISTS(SELECT 1 FROM physician_patients WHERE physician_id = $1 AND patient_id = $2)",
			request.PhysicianID, request.PatientID,
		).Scan(&exists)

		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		if !exists {
			http.Error(w, "Physician not authorized for this patient", http.StatusForbidden)
			return
		}
	}

	// Create prescription object
	prescription := models.Prescription{
		PatientID:   request.PatientID,
		PhysicianID: request.PhysicianID,
		DrugID:      request.DrugID,
		Quantity:    request.Quantity,
		Sig:         request.Sig,
		CreatedAt:   time.Now(),
	}

	// Insert prescription
	var id int
	err = h.db.QueryRow(`
        INSERT INTO prescriptions (patient_id, physician_id, drug_id, quantity, sig, created_at)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id
    `, prescription.PatientID, prescription.PhysicianID, prescription.DrugID,
		prescription.Quantity, prescription.Sig, prescription.CreatedAt).Scan(&id)

	if err != nil {
		http.Error(w, "Error creating prescription", http.StatusInternalServerError)
		return
	}

	prescription.ID = id
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(prescription)
}

// GetTopDrugs godoc
// @Summary Get top prescribed drugs
// @Description Get analytics for top prescribed drugs within a date range
// @Tags analytics
// @Accept json
// @Produce json
// @Param X-Role header string true "User role (admin can see all, physician/patient see their own)" Enums(admin,physician,patient) default(admin)
// @Param user_id query integer false "Filter results by user ID (Required for physician/patient roles)"
// @Param from query string false "Start date (mm/dd/yyyy). If not provided, no lower bound" example:"10/14/2025"
// @Param to query string false "End date (mm/dd/yyyy). If not provided, current date" example:"10/14/2025"
// @Param limit query integer false "Number of results" minimum(1) default(10)
// @Success 200 {array} models.TopDrugAnalytics
// @Failure 400 {object} map[string]string "Bad request - Invalid parameters"
// @Failure 403 {object} map[string]string "Forbidden - Invalid role"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /analytics/top-drugs [get]
// @Security RoleAuth
func (h *Handler) GetTopDrugs(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	limitStr := r.URL.Query().Get("limit")

	var from time.Time
	var to time.Time

	// Helper function to parse date in mm/dd/yyyy format
	parseDate := func(dateStr string) (time.Time, error) {
		if dateStr == "" {
			return time.Time{}, nil
		}
		return time.Parse("01/02/2006", dateStr)
	}

	// Set default date range if not provided
	if fromStr == "" {
		from = time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC) // Beginning of time
	} else {
		parsedFrom, err := parseDate(fromStr)
		if err != nil {
			http.Error(w, "Invalid 'from' date format. Please use mm/dd/yyyy", http.StatusBadRequest)
			return
		}
		from = parsedFrom
	}

	if toStr == "" {
		to = time.Now() // Current time
	} else {
		parsedTo, err := parseDate(toStr)
		if err != nil {
			http.Error(w, "Invalid 'to' date format. Please use mm/dd/yyyy", http.StatusBadRequest)
			return
		}
		// Set the time to end of day for the 'to' date
		to = parsedTo.Add(24 * time.Hour).Add(-time.Second)
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10 // Default limit
	}

	role := common.Role(r.Context().Value("role").(string))
	var query string
	var args []interface{}

	// Base query
	query = `
        SELECT d.id, d.name, COUNT(*) as prescriptions_count, SUM(p.quantity) as total_quantity
        FROM prescriptions p
        JOIN drugs d ON p.drug_id = d.id
        WHERE p.created_at BETWEEN $1 AND $2
    `
	args = append(args, from, to)

	// Add role-specific filters
	if role == common.RolePatient || role == common.RolePhysician {
		userIDStr := r.URL.Query().Get("user_id")
		userID, err := strconv.Atoi(userIDStr)
		if err != nil || userID <= 0 {
			http.Error(w, "user_id is required for patient and physician roles", http.StatusBadRequest)
			return
		}

		if role == common.RolePatient {
			query += " AND p.patient_id = $3"
			args = append(args, userID)
		} else {
			query += " AND p.physician_id = $3"
			args = append(args, userID)
		}
	}

	// Complete the query
	query += `
        GROUP BY d.id, d.name
        ORDER BY prescriptions_count DESC, total_quantity DESC
        LIMIT $` + strconv.Itoa(len(args)+1)
	args = append(args, limit)

	rows, err := h.db.Query(query, args...)
	if err != nil {
		http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var results []models.TopDrugAnalytics
	for rows.Next() {
		var result models.TopDrugAnalytics
		if err := rows.Scan(&result.DrugID, &result.DrugName, &result.PrescriptionsCount, &result.TotalQty); err != nil {
			http.Error(w, "Error scanning results", http.StatusInternalServerError)
			return
		}
		results = append(results, result)
	}

	json.NewEncoder(w).Encode(results)
}

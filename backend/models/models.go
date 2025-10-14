package models

import "time"

type Patient struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	DOB       time.Time `json:"dob"`
	CreatedAt time.Time `json:"created_at"`
}

type Physician struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Specialty string    `json:"specialty"`
	CreatedAt time.Time `json:"created_at"`
}

type Drug struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type Prescription struct {
	ID          int       `json:"id"`
	PatientID   int       `json:"patient_id"`
	PhysicianID int       `json:"physician_id"`
	DrugID      int       `json:"drug_id"`
	Quantity    int       `json:"quantity"`
	Sig         string    `json:"sig"`
	CreatedAt   time.Time `json:"created_at"`
}

type TopDrugAnalytics struct {
	DrugID             int    `json:"drug_id"`
	DrugName           string `json:"drug_name"`
	PrescriptionsCount int    `json:"prescriptions_count"`
	TotalQty           int    `json:"total_quantity"`
}

// PrescriptionRequest represents the request body for creating a prescription
type PrescriptionRequest struct {
	PatientID   int    `json:"patient_id" example:"1"`
	PhysicianID int    `json:"physician_id" example:"1"`
	DrugID      int    `json:"drug_id" example:"1"`
	Quantity    int    `json:"quantity" example:"30"`
	Sig         string `json:"sig" example:"Take one tablet daily"`
}

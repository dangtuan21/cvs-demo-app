-- schema.sql
CREATE TABLE patients (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    dob DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE physicians (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    specialty VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE drugs (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE physician_patients (
    physician_id INTEGER REFERENCES physicians(id),
    patient_id INTEGER REFERENCES patients(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (physician_id, patient_id)
);

CREATE TABLE prescriptions (
    id SERIAL PRIMARY KEY,
    patient_id INTEGER REFERENCES patients(id),
    physician_id INTEGER REFERENCES physicians(id),
    drug_id INTEGER REFERENCES drugs(id),
    quantity INTEGER NOT NULL,
    sig TEXT NOT NULL, -- Signatura (instructions)
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_physician_patient
        FOREIGN KEY (physician_id, patient_id)
        REFERENCES physician_patients(physician_id, patient_id)
);

-- Indexes for better query performance
CREATE INDEX idx_prescriptions_created_at ON prescriptions(created_at);
CREATE INDEX idx_prescriptions_drug_id ON prescriptions(drug_id);
CREATE INDEX idx_physician_patients_patient_id ON physician_patients(patient_id);

-- Sample seed data matching frontend users
INSERT INTO patients (id, name, dob) VALUES
    (5, 'John Doe', '1980-01-01'),    -- patient1 (ID: 5)
    (6, 'Jane Smith', '1990-05-15');  -- patient2 (ID: 6)

INSERT INTO physicians (id, name, specialty) VALUES
    (3, 'Dr. Smith', 'General Practice'),    -- physician1 (ID: 3)
    (4, 'Dr. Johnson', 'Cardiology');        -- physician2 (ID: 4)

INSERT INTO drugs (name, description) VALUES
    ('Aspirin', 'Pain reliever'),
    ('Amoxicillin', 'Antibiotic'),
    ('Lisinopril', 'Blood pressure medication');

-- Set up physician-patient relationships
INSERT INTO physician_patients (physician_id, patient_id) VALUES
    (3, 5),  -- Dr. Smith (physician1) - John Doe (patient1)
    (3, 6),  -- Dr. Smith (physician1) - Jane Smith (patient2)
    (4, 5),  -- Dr. Johnson (physician2) - John Doe (patient1)
    (4, 6);  -- Dr. Johnson (physician2) - Jane Smith (patient2)

-- Add some sample prescriptions
INSERT INTO prescriptions (patient_id, physician_id, drug_id, quantity, sig, created_at) VALUES
    (5, 3, 1, 30, 'Take one tablet weekly', '2025-09-25'),        -- John Doe prescribed by Dr. Smith
    (6, 3, 2, 21, 'Take three times quarterly', '2025-09-25'),    -- Jane Smith prescribed by Dr. Smith
    (5, 4, 3, 60, 'Take twice daily', '2025-09-25');             -- John Doe prescribed by Dr. Johnson
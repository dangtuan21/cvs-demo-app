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

-- Sample seed data
INSERT INTO patients (name, dob) VALUES
    ('John Doe', '1980-01-01'),
    ('Jane Smith', '1990-05-15');

INSERT INTO physicians (name, specialty) VALUES
    ('Dr. Brown', 'General Practice'),
    ('Dr. Wilson', 'Cardiology');

INSERT INTO drugs (name, description) VALUES
    ('Aspirin', 'Pain reliever'),
    ('Amoxicillin', 'Antibiotic'),
    ('Lisinopril', 'Blood pressure medication');

INSERT INTO physician_patients (physician_id, patient_id) VALUES
    (1, 1),
    (1, 2),
    (2, 1);
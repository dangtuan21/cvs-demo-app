#!/bin/bash

# Text colors
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}Testing Prescription Management API${NC}\n"

BASE_URL="http://localhost:8080"

echo -e "${BLUE}=== READ OPERATIONS (Initial State) ===${NC}\n"

# Test Case 1: Admin can view all prescriptions
echo -e "${BLUE}Test Case 1: Admin viewing all prescriptions${NC}"
curl "${BASE_URL}/analytics/top-drugs?limit=10" \
  -H "X-Role: admin"
echo -e "\n"

# Test Case 2: Patient can only view their prescriptions
echo -e "${BLUE}Test Case 2: Patient viewing their prescriptions${NC}"
curl "${BASE_URL}/analytics/top-drugs?limit=10&user_id=1" \
  -H "X-Role: patient"
echo -e "\n"

# Test Case 3: Patient trying to view another patient's prescriptions
echo -e "${BLUE}Test Case 3: Patient trying to view another patient's prescriptions${NC}"
curl "${BASE_URL}/analytics/top-drugs?limit=10&user_id=2" \
  -H "X-Role: patient"
echo -e "\n"

# Test Case 4: Physician viewing their prescriptions
echo -e "${BLUE}Test Case 4: Physician viewing their prescriptions${NC}"
curl "${BASE_URL}/analytics/top-drugs?limit=10&user_id=1" \
  -H "X-Role: physician"
echo -e "\n"

# Test Case 5: Physician viewing with date range
echo -e "${BLUE}Test Case 5: Physician viewing with date range${NC}"
curl "${BASE_URL}/analytics/top-drugs?from=01/01/2024&to=12/31/2024&limit=10&user_id=1" \
  -H "X-Role: physician"
echo -e "\n"

echo -e "${BLUE}=== WRITE OPERATIONS ===${NC}\n"

# Test Case 6: Admin can create prescriptions (Should return 201)
echo -e "${BLUE}Test Case 6: Admin creating a prescription${NC}"
curl -X POST "${BASE_URL}/prescriptions" \
  -H "Content-Type: application/json" \
  -H "X-Role: admin" \
  -d '{
    "patient_id": 1,
    "physician_id": 1,
    "drug_id": 1,
    "quantity": 30,
    "sig": "Take one tablet daily"
  }'
echo -e "\n"

# Test Case 7: Patient cannot create prescriptions (Should return 403)
echo -e "${BLUE}Test Case 7: Patient attempting to create a prescription (should fail)${NC}"
curl -X POST "${BASE_URL}/prescriptions" \
  -H "Content-Type: application/json" \
  -H "X-Role: patient" \
  -d '{
    "patient_id": 1,
    "physician_id": 1,
    "drug_id": 1,
    "quantity": 30,
    "sig": "Take one tablet daily"
  }'
echo -e "\n"

# Test Case 8: Physician can create prescription for linked patient (Should return 201)
echo -e "${BLUE}Test Case 8: Physician creating prescription for linked patient${NC}"
curl -X POST "${BASE_URL}/prescriptions" \
  -H "Content-Type: application/json" \
  -H "X-Role: physician" \
  -d '{
    "patient_id": 1,
    "physician_id": 1,
    "drug_id": 1,
    "quantity": 30,
    "sig": "Take one tablet daily"
  }'
echo -e "\n"

# Test Case 9: Physician cannot create prescription for unlinked patient (Should return 403)
echo -e "${BLUE}Test Case 9: Physician creating prescription for unlinked patient (should fail)${NC}"
curl -X POST "${BASE_URL}/prescriptions" \
  -H "Content-Type: application/json" \
  -H "X-Role: physician" \
  -d '{
    "patient_id": 2,
    "physician_id": 2,
    "drug_id": 1,
    "quantity": 30,
    "sig": "Take one tablet daily"
  }'
echo -e "\n"

echo -e "${BLUE}=== READ OPERATIONS (After Updates) ===${NC}\n"

# Test Case 10: Admin viewing updated prescriptions
echo -e "${BLUE}Test Case 10: Admin viewing updated prescriptions${NC}"
curl "${BASE_URL}/analytics/top-drugs?limit=10" \
  -H "X-Role: admin"
echo -e "\n"

# Test Case 11: Patient viewing their updated prescriptions
echo -e "${BLUE}Test Case 11: Patient viewing their updated prescriptions${NC}"
curl "${BASE_URL}/analytics/top-drugs?limit=10&user_id=1" \
  -H "X-Role: patient"
echo -e "\n"

# Test Case 12: Physician viewing their updated prescriptions
echo -e "${BLUE}Test Case 12: Physician viewing their updated prescriptions${NC}"
curl "${BASE_URL}/analytics/top-drugs?limit=10&user_id=1" \
  -H "X-Role: physician"
echo -e "\n"

echo -e "${BLUE}=== VALIDATION TESTS ===${NC}\n"

# Test Case 13: Invalid prescription (negative quantity, should return 400)
echo -e "${BLUE}Test Case 13: Invalid prescription with negative quantity (should fail)${NC}"
curl -X POST "${BASE_URL}/prescriptions" \
  -H "Content-Type: application/json" \
  -H "X-Role: physician" \
  -d '{
    "patient_id": 1,
    "physician_id": 1,
    "drug_id": 1,
    "quantity": -1,
    "sig": "Take one tablet daily"
  }'
echo -e "\n"

# Test Case 14: Invalid prescription (missing sig, should return 400)
echo -e "${BLUE}Test Case 14: Invalid prescription with missing sig (should fail)${NC}"
curl -X POST "${BASE_URL}/prescriptions" \
  -H "Content-Type: application/json" \
  -H "X-Role: physician" \
  -d '{
    "patient_id": 1,
    "physician_id": 1,
    "drug_id": 1,
    "quantity": 30,
    "sig": ""
  }'
echo -e "\n"

# Test Case 15: Invalid drug ID (should return 400)
echo -e "${BLUE}Test Case 15: Invalid prescription with non-existent drug (should fail)${NC}"
curl -X POST "${BASE_URL}/prescriptions" \
  -H "Content-Type: application/json" \
  -H "X-Role: physician" \
  -d '{
    "patient_id": 1,
    "physician_id": 1,
    "drug_id": 999,
    "quantity": 30,
    "sig": "Take one tablet daily"
  }'
echo -e "\n"

echo -e "${BLUE}Test Cases Complete${NC}"
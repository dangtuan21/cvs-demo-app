# Healthcare Prescription Management Frontend

A React-based frontend application for the Healthcare Prescription Management System, built with TypeScript and Vite.

## Features

- Role-based authentication (Admin, Physician, Patient)
- Prescription analytics with interactive charts
- Responsive design
- Real-time data filtering
- Date range selection for analytics
- Role-based data access control

## Prerequisites

- Node.js 16.x or higher
- npm or yarn
- Backend server running on http://localhost:8080

## Quick Start

1. Install dependencies:
   ```bash
   npm install
   # or
   yarn install
   ```

2. Start the development server:
   ```bash
   npm run dev
   # or
   yarn dev
   ```

The application will start at `http://localhost:5173`

## Test Users

The application comes with predefined test users:

### Administrators
- Username: admin1
- Username: admin2

### Physicians
- Username: physician1 (Dr. Smith)
- Username: physician2 (Dr. Johnson)

### Patients
- Username: patient1 (John Doe)
- Username: patient2 (Jane Smith)

*Note: For testing purposes, no password is required.*

## Accessibility Features

The application follows WCAG 2.1 guidelines with the following implementations:

1. ARIA Labels and Roles
   - Proper ARIA labels for all form controls
   - Semantic HTML with ARIA roles for regions and landmarks
   - Clear error messaging with `role="alert"`
   - Live regions for dynamic content updates

2. Keyboard Navigation
   - Logical tab order
   - Focus management for form controls
   - Keyboard-accessible date inputs and filters

3. Screen Reader Support
   - Descriptive labels for charts and tables
   - Hidden captions for data tables
   - Meaningful alt text and ARIA labels

4. Visual Considerations
   - High contrast text
   - Clear visual hierarchy
   - Consistent focus indicators

## Features in Detail

### 1. Authentication
- Role-based access control
- Persistent sessions using localStorage
- Role-specific UI elements and routes

### 2. Analytics Dashboard
- Interactive bar charts using Recharts
- Filterable by date range
- Top prescribed drugs analysis
- Role-specific data views:
  - Admins: All prescriptions
  - Physicians: Their patients' prescriptions
  - Patients: Their own prescriptions

### 3. Data Filtering
- Date range selection (mm/dd/yyyy format)
- Results limit selection (5, 10, or 20)
- Real-time updates

## Development

### Key Technologies

- React 18
- TypeScript
- Vite
- Recharts
- Styled Components

## Security Considerations

1. Role-based access control (RBAC)
   - Admin: Full access
   - Physician: Access to their patients' data
   - Patient: Access to their own data

2. API Security
   - Role header validation
   - User ID validation for patients/physicians


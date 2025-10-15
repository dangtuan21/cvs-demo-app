import type { User } from '../types/types';

export enum Role {
  ADMIN = 'admin',
  PHYSICIAN = 'physician',
  PATIENT = 'patient',
}

export interface UserData extends User {
  username: string;
}

export const USERS: UserData[] = [
  { id: 1, username: 'admin1', role: Role.ADMIN, name: 'Admin One' },
  { id: 2, username: 'admin2', role: Role.ADMIN, name: 'Admin Two' },
  { id: 3, username: 'physician1', role: Role.PHYSICIAN, name: 'Dr. Smith' },
  { id: 4, username: 'physician2', role: Role.PHYSICIAN, name: 'Dr. Johnson' },
  { id: 5, username: 'patient1', role: Role.PATIENT, name: 'John Doe' },
  { id: 6, username: 'patient2', role: Role.PATIENT, name: 'Jane Smith' },
];

// Helper function to find user by username
export const findUserByUsername = (username: string): UserData | undefined => 
  USERS.find(user => user.username.toLowerCase() === username.toLowerCase());

// Get users by role
export const getUsersByRole = (role: Role): UserData[] => 
  USERS.filter(user => user.role === role);

// Helper to get display text for roles
export const getRoleDisplay = (role: Role): string => {
  switch (role) {
    case Role.ADMIN:
      return 'Administrator';
    case Role.PHYSICIAN:
      return 'Physician';
    case Role.PATIENT:
      return 'Patient';
    default:
      return role;
  }
};

// Get available usernames grouped by role
export const getUsernamesByRole = (): Record<Role, string[]> => {
  const result: Record<Role, string[]> = {
    [Role.ADMIN]: [],
    [Role.PHYSICIAN]: [],
    [Role.PATIENT]: [],
  };
  
  USERS.forEach(user => {
    result[user.role as Role].push(user.username);
  });
  
  return result;
};
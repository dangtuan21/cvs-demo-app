export type Role = 'admin' | 'physician' | 'patient';

export interface User {
    id: number;
    role: Role;
    name: string;
}

export interface TopDrug {
    id: number;
    name: string;
    count: number;
    totalQuantity: number;
}

export interface TopDrugsFilters {
    fromDate: string;
    toDate: string;
    limit: number;
}
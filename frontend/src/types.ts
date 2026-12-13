export type Segment = "B2G" | "B2B";
export type VisitStatus = "NOT_VISITED" | "VISITED";
export type UserRole = "ADMIN" | "SALES";

export interface User {
  id: string | number;
  username: string;
  name: string;
  email?: string;
  role: UserRole;
}

export interface EntityOption {
  id: string;
  name: string;
  type: string;
  segment: Segment;
  region: string;
  source?: "master" | "history";
}

export interface Activity {
  id: string;
  entityId: string;
  entityName: string;
  entityType: string;
  segment: Segment;
  region: string;
  visitDate: string; // YYYY-MM-DD
  status: VisitStatus;
  salesName: string;
  createdAt?: string;
  updatedAt?: string;
}

export interface ActivitySummary {
  total: number;
  visited: number;
  notVisited: number;
}

export interface ActivitiesResponse {
  data: Activity[];
  summary: ActivitySummary;
}

export interface ActivityFilters {
  search: string;
  segment: "" | Segment;
  status: "" | VisitStatus;
  sales: string;
  from: string;
  to: string;
}

export interface CreateActivityInput {
  entityId: string;
  segment: Segment;
  visitDate: string;
  salesName: string;
}

export interface UpdateActivityInput {
  status: VisitStatus;
  salesName?: string;
}

import type {
  ActivitiesResponse,
  Activity,
  ActivityFilters,
  CreateActivityInput,
  EntityOption,
  Segment,
  UpdateActivityInput,
  User,
  UserRole,
} from "../types";
import { buildActivitiesQuery } from "./validation";

const TOKEN_STORAGE_KEY = "vf_auth_token";

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

function getStoredToken(): string | null {
  try {
    return window.sessionStorage.getItem(TOKEN_STORAGE_KEY);
  } catch {
    return null;
  }
}

function setStoredToken(token: string | null): void {
  try {
    if (token) {
      window.sessionStorage.setItem(TOKEN_STORAGE_KEY, token);
    } else {
      window.sessionStorage.removeItem(TOKEN_STORAGE_KEY);
    }
  } catch {
    // Ignore storage errors in restricted contexts
  }
}

interface RawUser {
  id: string | number;
  username: string;
  name?: string;
  full_name?: string;
  email?: string;
  role: string;
}

function normalizeUser(raw: RawUser): User {
  const role: UserRole = raw.role?.toUpperCase() === "ADMIN" ? "ADMIN" : "SALES";
  return {
    id: raw.id,
    username: raw.username,
    name: raw.name || raw.full_name || raw.username,
    email: raw.email,
    role,
  };
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  const token = getStoredToken();
  if (token && !headers.has("Authorization")) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  let res: Response;
  try {
    res = await fetch(path, {
      ...init,
      headers,
      credentials: "include",
    });
  } catch {
    throw new ApiError(0, "Tidak dapat terhubung ke server backend. Pastikan server Go sedang berjalan.");
  }

  const text = await res.text();
  let parsed: unknown = null;
  if (text) {
    try {
      parsed = JSON.parse(text);
    } catch {
      parsed = null;
    }
  }

  if (!res.ok) {
    if (res.status === 401) {
      setStoredToken(null);
    }
    const serverMsg =
      parsed && typeof parsed === "object" && "error" in parsed && typeof (parsed as { error: unknown }).error === "string"
        ? (parsed as { error: string }).error
        : parsed && typeof parsed === "object" && "message" in parsed && typeof (parsed as { message: unknown }).message === "string"
          ? (parsed as { message: string }).message
          : `Permintaan gagal (HTTP ${res.status}).`;
    throw new ApiError(res.status, serverMsg);
  }

  return parsed as T;
}

export const authApi = {
  async me(): Promise<User | null> {
    try {
      const res = await request<{ user: RawUser }>("/api/v1/me");
      return normalizeUser(res.user);
    } catch (err) {
      // Treat both 401 and 404 on /api/v1/me as unauthenticated
      if (err instanceof ApiError && (err.status === 401 || err.status === 404)) {
        return null;
      }
      throw err;
    }
  },

  async login(username: string, password: string): Promise<User> {
    const res = await request<{ token?: string; user: RawUser }>("/api/auth/login", {
      method: "POST",
      body: JSON.stringify({ username: username.trim(), password }),
    });
    if (res.token) {
      setStoredToken(res.token);
    }
    return normalizeUser(res.user);
  },

  async logout(): Promise<void> {
    try {
      await request<unknown>("/api/auth/logout", { method: "POST" });
    } finally {
      setStoredToken(null);
    }
  },
};

export const activitiesApi = {
  async list(filters: ActivityFilters): Promise<ActivitiesResponse> {
    const qs = buildActivitiesQuery(filters);
    const res = await request<ActivitiesResponse>(`/api/v1/activities${qs}`);
    const data = Array.isArray(res.data) ? res.data : [];
    const summary = res.summary ?? {
      total: data.length,
      visited: data.filter((a) => a.status === "VISITED").length,
      notVisited: data.filter((a) => a.status === "NOT_VISITED").length,
    };
    return { data, summary };
  },

  async create(input: CreateActivityInput): Promise<Activity> {
    const res = await request<{ data: Activity } | Activity>("/api/v1/activities/add", {
      method: "POST",
      body: JSON.stringify(input),
    });
    return "data" in res ? res.data : res;
  },

  async update(id: string, input: UpdateActivityInput): Promise<Activity> {
    const res = await request<{ data: Activity } | Activity>(
      `/api/v1/activities/${encodeURIComponent(id)}`,
      {
        method: "PATCH",
        body: JSON.stringify(input),
      }
    );
    return "data" in res ? res.data : res;
  },
};

export const entitiesApi = {
  async list(segment?: "" | Segment, search?: string): Promise<EntityOption[]> {
    const params = new URLSearchParams();
    if (segment) params.set("segment", segment);
    if (search && search.trim()) params.set("search", search.trim());
    const qs = params.toString();
    const res = await request<{ data: EntityOption[] } | EntityOption[]>(
      `/api/v1/entities${qs ? `?${qs}` : ""}`
    );
    return Array.isArray(res) ? res : (res.data ?? []);
  },
};

export const salesApi = {
  async list(): Promise<string[]> {
    try {
      const res = await request<{ data: string[] } | string[]>("/api/v1/sales");
      return Array.isArray(res) ? res : (res.data ?? []);
    } catch {
      return [];
    }
  },
};

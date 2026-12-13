import type { ActivityFilters, CreateActivityInput, EntityOption } from "../types";

export interface CreateVisitErrors {
  entityId?: string;
  segment?: string;
  visitDate?: string;
  salesName?: string;
}

const ISO_DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

export function isValidIsoDate(value: string): boolean {
  if (!ISO_DATE_RE.test(value)) return false;
  const [y, m, d] = value.split("-").map(Number);
  const dt = new Date(Date.UTC(y, m - 1, d));
  return (
    dt.getUTCFullYear() === y &&
    dt.getUTCMonth() === m - 1 &&
    dt.getUTCDate() === d
  );
}

export function validateCreateVisit(input: Partial<CreateActivityInput>): CreateVisitErrors {
  const errors: CreateVisitErrors = {};

  if (!input.segment || (input.segment !== "B2G" && input.segment !== "B2B")) {
    errors.segment = "Pilih segmen B2G atau B2B.";
  }

  if (!input.entityId || !input.entityId.trim()) {
    errors.entityId = "Entitas kunjungan wajib dipilih.";
  }

  if (!input.visitDate || !isValidIsoDate(input.visitDate)) {
    errors.visitDate = "Tanggal kunjungan wajib diisi dengan format valid (YYYY-MM-DD).";
  }

  if (!input.salesName || !input.salesName.trim()) {
    errors.salesName = "Nama sales wajib diisi.";
  }

  return errors;
}

export function validateDateRange(from: string, to: string): string | null {
  if (from && !isValidIsoDate(from)) return "Tanggal mulai tidak valid.";
  if (to && !isValidIsoDate(to)) return "Tanggal akhir tidak valid.";
  if (from && to && from > to) {
    return "Tanggal mulai tidak boleh melebihi tanggal akhir.";
  }
  return null;
}

export function buildActivitiesQuery(filters: ActivityFilters): string {
  const params = new URLSearchParams();
  if (filters.segment) params.set("segment", filters.segment);
  if (filters.status) params.set("status", filters.status);
  if (filters.from) params.set("from", filters.from);
  if (filters.to) params.set("to", filters.to);
  if (filters.search.trim()) params.set("search", filters.search.trim());
  if (filters.sales.trim()) params.set("sales", filters.sales.trim());
  const qs = params.toString();
  return qs ? `?${qs}` : "";
}

export function formatEntityDisplay(entity: EntityOption, duplicateNames: Set<string>): string {
  const normalized = entity.name.trim().toLowerCase();
  const base = duplicateNames.has(normalized)
    ? `${entity.name} (${entity.type})`
    : entity.name;
  return entity.region ? `${base} — ${entity.region}` : base;
}

export function findDuplicateEntityNames(entities: EntityOption[]): Set<string> {
  const counts = new Map<string, number>();
  for (const e of entities) {
    const key = e.name.trim().toLowerCase();
    counts.set(key, (counts.get(key) ?? 0) + 1);
  }
  const dupes = new Set<string>();
  for (const [k, count] of counts) {
    if (count > 1) dupes.add(k);
  }
  return dupes;
}

const MONTHS_ID = [
  "Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
  "Jul", "Agu", "Sep", "Okt", "Nov", "Des",
];

export function formatVisitDate(isoDate: string): string {
  if (!isValidIsoDate(isoDate)) return isoDate;
  const [y, m, d] = isoDate.split("-").map(Number);
  return `${String(d).padStart(2, "0")} ${MONTHS_ID[m - 1]} ${y}`;
}

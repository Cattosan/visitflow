import { describe, expect, it } from "vitest";
import {
  buildActivitiesQuery,
  findDuplicateEntityNames,
  formatEntityDisplay,
  formatVisitDate,
  validateCreateVisit,
  validateDateRange,
} from "./validation";

describe("visit validation and formatting", () => {
  it("rejects missing required fields with clear messages", () => {
    const errs = validateCreateVisit({});
    expect(errs.segment).toBeTruthy();
    expect(errs.entityId).toBeTruthy();
    expect(errs.visitDate).toBeTruthy();
    expect(errs.salesName).toBeTruthy();
  });

  it("accepts a valid visit plan payload", () => {
    const errs = validateCreateVisit({
      entityId: "ent-001",
      segment: "B2G",
      visitDate: "2026-12-15",
      salesName: "Budi Santoso",
    });
    expect(errs).toEqual({});
  });

  it("validates inclusive date range order", () => {
    expect(validateDateRange("2026-03-01", "2026-03-01")).toBeNull();
    expect(validateDateRange("2026-03-10", "2026-03-01")).toContain("melebihi");
  });

  it("builds combined backend filter query omitting empty values", () => {
    const qs = buildActivitiesQuery({
      search: " melati ",
      segment: "B2G",
      status: "VISITED",
      sales: "Budi Santoso",
      from: "2026-03-01",
      to: "2026-03-31",
    });
    expect(qs).toBe(
      "?segment=B2G&status=VISITED&from=2026-03-01&to=2026-03-31&search=melati&sales=Budi+Santoso"
    );
  });

  it("disambiguates duplicate entity names using entity type", () => {
    const entities = [
      { id: "ent-1", name: "Kantor Layanan Melati", type: "Instansi", segment: "B2G" as const, region: "Bandung" },
      { id: "ent-2", name: "Kantor Layanan Melati", type: "Perusahaan", segment: "B2B" as const, region: "Jakarta" },
      { id: "ent-3", name: "Toko Sinar Jaya", type: "Perusahaan", segment: "B2B" as const, region: "Jakarta" },
    ];
    const dupes = findDuplicateEntityNames(entities);
    expect(formatEntityDisplay(entities[0], dupes)).toBe("Kantor Layanan Melati (Instansi) — Bandung");
    expect(formatEntityDisplay(entities[2], dupes)).toBe("Toko Sinar Jaya — Jakarta");
  });

  it("formats ISO dates cleanly in Indonesian short format", () => {
    expect(formatVisitDate("2026-03-15")).toBe("15 Mar 2026");
  });
});

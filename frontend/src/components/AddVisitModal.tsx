import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import {
  Buildings,
  CalendarBlank,
  Check,
  CircleNotch,
  ClockCounterClockwise,
  MagnifyingGlass,
  User as UserIcon,
  WarningCircle,
  X,
} from "@phosphor-icons/react";
import { ApiError, activitiesApi, entitiesApi } from "../lib/api";
import {
  findDuplicateEntityNames,
  validateCreateVisit,
  type CreateVisitErrors,
} from "../lib/validation";
import type { Activity, EntityOption, Segment, User } from "../types";

interface AddVisitModalProps {
  open: boolean;
  user: User;
  salesOptions: string[];
  onClose: () => void;
  onCreated: (activity: Activity) => void;
  onSessionExpired: () => void;
}

function todayIso(): string {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, "0");
  const d = String(now.getDate()).padStart(2, "0");
  return `${y}-${m}-${d}`;
}

export function AddVisitModal({
  open,
  user,
  salesOptions,
  onClose,
  onCreated,
  onSessionExpired,
}: AddVisitModalProps) {
  const isSales = user.role === "SALES";
  const [segment, setSegment] = useState<Segment>("B2G");
  const [entitySearch, setEntitySearch] = useState("");
  const [entities, setEntities] = useState<EntityOption[]>([]);
  const [loadingEntities, setLoadingEntities] = useState(false);
  const [entitiesError, setEntitiesError] = useState<string | null>(null);
  const [selectedEntityId, setSelectedEntityId] = useState("");
  const [visitDate, setVisitDate] = useState(todayIso());
  const [salesName, setSalesName] = useState(isSales ? user.name : salesOptions[0] ?? "");
  const [fieldErrors, setFieldErrors] = useState<CreateVisitErrors>({});
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const searchInputRef = useRef<HTMLInputElement>(null);

  // Reset form each time modal opens
  useEffect(() => {
    if (!open) return;
    setSegment("B2G");
    setEntitySearch("");
    setSelectedEntityId("");
    setVisitDate(todayIso());
    setSalesName(isSales ? user.name : salesOptions[0] ?? user.name);
    setFieldErrors({});
    setSubmitError(null);
    const id = window.setTimeout(() => searchInputRef.current?.focus(), 40);
    return () => window.clearTimeout(id);
  }, [open, isSales, user.name, salesOptions]);

  // Escape key closes modal
  useEffect(() => {
    if (!open) return;
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape" && !submitting) onClose();
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, submitting, onClose]);

  // Fetch entities from backend whenever segment or search changes (debounced)
  useEffect(() => {
    if (!open) return;
    let active = true;
    const timer = window.setTimeout(async () => {
      setLoadingEntities(true);
      setEntitiesError(null);
      try {
        const list = await entitiesApi.list(segment, entitySearch);
        if (!active) return;
        setEntities(list);
        setSelectedEntityId((prev) => (list.some((e) => e.id === prev) ? prev : ""));
      } catch (err) {
        if (!active) return;
        if (err instanceof ApiError && err.status === 401) {
          onSessionExpired();
          return;
        }
        setEntitiesError(err instanceof Error ? err.message : "Gagal memuat daftar entitas.");
      } finally {
        if (active) setLoadingEntities(false);
      }
    }, 200);

    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [open, segment, entitySearch, onSessionExpired]);

  const duplicateNames = useMemo(() => findDuplicateEntityNames(entities), [entities]);
  const selectedEntity = useMemo(
    () => entities.find((e) => e.id === selectedEntityId) ?? null,
    [entities, selectedEntityId]
  );

  if (!open) return null;

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setSubmitError(null);

    const payload = {
      entityId: selectedEntityId,
      segment,
      visitDate,
      salesName: isSales ? user.name : salesName.trim(),
    };

    const errs = validateCreateVisit(payload);
    setFieldErrors(errs);
    if (Object.keys(errs).length > 0) return;

    setSubmitting(true);
    try {
      const created = await activitiesApi.create(payload);
      onCreated(created);
      onClose();
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        onSessionExpired();
        return;
      }
      setSubmitError(err instanceof Error ? err.message : "Gagal menyimpan rencana kunjungan.");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4"
      role="dialog"
      aria-modal="true"
      aria-labelledby="add-visit-title"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget && !submitting) onClose();
      }}
    >
      <div className="w-full max-w-lg rounded-xl border border-slate-200 bg-white overflow-hidden">
        {/* Header */}
        <div className="flex items-center justify-between border-b border-slate-200 px-5 py-4">
          <div>
            <h2 id="add-visit-title" className="text-base font-semibold text-slate-900">
              Tambah Rencana Kunjungan
            </h2>
            <p className="text-xs text-slate-600 mt-0.5">
              Pilih segmen, entitas tujuan, tanggal, dan nama sales penanggung jawab.
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            disabled={submitting}
            aria-label="Tutup dialog"
            className="rounded-lg p-1.5 text-slate-500 transition-colors hover:bg-slate-100 hover:text-slate-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
          >
            <X size={18} aria-hidden="true" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="p-5 space-y-4 max-h-[82vh] overflow-y-auto" noValidate>
          {submitError && (
            <div
              role="alert"
              className="flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-800"
            >
              <WarningCircle size={18} className="shrink-0 mt-0.5 text-red-600" aria-hidden="true" />
              <span>{submitError}</span>
            </div>
          )}

          {/* Segment selector */}
          <fieldset>
            <legend className="block text-sm font-medium text-slate-700 mb-1.5">
              Segmen <span className="text-red-600">*</span>
            </legend>
            <div className="grid grid-cols-2 gap-2.5">
              {(["B2G", "B2B"] as const).map((seg) => {
                const active = segment === seg;
                return (
                  <button
                    key={seg}
                    type="button"
                    onClick={() => {
                      setSegment(seg);
                      setFieldErrors((prev) => ({ ...prev, segment: undefined, entityId: undefined }));
                    }}
                    className={`rounded-lg border px-3.5 py-2.5 text-left transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 ${
                      active
                        ? "border-blue-600 bg-blue-50 text-blue-900"
                        : "border-slate-200 bg-white text-slate-700 hover:bg-slate-50"
                    }`}
                  >
                    <div className="text-sm font-semibold">{seg}</div>
                    <div className="text-xs text-slate-500">
                      {seg === "B2G" ? "Instansi / Pemerintahan" : "Perusahaan / Swasta"}
                    </div>
                  </button>
                );
              })}
            </div>
            {fieldErrors.segment && (
              <p className="mt-1 text-xs text-red-600">{fieldErrors.segment}</p>
            )}
          </fieldset>

          {/* Entity search & picker */}
          <div>
            <label htmlFor="entity-search-input" className="block text-sm font-medium text-slate-700 mb-1.5">
              Entitas Tujuan <span className="text-red-600">*</span>
            </label>
            <div className="relative mb-2">
              <MagnifyingGlass
                size={16}
                className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400"
                aria-hidden="true"
              />
              <input
                ref={searchInputRef}
                id="entity-search-input"
                type="search"
                value={entitySearch}
                onChange={(e) => setEntitySearch(e.target.value)}
                placeholder={`Cari entitas ${segment}... (master & fallback riwayat)`}
                className="w-full rounded-lg border border-slate-300 bg-white pl-9 pr-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-600/20"
              />
            </div>

            <div className="rounded-lg border border-slate-200 bg-slate-50/70 max-h-48 overflow-y-auto divide-y divide-slate-200">
              {loadingEntities ? (
                <div className="flex items-center justify-center gap-2 py-6 text-xs text-slate-600">
                  <CircleNotch size={16} className="animate-spin text-blue-600" aria-hidden="true" />
                  <span>Memuat pilihan entitas...</span>
                </div>
              ) : entitiesError ? (
                <div className="p-3 text-xs text-red-700">{entitiesError}</div>
              ) : entities.length === 0 ? (
                <div className="p-4 text-center text-xs text-slate-500">
                  Tidak ada entitas {segment} yang cocok dengan &ldquo;{entitySearch}&rdquo;.
                </div>
              ) : (
                entities.map((ent) => {
                  const isSelected = ent.id === selectedEntityId;
                  const hasDupe = duplicateNames.has(ent.name.trim().toLowerCase());
                  return (
                    <button
                      key={`${ent.id}-${ent.type}`}
                      type="button"
                      onClick={() => {
                        setSelectedEntityId(ent.id);
                        setFieldErrors((prev) => ({ ...prev, entityId: undefined }));
                      }}
                      className={`w-full flex items-center justify-between gap-3 px-3.5 py-2.5 text-left transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-blue-600 ${
                        isSelected ? "bg-blue-50" : "bg-white hover:bg-slate-50"
                      }`}
                    >
                      <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-1.5">
                          <Buildings size={15} className="text-slate-400 shrink-0" aria-hidden="true" />
                          <span className="text-sm font-medium text-slate-900 truncate">
                            {ent.name}
                          </span>
                          <span
                            className={`inline-flex items-center rounded px-1.5 py-0.5 text-[11px] font-medium whitespace-nowrap shrink-0 ${
                              hasDupe
                                ? "bg-blue-100 text-blue-800 border border-blue-200"
                                : "bg-slate-100 text-slate-700"
                            }`}
                          >
                            {ent.type}
                          </span>
                          {ent.source === "history" && (
                            <span className="inline-flex items-center gap-1 rounded bg-amber-50 border border-amber-200 px-1.5 py-0.5 text-[11px] font-medium text-amber-800 whitespace-nowrap shrink-0">
                              <ClockCounterClockwise size={11} aria-hidden="true" />
                              Riwayat
                            </span>
                          )}
                        </div>
                        <div className="mt-0.5 pl-5 text-xs text-slate-500">
                          {ent.region} · {ent.segment}
                        </div>
                      </div>
                      {isSelected && (
                        <Check size={18} weight="bold" className="text-blue-600 shrink-0" aria-hidden="true" />
                      )}
                    </button>
                  );
                })
              )}
            </div>

            {selectedEntity && (
              <p className="mt-1.5 text-xs text-slate-600">
                Terpilih:{" "}
                <span className="font-semibold text-slate-900">
                  {selectedEntity.name} ({selectedEntity.type})
                </span>{" "}
                — {selectedEntity.region}
              </p>
            )}
            {fieldErrors.entityId && (
              <p className="mt-1 text-xs text-red-600">{fieldErrors.entityId}</p>
            )}
          </div>

          {/* Visit Date & Sales Name */}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label htmlFor="visit-date-input" className="block text-sm font-medium text-slate-700 mb-1.5">
                Tanggal Kunjungan <span className="text-red-600">*</span>
              </label>
              <div className="relative">
                <CalendarBlank
                  size={16}
                  className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400"
                  aria-hidden="true"
                />
                <input
                  id="visit-date-input"
                  type="date"
                  value={visitDate}
                  onChange={(e) => {
                    setVisitDate(e.target.value);
                    setFieldErrors((prev) => ({ ...prev, visitDate: undefined }));
                  }}
                  className="w-full rounded-lg border border-slate-300 bg-white pl-9 pr-3 py-2 text-sm font-mono text-slate-900 focus:border-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-600/20"
                />
              </div>
              {fieldErrors.visitDate && (
                <p className="mt-1 text-xs text-red-600">{fieldErrors.visitDate}</p>
              )}
            </div>

            <div>
              <label htmlFor="sales-name-input" className="block text-sm font-medium text-slate-700 mb-1.5">
                Nama Sales <span className="text-red-600">*</span>
              </label>
              <div className="relative">
                <UserIcon
                  size={16}
                  className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400"
                  aria-hidden="true"
                />
                {isSales ? (
                  <input
                    id="sales-name-input"
                    type="text"
                    value={user.name}
                    readOnly
                    className="w-full rounded-lg border border-slate-200 bg-slate-100 pl-9 pr-3 py-2 text-sm text-slate-700"
                  />
                ) : salesOptions.length > 0 ? (
                  <select
                    id="sales-name-input"
                    value={salesName}
                    onChange={(e) => {
                      setSalesName(e.target.value);
                      setFieldErrors((prev) => ({ ...prev, salesName: undefined }));
                    }}
                    className="w-full rounded-lg border border-slate-300 bg-white pl-9 pr-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-600/20"
                  >
                    <option value="">Pilih sales...</option>
                    {salesOptions.map((s) => (
                      <option key={s} value={s}>
                        {s}
                      </option>
                    ))}
                  </select>
                ) : (
                  <input
                    id="sales-name-input"
                    type="text"
                    value={salesName}
                    onChange={(e) => {
                      setSalesName(e.target.value);
                      setFieldErrors((prev) => ({ ...prev, salesName: undefined }));
                    }}
                    placeholder="Contoh: Budi Santoso"
                    className="w-full rounded-lg border border-slate-300 bg-white pl-9 pr-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-600/20"
                  />
                )}
              </div>
              {fieldErrors.salesName && (
                <p className="mt-1 text-xs text-red-600">{fieldErrors.salesName}</p>
              )}
            </div>
          </div>

          {/* Actions */}
          <div className="flex items-center justify-end gap-2.5 pt-3 border-t border-slate-200">
            <button
              type="button"
              onClick={onClose}
              disabled={submitting}
              className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 transition-colors hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
            >
              Batal
            </button>
            <button
              type="submit"
              disabled={submitting}
              className="inline-flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white transition-colors hover:bg-blue-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2 disabled:opacity-60"
            >
              {submitting && <CircleNotch size={15} className="animate-spin" aria-hidden="true" />}
              <span>{submitting ? "Menyimpan..." : "Simpan Rencana"}</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

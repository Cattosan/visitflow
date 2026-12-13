import { useCallback, useEffect, useMemo, useState } from "react";
import {
  ArrowCounterClockwise,
  ArrowRight,
  Buildings,
  CalendarBlank,
  CheckCircle,
  CircleNotch,
  Clock,
  FunnelSimple,
  ListChecks,
  MagnifyingGlass,
  MapPin,
  MapPinLine,
  Plus,
  SignOut,
  User as UserIcon,
  WarningCircle,
} from "@phosphor-icons/react";
import { ApiError, activitiesApi, salesApi } from "../lib/api";
import { formatVisitDate, validateDateRange } from "../lib/validation";
import type {
  Activity,
  ActivityFilters,
  ActivitySummary,
  Segment,
  User,
  VisitStatus,
} from "../types";
import { AddVisitModal } from "./AddVisitModal";

interface VisitDashboardProps {
  user: User;
  onLogout: () => Promise<void>;
  onSessionExpired: () => void;
}

const EMPTY_FILTERS: ActivityFilters = {
  search: "",
  segment: "",
  status: "",
  sales: "",
  from: "",
  to: "",
};

export function VisitDashboard({ user, onLogout, onSessionExpired }: VisitDashboardProps) {
  const [filters, setFilters] = useState<ActivityFilters>(EMPTY_FILTERS);
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [activities, setActivities] = useState<Activity[]>([]);
  const [summary, setSummary] = useState<ActivitySummary>({
    total: 0,
    visited: 0,
    notVisited: 0,
  });
  const [salesOptions, setSalesOptions] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [updatingId, setUpdatingId] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [modalOpen, setModalOpen] = useState(false);

  // Debounce entity search input
  useEffect(() => {
    const id = window.setTimeout(() => setDebouncedSearch(filters.search), 250);
    return () => window.clearTimeout(id);
  }, [filters.search]);

  // Load sales list once for filter & create dropdowns
  useEffect(() => {
    salesApi.list().then((list) => {
      if (list.length > 0) setSalesOptions(list);
    });
  }, []);

  const dateRangeError = useMemo(
    () => validateDateRange(filters.from, filters.to),
    [filters.from, filters.to]
  );

  const effectiveFilters = useMemo<ActivityFilters>(
    () => ({ ...filters, search: debouncedSearch }),
    [filters, debouncedSearch]
  );

  const hasActiveFilters = Boolean(
    filters.search.trim() ||
      filters.segment ||
      filters.status ||
      filters.sales ||
      filters.from ||
      filters.to
  );

  const fetchActivities = useCallback(async () => {
    if (dateRangeError) return;
    setLoading(true);
    setError(null);
    try {
      const res = await activitiesApi.list(effectiveFilters);
      setActivities(res.data);
      setSummary(res.summary);
      // Merge any sales names present in records if /api/sales was empty
      setSalesOptions((prev) => {
        const merged = new Set(prev);
        for (const item of res.data) {
          if (item.salesName) merged.add(item.salesName);
        }
        return Array.from(merged).sort();
      });
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        onSessionExpired();
        return;
      }
      setError(err instanceof Error ? err.message : "Gagal memuat daftar rencana kunjungan.");
    } finally {
      setLoading(false);
    }
  }, [effectiveFilters, dateRangeError, onSessionExpired]);

  useEffect(() => {
    fetchActivities();
  }, [fetchActivities]);

  async function handleToggleStatus(activity: Activity) {
    const nextStatus: VisitStatus =
      activity.status === "VISITED" ? "NOT_VISITED" : "VISITED";
    setUpdatingId(activity.id);
    setActionError(null);
    try {
      await activitiesApi.update(activity.id, {
        status: nextStatus,
        salesName: activity.salesName,
      });
      // Re-fetch so filtered list and summary counts remain strictly consistent with backend
      await fetchActivities();
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        onSessionExpired();
        return;
      }
      setActionError(
        err instanceof Error ? err.message : "Gagal memperbarui status kunjungan."
      );
    } finally {
      setUpdatingId(null);
    }
  }

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      {/* Top navigation bar */}
      <header className="sticky top-0 z-30 border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-7xl items-center justify-between gap-3 px-4 sm:px-6 h-16">
          <div className="flex items-center gap-2.5 min-w-0">
            <div className="h-9 w-9 rounded-lg bg-blue-600 text-white flex items-center justify-center shrink-0">
              <MapPinLine size={20} weight="bold" aria-hidden="true" />
            </div>
            <div className="min-w-0">
              <span className="block text-base font-bold tracking-tight text-slate-900 truncate">
                Visit Flow
              </span>
              <span className="hidden sm:block text-xs text-slate-500">
                Operasional Kunjungan Lapangan
              </span>
            </div>
          </div>

          <div className="flex items-center gap-2 sm:gap-3">
            <div className="hidden md:flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 px-3 py-1.5">
              <UserIcon size={15} className="text-slate-500" aria-hidden="true" />
              <span className="text-xs font-medium text-slate-800">{user.name}</span>
              <span className="inline-flex items-center rounded bg-blue-100 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-blue-800 whitespace-nowrap shrink-0">
                {user.role}
              </span>
            </div>

            <button
              type="button"
              onClick={() => setModalOpen(true)}
              className="inline-flex items-center gap-1.5 rounded-lg bg-blue-600 px-3.5 py-2 text-sm font-semibold text-white transition-colors hover:bg-blue-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2 whitespace-nowrap shrink-0"
            >
              <Plus size={16} weight="bold" aria-hidden="true" />
              <span>Tambah Rencana</span>
            </button>

            <button
              type="button"
              onClick={onLogout}
              aria-label="Keluar dari akun"
              title="Keluar"
              className="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm font-medium text-slate-700 transition-colors hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 whitespace-nowrap shrink-0"
            >
              <SignOut size={16} aria-hidden="true" />
              <span className="hidden sm:inline">Keluar</span>
            </button>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-7xl px-4 sm:px-6 py-6 space-y-5">
        {/* KPI Summary Cards */}
        <section aria-label="Ringkasan kunjungan" className="grid grid-cols-1 sm:grid-cols-3 gap-3.5">
          <div className="rounded-xl border border-slate-200 bg-white p-4">
            <div className="flex items-center justify-between">
              <span className="text-xs font-medium text-slate-600">Total Rencana</span>
              <ListChecks size={18} className="text-blue-600" aria-hidden="true" />
            </div>
            <p className="mt-2 font-mono text-2xl font-bold tabular-nums text-slate-900">
              {summary.total}
            </p>
            <p className="mt-0.5 text-xs text-slate-500">Sesuai filter aktif</p>
          </div>

          <div className="rounded-xl border border-slate-200 bg-white p-4">
            <div className="flex items-center justify-between">
              <span className="text-xs font-medium text-slate-600">Sudah Dikunjungi</span>
              <CheckCircle size={18} weight="fill" className="text-emerald-600" aria-hidden="true" />
            </div>
            <p className="mt-2 font-mono text-2xl font-bold tabular-nums text-emerald-700">
              {summary.visited}
            </p>
            <p className="mt-0.5 text-xs text-slate-500">Status VISITED</p>
          </div>

          <div className="rounded-xl border border-slate-200 bg-white p-4">
            <div className="flex items-center justify-between">
              <span className="text-xs font-medium text-slate-600">Belum Dikunjungi</span>
              <Clock size={18} weight="bold" className="text-amber-600" aria-hidden="true" />
            </div>
            <p className="mt-2 font-mono text-2xl font-bold tabular-nums text-amber-700">
              {summary.notVisited}
            </p>
            <p className="mt-0.5 text-xs text-slate-500">Status NOT_VISITED</p>
          </div>
        </section>

        {/* Multi-Filter Bar */}
        <section
          aria-label="Filter rencana kunjungan"
          className="rounded-xl border border-slate-200 bg-white p-4 space-y-3.5"
        >
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wide text-slate-500">
              <FunnelSimple size={15} className="text-blue-600" aria-hidden="true" />
              <span>Filter &amp; Pencarian</span>
            </div>
            {hasActiveFilters && (
              <button
                type="button"
                onClick={() => setFilters(EMPTY_FILTERS)}
                className="inline-flex items-center gap-1 text-xs font-medium text-blue-600 hover:text-blue-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 rounded px-1.5 py-0.5"
              >
                <ArrowCounterClockwise size={13} aria-hidden="true" />
                <span>Reset Filter</span>
              </button>
            )}
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-6 gap-3">
            {/* Entity search */}
            <div className="sm:col-span-2">
              <label htmlFor="filter-search" className="block text-xs font-medium text-slate-600 mb-1">
                Cari Entitas
              </label>
              <div className="relative">
                <MagnifyingGlass
                  size={16}
                  className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400"
                  aria-hidden="true"
                />
                <input
                  id="filter-search"
                  type="search"
                  value={filters.search}
                  onChange={(e) => setFilters((f) => ({ ...f, search: e.target.value }))}
                  placeholder="Nama instansi atau perusahaan..."
                  className="w-full rounded-lg border border-slate-300 bg-white pl-9 pr-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-600/20"
                />
              </div>
            </div>

            {/* Segment */}
            <div>
              <label htmlFor="filter-segment" className="block text-xs font-medium text-slate-600 mb-1">
                Segmen
              </label>
              <select
                id="filter-segment"
                value={filters.segment}
                onChange={(e) =>
                  setFilters((f) => ({ ...f, segment: e.target.value as "" | Segment }))
                }
                className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-600/20"
              >
                <option value="">Semua Segmen</option>
                <option value="B2G">B2G</option>
                <option value="B2B">B2B</option>
              </select>
            </div>

            {/* Status */}
            <div>
              <label htmlFor="filter-status" className="block text-xs font-medium text-slate-600 mb-1">
                Status
              </label>
              <select
                id="filter-status"
                value={filters.status}
                onChange={(e) =>
                  setFilters((f) => ({ ...f, status: e.target.value as "" | VisitStatus }))
                }
                className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-600/20"
              >
                <option value="">Semua Status</option>
                <option value="NOT_VISITED">NOT_VISITED</option>
                <option value="VISITED">VISITED</option>
              </select>
            </div>

            {/* Date from */}
            <div>
              <label htmlFor="filter-from" className="block text-xs font-medium text-slate-600 mb-1">
                Dari Tanggal
              </label>
              <input
                id="filter-from"
                type="date"
                value={filters.from}
                onChange={(e) => setFilters((f) => ({ ...f, from: e.target.value }))}
                className="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-2 text-sm font-mono text-slate-900 focus:border-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-600/20"
              />
            </div>

            {/* Date to */}
            <div>
              <label htmlFor="filter-to" className="block text-xs font-medium text-slate-600 mb-1">
                Sampai Tanggal
              </label>
              <input
                id="filter-to"
                type="date"
                value={filters.to}
                onChange={(e) => setFilters((f) => ({ ...f, to: e.target.value }))}
                className="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-2 text-sm font-mono text-slate-900 focus:border-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-600/20"
              />
            </div>
          </div>

          {/* Sales filter (Admin can filter across all sales) */}
          {user.role === "ADMIN" && salesOptions.length > 0 && (
            <div className="flex flex-wrap items-center gap-2 pt-1">
              <span className="text-xs font-medium text-slate-600">Sales:</span>
              <button
                type="button"
                onClick={() => setFilters((f) => ({ ...f, sales: "" }))}
                className={`rounded-full px-3 py-1 text-xs font-medium whitespace-nowrap transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 ${
                  filters.sales === ""
                    ? "bg-blue-600 text-white"
                    : "border border-slate-200 bg-slate-50 text-slate-700 hover:bg-slate-100"
                }`}
              >
                Semua Sales
              </button>
              {salesOptions.map((s) => (
                <button
                  key={s}
                  type="button"
                  onClick={() => setFilters((f) => ({ ...f, sales: s }))}
                  className={`rounded-full px-3 py-1 text-xs font-medium whitespace-nowrap transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 ${
                    filters.sales === s
                      ? "bg-blue-600 text-white"
                      : "border border-slate-200 bg-slate-50 text-slate-700 hover:bg-slate-100"
                  }`}
                >
                  {s}
                </button>
              ))}
            </div>
          )}

          {dateRangeError && (
            <div
              role="alert"
              className="flex items-center gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700"
            >
              <WarningCircle size={16} className="shrink-0 text-red-600" aria-hidden="true" />
              <span>{dateRangeError}</span>
            </div>
          )}
        </section>

        {/* Action error banner (e.g., failed PATCH) */}
        {actionError && (
          <div
            role="alert"
            className="flex items-center justify-between gap-3 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800"
          >
            <div className="flex items-center gap-2">
              <WarningCircle size={18} className="shrink-0 text-red-600" aria-hidden="true" />
              <span>{actionError}</span>
            </div>
            <button
              type="button"
              onClick={() => setActionError(null)}
              className="text-xs font-semibold text-red-700 hover:underline"
            >
              Tutup
            </button>
          </div>
        )}

        {/* Visit List Table / Cards */}
        <section
          aria-label="Daftar rencana kunjungan"
          className="rounded-xl border border-slate-200 bg-white overflow-hidden"
        >
          {loading ? (
            <div className="p-6 space-y-3" aria-busy="true" aria-live="polite">
              <div className="flex items-center gap-2 text-sm text-slate-600 mb-2">
                <CircleNotch size={16} className="animate-spin text-blue-600" aria-hidden="true" />
                <span>Memuat data kunjungan dari server...</span>
              </div>
              {[1, 2, 3, 4].map((row) => (
                <div
                  key={row}
                  className="h-12 w-full rounded-lg bg-slate-100 animate-pulse"
                />
              ))}
            </div>
          ) : error ? (
            <div className="p-8 text-center">
              <WarningCircle
                size={32}
                className="mx-auto text-red-600 mb-2.5"
                aria-hidden="true"
              />
              <h3 className="text-sm font-semibold text-slate-900">Gagal memuat data</h3>
              <p className="mt-1 text-sm text-slate-600 max-w-md mx-auto">{error}</p>
              <button
                type="button"
                onClick={fetchActivities}
                className="mt-4 inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
              >
                <ArrowCounterClockwise size={15} aria-hidden="true" />
                <span>Coba Lagi</span>
              </button>
            </div>
          ) : activities.length === 0 ? (
            <div className="p-10 text-center">
              <Buildings size={36} className="mx-auto text-slate-400 mb-3" aria-hidden="true" />
              <h3 className="text-sm font-semibold text-slate-900">
                {hasActiveFilters
                  ? "Tidak ada kunjungan yang cocok dengan filter"
                  : "Belum ada rencana kunjungan"}
              </h3>
              <p className="mt-1 text-sm text-slate-600 max-w-md mx-auto">
                {hasActiveFilters
                  ? "Coba ubah kata kunci pencarian, segmen, status, atau rentang tanggal."
                  : "Mulai catat rencana kunjungan lapangan tim Anda sekarang."}
              </p>
              <div className="mt-4 flex items-center justify-center gap-2.5">
                {hasActiveFilters ? (
                  <button
                    type="button"
                    onClick={() => setFilters(EMPTY_FILTERS)}
                    className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
                  >
                    <ArrowCounterClockwise size={15} aria-hidden="true" />
                    <span>Reset Filter</span>
                  </button>
                ) : (
                  <button
                    type="button"
                    onClick={() => setModalOpen(true)}
                    className="inline-flex items-center gap-1.5 rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white hover:bg-blue-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
                  >
                    <Plus size={15} weight="bold" aria-hidden="true" />
                    <span>Tambah Rencana</span>
                  </button>
                )}
              </div>
            </div>
          ) : (
            <>
              {/* Desktop Table */}
              <div className="hidden md:block overflow-x-auto">
                <table className="w-full text-left border-collapse">
                  <thead>
                    <tr className="border-b border-slate-200 bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-600">
                      <th className="px-4 py-3">Entitas</th>
                      <th className="px-4 py-3">Segmen</th>
                      <th className="px-4 py-3">Wilayah</th>
                      <th className="px-4 py-3">Sales</th>
                      <th className="px-4 py-3">Tanggal</th>
                      <th className="px-4 py-3">Status</th>
                      <th className="px-4 py-3 text-right">Aksi</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-200 text-sm">
                    {activities.map((item) => {
                      const isVisited = item.status === "VISITED";
                      const isBusy = updatingId === item.id;
                      return (
                        <tr key={item.id} className="hover:bg-slate-50/80 transition-colors">
                          <td className="px-4 py-3.5">
                            <div className="font-semibold text-slate-900">{item.entityName}</div>
                            {item.entityType && (
                              <div className="text-xs text-slate-500 mt-0.5">{item.entityType}</div>
                            )}
                          </td>
                          <td className="px-4 py-3.5">
                            <span
                              className={`inline-flex items-center rounded-md px-2 py-0.5 text-xs font-semibold whitespace-nowrap shrink-0 ${
                                item.segment === "B2G"
                                  ? "bg-blue-50 text-blue-700 border border-blue-200"
                                  : "bg-slate-100 text-slate-700 border border-slate-200"
                              }`}
                            >
                              {item.segment}
                            </span>
                          </td>
                          <td className="px-4 py-3.5 text-slate-700">
                            <span className="inline-flex items-center gap-1.5">
                              <MapPin size={14} className="text-slate-400 shrink-0" aria-hidden="true" />
                              {item.region}
                            </span>
                          </td>
                          <td className="px-4 py-3.5 text-slate-700">
                            <span className="inline-flex items-center gap-1.5">
                              <UserIcon size={14} className="text-slate-400 shrink-0" aria-hidden="true" />
                              {item.salesName || "—"}
                            </span>
                          </td>
                          <td className="px-4 py-3.5 font-mono text-xs tabular-nums text-slate-700 whitespace-nowrap">
                            {formatVisitDate(item.visitDate)}
                          </td>
                          <td className="px-4 py-3.5">
                            <span
                              className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-semibold whitespace-nowrap shrink-0 ${
                                isVisited
                                  ? "bg-emerald-50 text-emerald-800 border border-emerald-200"
                                  : "bg-amber-50 text-amber-800 border border-amber-200"
                              }`}
                            >
                              {isVisited ? (
                                <CheckCircle size={14} weight="fill" className="text-emerald-600" aria-hidden="true" />
                              ) : (
                                <Clock size={14} weight="bold" className="text-amber-600" aria-hidden="true" />
                              )}
                              <span>{item.status}</span>
                            </span>
                          </td>
                          <td className="px-4 py-3.5 text-right">
                            <button
                              type="button"
                              disabled={isBusy}
                              onClick={() => handleToggleStatus(item)}
                              className={`inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold whitespace-nowrap transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 disabled:opacity-60 ${
                                isVisited
                                  ? "border border-slate-300 bg-white text-slate-700 hover:bg-slate-50"
                                  : "bg-emerald-600 text-white hover:bg-emerald-700"
                              }`}
                            >
                              {isBusy ? (
                                <CircleNotch size={14} className="animate-spin" aria-hidden="true" />
                              ) : (
                                <ArrowRight size={14} aria-hidden="true" />
                              )}
                              <span>{isVisited ? "Tandai Belum" : "Tandai Dikunjungi"}</span>
                            </button>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>

              {/* Mobile Stacked Cards (< 768px) */}
              <div className="md:hidden divide-y divide-slate-200">
                {activities.map((item) => {
                  const isVisited = item.status === "VISITED";
                  const isBusy = updatingId === item.id;
                  return (
                    <article key={item.id} className="p-4 space-y-3">
                      <div className="flex items-start justify-between gap-2">
                        <div className="min-w-0">
                          <h3 className="text-sm font-semibold text-slate-900">{item.entityName}</h3>
                          <p className="text-xs text-slate-500 mt-0.5">
                            {item.entityType} · {item.region}
                          </p>
                        </div>
                        <span
                          className={`inline-flex items-center rounded-md px-2 py-0.5 text-xs font-semibold whitespace-nowrap shrink-0 ${
                            item.segment === "B2G"
                              ? "bg-blue-50 text-blue-700 border border-blue-200"
                              : "bg-slate-100 text-slate-700 border border-slate-200"
                          }`}
                        >
                          {item.segment}
                        </span>
                      </div>

                      <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5 text-xs text-slate-600">
                        <span className="inline-flex items-center gap-1 font-mono tabular-nums">
                          <CalendarBlank size={14} className="text-slate-400" aria-hidden="true" />
                          {formatVisitDate(item.visitDate)}
                        </span>
                        <span className="inline-flex items-center gap-1">
                          <UserIcon size={14} className="text-slate-400" aria-hidden="true" />
                          {item.salesName || "—"}
                        </span>
                        <span
                          className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-semibold whitespace-nowrap ${
                            isVisited
                              ? "bg-emerald-50 text-emerald-800 border border-emerald-200"
                              : "bg-amber-50 text-amber-800 border border-amber-200"
                          }`}
                        >
                          {isVisited ? (
                            <CheckCircle size={12} weight="fill" className="text-emerald-600" aria-hidden="true" />
                          ) : (
                            <Clock size={12} weight="bold" className="text-amber-600" aria-hidden="true" />
                          )}
                          <span>{item.status}</span>
                        </span>
                      </div>

                      <button
                        type="button"
                        disabled={isBusy}
                        onClick={() => handleToggleStatus(item)}
                        className={`w-full min-h-11 inline-flex items-center justify-center gap-1.5 rounded-lg px-3 py-2 text-xs font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 disabled:opacity-60 ${
                          isVisited
                            ? "border border-slate-300 bg-white text-slate-700 hover:bg-slate-50"
                            : "bg-emerald-600 text-white hover:bg-emerald-700"
                        }`}
                      >
                        {isBusy && <CircleNotch size={14} className="animate-spin" aria-hidden="true" />}
                        <span>{isVisited ? "Tandai Belum Dikunjungi" : "Tandai Sudah Dikunjungi"}</span>
                      </button>
                    </article>
                  );
                })}
              </div>
            </>
          )}
        </section>
      </main>

      <AddVisitModal
        open={modalOpen}
        user={user}
        salesOptions={salesOptions}
        onClose={() => setModalOpen(false)}
        onCreated={() => {
          fetchActivities();
        }}
        onSessionExpired={onSessionExpired}
      />
    </div>
  );
}

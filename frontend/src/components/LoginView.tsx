import { useState, type FormEvent } from "react";
import {
  CircleNotch,
  LockKey,
  MapPinLine,
  ShieldCheck,
  UserCircle,
  WarningCircle,
} from "@phosphor-icons/react";
import { ApiError, authApi } from "../lib/api";
import type { User } from "../types";

interface LoginViewProps {
  notice?: string | null;
  onSuccess: (user: User) => void;
}

const DEMO_ACCOUNTS = [
  {
    label: "Admin / Supervisor",
    username: "admin",
    password: "admin123",
    desc: "Akses semua rencana kunjungan & semua sales",
  },
  {
    label: "Sales Lapangan",
    username: "budi.sales",
    password: "sales123",
    desc: "Hanya rencana kunjungan milik Budi Santoso",
  },
] as const;

export function LoginView({ notice, onSuccess }: LoginViewProps) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);

    if (!username.trim() || !password) {
      setError("Username dan password wajib diisi.");
      return;
    }

    setSubmitting(true);
    try {
      const user = await authApi.login(username, password);
      onSuccess(user);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError("Gagal masuk. Periksa kembali koneksi server.");
      }
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="min-h-screen bg-slate-50 flex flex-col justify-center px-4 py-10">
      <div className="w-full max-w-md mx-auto">
        {/* Brand header */}
        <div className="flex items-center gap-3 mb-6">
          <div className="h-10 w-10 rounded-lg bg-blue-600 text-white flex items-center justify-center shrink-0">
            <MapPinLine size={22} weight="bold" aria-hidden="true" />
          </div>
          <div>
            <h1 className="text-xl font-bold tracking-tight text-slate-900">Visit Flow</h1>
            <p className="text-xs text-slate-600">Manajemen Rencana &amp; Hasil Kunjungan Lapangan</p>
          </div>
        </div>

        {/* Login card */}
        <div className="bg-white border border-slate-200 rounded-xl p-6 sm:p-7">
          <div className="mb-5">
            <h2 className="text-base font-semibold text-slate-900">Masuk ke Workspace</h2>
            <p className="text-sm text-slate-600 mt-1">
              Semua data kunjungan dilindungi autentikasi sesi.
            </p>
          </div>

          {notice && (
            <div
              role="status"
              className="mb-4 rounded-lg border border-amber-200 bg-amber-50 px-3.5 py-2.5 text-sm text-amber-900"
            >
              {notice}
            </div>
          )}

          {error && (
            <div
              role="alert"
              className="mb-4 flex items-start gap-2.5 rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-800"
            >
              <WarningCircle size={18} className="shrink-0 mt-0.5 text-red-600" aria-hidden="true" />
              <span>{error}</span>
            </div>
          )}

          <form onSubmit={handleSubmit} className="space-y-4" noValidate>
            <div>
              <label htmlFor="login-username" className="block text-sm font-medium text-slate-700 mb-1.5">
                Username
              </label>
              <div className="relative">
                <UserCircle
                  size={18}
                  className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400"
                  aria-hidden="true"
                />
                <input
                  id="login-username"
                  type="text"
                  autoComplete="username"
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                  placeholder="Contoh: admin atau budi.sales"
                  disabled={submitting}
                  className="w-full rounded-lg border border-slate-300 bg-white pl-9 pr-3 py-2.5 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-600/20 disabled:bg-slate-100"
                />
              </div>
            </div>

            <div>
              <label htmlFor="login-password" className="block text-sm font-medium text-slate-700 mb-1.5">
                Password
              </label>
              <div className="relative">
                <LockKey
                  size={18}
                  className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400"
                  aria-hidden="true"
                />
                <input
                  id="login-password"
                  type="password"
                  autoComplete="current-password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="Masukkan password"
                  disabled={submitting}
                  className="w-full rounded-lg border border-slate-300 bg-white pl-9 pr-3 py-2.5 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-600/20 disabled:bg-slate-100"
                />
              </div>
            </div>

            <button
              type="submit"
              disabled={submitting}
              className="w-full inline-flex items-center justify-center gap-2 rounded-lg bg-blue-600 px-4 py-2.5 text-sm font-semibold text-white transition-colors hover:bg-blue-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2 disabled:opacity-60"
            >
              {submitting && <CircleNotch size={16} className="animate-spin" aria-hidden="true" />}
              <span>{submitting ? "Memverifikasi..." : "Masuk"}</span>
            </button>
          </form>

          {/* Reviewer demo credentials helper */}
          <div className="mt-6 pt-5 border-t border-slate-200">
            <div className="flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wide text-slate-500 mb-2.5">
              <ShieldCheck size={15} className="text-blue-600" aria-hidden="true" />
              <span>Akun Demo (Klik untuk isi otomatis)</span>
            </div>
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
              {DEMO_ACCOUNTS.map((acc) => (
                <button
                  key={acc.username}
                  type="button"
                  onClick={() => {
                    setUsername(acc.username);
                    setPassword(acc.password);
                    setError(null);
                  }}
                  className="text-left rounded-lg border border-slate-200 bg-slate-50 px-3 py-2.5 transition-colors hover:border-blue-300 hover:bg-blue-50/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-600"
                >
                  <div className="text-xs font-semibold text-slate-900">{acc.label}</div>
                  <div className="mt-0.5 font-mono text-[11px] text-slate-600">
                    {acc.username} / {acc.password}
                  </div>
                  <div className="mt-1 text-[11px] leading-snug text-slate-500">{acc.desc}</div>
                </button>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

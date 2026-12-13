import { useEffect, useState } from "react";
import { CircleNotch } from "@phosphor-icons/react";
import { authApi } from "./lib/api";
import type { User } from "./types";
import { LoginView } from "./components/LoginView";
import { VisitDashboard } from "./components/VisitDashboard";

export default function App() {
  const [user, setUser] = useState<User | null>(null);
  const [checkingSession, setCheckingSession] = useState(true);
  const [sessionNotice, setSessionNotice] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    authApi
      .me()
      .then((u) => {
        if (active) setUser(u);
      })
      .catch(() => {
        if (active) setUser(null);
      })
      .finally(() => {
        if (active) setCheckingSession(false);
      });
    return () => {
      active = false;
    };
  }, []);

  if (checkingSession) {
    return (
      <div className="min-h-screen bg-slate-50 flex items-center justify-center p-6">
        <div className="flex items-center gap-3 text-slate-600 text-sm font-medium">
          <CircleNotch size={20} className="animate-spin text-blue-600" aria-hidden="true" />
          <span>Memeriksa sesi login...</span>
        </div>
      </div>
    );
  }

  if (!user) {
    return (
      <LoginView
        notice={sessionNotice}
        onSuccess={(loggedInUser) => {
          setSessionNotice(null);
          setUser(loggedInUser);
        }}
      />
    );
  }

  return (
    <VisitDashboard
      user={user}
      onLogout={async () => {
        try {
          await authApi.logout();
        } finally {
          setUser(null);
        }
      }}
      onSessionExpired={() => {
        setSessionNotice("Sesi login berakhir. Silakan masuk kembali.");
        setUser(null);
      }}
    />
  );
}

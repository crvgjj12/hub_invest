import { QueryClientProvider, type QueryClient } from "@tanstack/react-query";
import { lazy, Suspense, useState, type ReactNode } from "react";
import { BrowserRouter, Route, Routes } from "react-router";
import { createAppQueryClient } from "@/api/queryClient";
import { AppShell } from "@/components/layout/AppShell";
import { ErrorBoundary } from "@/components/ui/ErrorBoundary";
import { LoadingSkeleton } from "@/components/ui/StateViews";
import { ToastProvider } from "@/components/ui/Toast";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { ThemeProvider } from "@/contexts/ThemeContext";

const DashboardPage = lazy(() => import("@/features/dashboard/DashboardPage"));
const TransactionsPage = lazy(() => import("@/features/transactions/TransactionsPage"));
const RecurrencesPage = lazy(() => import("@/features/recurrences/RecurrencesPage"));
const CardsPage = lazy(() => import("@/features/cards/CardsPage"));
const AccountsPage = lazy(() => import("@/features/accounts/AccountsPage"));
const ImportPage = lazy(() => import("@/features/import/ImportPage"));
const NotFoundPage = lazy(() => import("@/features/not-found/NotFoundPage"));

export function AppRoutes() {
  return (
    <Suspense fallback={<LoadingSkeleton lines={4} label="Carregando página" />}>
      <Routes>
        <Route element={<AppShell />}>
          <Route path="/" element={<DashboardPage />} />
          <Route path="/transacoes" element={<TransactionsPage />} />
          <Route path="/recorrencias" element={<RecurrencesPage />} />
          <Route path="/cartoes" element={<CardsPage />} />
          <Route path="/contas" element={<AccountsPage />} />
          <Route path="/importar" element={<ImportPage />} />
          <Route path="*" element={<NotFoundPage />} />
        </Route>
      </Routes>
    </Suspense>
  );
}

export function AppProviders({
  children,
  queryClient,
}: {
  children: ReactNode;
  queryClient?: QueryClient;
}) {
  const [defaultClient] = useState(createAppQueryClient);
  return (
    <ErrorBoundary>
      <QueryClientProvider client={queryClient ?? defaultClient}>
        <ThemeProvider>
          <DiscreteModeProvider>
            <ToastProvider>{children}</ToastProvider>
          </DiscreteModeProvider>
        </ThemeProvider>
      </QueryClientProvider>
    </ErrorBoundary>
  );
}

export default function App() {
  return (
    <AppProviders>
      <BrowserRouter>
        <AppRoutes />
      </BrowserRouter>
    </AppProviders>
  );
}

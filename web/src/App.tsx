import { QueryClientProvider, type QueryClient } from "@tanstack/react-query";
import { lazy, Suspense, useState, type ReactNode } from "react";
import { BrowserRouter, Route, Routes } from "react-router";
import { createAppQueryClient } from "@/api/queryClient";
import { AppShell } from "@/components/layout/AppShell";
import { ErrorBoundary } from "@/components/ui/ErrorBoundary";
import { LoadingSkeleton } from "@/components/ui/StateViews";
import { ToastProvider } from "@/components/ui/Toast";
import { AuthProvider } from "@/contexts/AuthContext";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { ThemeProvider } from "@/contexts/ThemeContext";
import { RequireAuth } from "@/features/auth/RequireAuth";

const LoginPage = lazy(() => import("@/features/auth/LoginPage"));
const ResetPasswordPage = lazy(() => import("@/features/auth/ResetPasswordPage"));
const DashboardPage = lazy(() => import("@/features/dashboard/DashboardPage"));
const TransactionsPage = lazy(() => import("@/features/transactions/TransactionsPage"));
const RecurrencesPage = lazy(() => import("@/features/recurrences/RecurrencesPage"));
const CardsPage = lazy(() => import("@/features/cards/CardsPage"));
const BudgetsPage = lazy(() => import("@/features/budgets/BudgetsPage"));
const GoalsPage = lazy(() => import("@/features/goals/GoalsPage"));
const BillsPage = lazy(() => import("@/features/bills/BillsPage"));
const AccountsPage = lazy(() => import("@/features/accounts/AccountsPage"));
const ImportPage = lazy(() => import("@/features/import/ImportPage"));
const CategoryRulesPage = lazy(() => import("@/features/category-rules/CategoryRulesPage"));
const HistoryPage = lazy(() => import("@/features/history/HistoryPage"));
const SubscriptionsPage = lazy(() => import("@/features/subscriptions/SubscriptionsPage"));
const TaxPage = lazy(() => import("@/features/tax/TaxPage"));
const PrivacyPage = lazy(() => import("@/features/privacy/PrivacyPage"));
const NotFoundPage = lazy(() => import("@/features/not-found/NotFoundPage"));

export function AppRoutes() {
  return (
    <Suspense fallback={<LoadingSkeleton lines={4} label="Carregando página" />}>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/redefinir-senha" element={<ResetPasswordPage />} />
        <Route element={<RequireAuth />}>
          <Route element={<AppShell />}>
            <Route path="/" element={<DashboardPage />} />
            <Route path="/transacoes" element={<TransactionsPage />} />
            <Route path="/recorrencias" element={<RecurrencesPage />} />
            <Route path="/cartoes" element={<CardsPage />} />
            <Route path="/orcamento" element={<BudgetsPage />} />
            <Route path="/metas" element={<GoalsPage />} />
            <Route path="/vencimentos" element={<BillsPage />} />
            <Route path="/contas" element={<AccountsPage />} />
            <Route path="/importar" element={<ImportPage />} />
            <Route path="/regras" element={<CategoryRulesPage />} />
            <Route path="/historico" element={<HistoryPage />} />
            <Route path="/assinaturas" element={<SubscriptionsPage />} />
            <Route path="/imposto-de-renda" element={<TaxPage />} />
            <Route path="/privacidade" element={<PrivacyPage />} />
            <Route path="*" element={<NotFoundPage />} />
          </Route>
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
        <AuthProvider>
          <ThemeProvider>
            <DiscreteModeProvider>
              <ToastProvider>{children}</ToastProvider>
            </DiscreteModeProvider>
          </ThemeProvider>
        </AuthProvider>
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

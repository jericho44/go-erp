import { createBrowserRouter, Navigate, RouterProvider } from "react-router-dom"
import { useAuthStore } from "@/store/useAuthStore"
import { lazy, Suspense } from "react"
import MainLayout from "@/components/layouts/MainLayout"
import AuthLayout from "@/components/layouts/AuthLayout"
import DashboardLayout from "@/components/layouts/DashboardLayout"
import { Loader2 } from "lucide-react"

// Lazy loaded pages
const LandingPage = lazy(() => import("@/pages/LandingPage"))
const LoginPage = lazy(() => import("@/pages/auth/LoginPage"))
const RegisterPage = lazy(() => import("@/pages/auth/RegisterPage"))

// ERP Modules
const DashboardPage = lazy(() => import("@/modules/dashboard/DashboardPage"))
const CompanyPage = lazy(() => import("@/modules/company/CompanyPage"))
const EmployeePage = lazy(() => import("@/modules/employee/EmployeePage"))
const MasterPage = lazy(() => import("@/modules/master/MasterPage"))
const InventoryPage = lazy(() => import("@/modules/inventory/InventoryPage"))
const PurchasePage = lazy(() => import("@/modules/purchase/PurchasePage"))
const SalesPage = lazy(() => import("@/modules/sales/SalesPage"))
const FinancePage = lazy(() => import("@/modules/finance/FinancePage"))
const AssetPage = lazy(() => import("@/modules/asset/AssetPage"))
const ReportPage = lazy(() => import("@/modules/report/ReportPage"))
const SettingsPage = lazy(() => import("@/modules/settings/SettingsPage"))
const ManufacturingPage = lazy(() => import("@/modules/manufacturing/ManufacturingPage"))
const UserManagementPage = lazy(() => import("@/modules/users/UserManagementPage"))

const LoadingFallback = () => (
  <div className="flex h-screen w-full items-center justify-center">
    <Loader2 className="h-10 w-10 animate-spin text-primary" />
  </div>
)

const ProtectedRoute = ({ children }: { children: React.ReactNode }) => {
  const { isAuthenticated } = useAuthStore()
  if (!isAuthenticated) return <Navigate to="/login" replace />
  return <>{children}</>
}

const PublicRoute = ({ children }: { children: React.ReactNode }) => {
  const { isAuthenticated } = useAuthStore()
  if (isAuthenticated) return <Navigate to="/dashboard" replace />
  return <>{children}</>
}

const RootRoute = () => {
  const { isAuthenticated } = useAuthStore()
  return <Navigate to={isAuthenticated ? "/dashboard" : "/login"} replace />
}

const router = createBrowserRouter([
  {
    path: "/",
    element: <RootRoute />,
  },
  {
    element: (
      <PublicRoute>
        <AuthLayout />
      </PublicRoute>
    ),
    children: [
      {
        path: "login",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <LoginPage />
          </Suspense>
        ),
      },
      {
        path: "register",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <RegisterPage />
          </Suspense>
        ),
      },
    ],
  },
  {
    path: "dashboard",
    element: (
      <ProtectedRoute>
        <DashboardLayout />
      </ProtectedRoute>
    ),
    children: [
      {
        index: true,
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <DashboardPage />
          </Suspense>
        ),
      },
      {
        path: "company",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <CompanyPage />
          </Suspense>
        ),
      },
      {
        path: "employees",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <EmployeePage />
          </Suspense>
        ),
      },
      {
        path: "master",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <MasterPage />
          </Suspense>
        ),
      },
      {
        path: "inventory",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <InventoryPage />
          </Suspense>
        ),
      },
      {
        path: "manufacturing",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <ManufacturingPage />
          </Suspense>
        ),
      },
      {
        path: "users",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <UserManagementPage />
          </Suspense>
        ),
      },
      {
        path: "purchasing",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <PurchasePage />
          </Suspense>
        ),
      },
      {
        path: "sales",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <SalesPage />
          </Suspense>
        ),
      },
      {
        path: "finance",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <FinancePage />
          </Suspense>
        ),
      },
      {
        path: "assets",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <AssetPage />
          </Suspense>
        ),
      },
      {
        path: "reports",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <ReportPage />
          </Suspense>
        ),
      },
      {
        path: "settings",
        element: (
          <Suspense fallback={<LoadingFallback />}>
            <SettingsPage />
          </Suspense>
        ),
      },
    ],
  },
])

export const AppRouter = () => {
  return <RouterProvider router={router} />
}

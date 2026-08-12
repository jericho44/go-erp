import { Outlet, Link, useLocation } from "react-router-dom"
import { useAuthStore } from "@/store/useAuthStore"
import { useTheme } from "@/providers/ThemeContext"
import { 
  LayoutDashboard, 
  Settings, 
  LogOut, 
  Moon, 
  Sun,
  Bell,
  Search,
  Building2,
  Briefcase,
  Database,
  Package,
  ShoppingCart,
  TrendingUp,
  Coins,
  HardDrive,
  BarChart3,
  Users,
  Truck,
  Home,
  Tag,
  Percent,
  Globe,
  Factory,
  Shield,
  ChevronLeft,
  ChevronRight,
  ChevronDown
} from "lucide-react"
import { cn } from "@/lib/utils"
import React from "react"

const SidebarItem = ({ 
  to, 
  icon: Icon, 
  label, 
  active,
  isCollapsed
}: { 
  to: string, 
  icon: React.ElementType, 
  label: string, 
  active: boolean,
  isCollapsed: boolean
}) => (
  <Link
    to={to}
    title={isCollapsed ? label : undefined}
    className={cn(
      "flex items-center gap-3 px-3 py-1.5 rounded-md transition-colors text-xs font-medium",
      isCollapsed ? "justify-center" : "",
      active 
        ? "bg-primary text-primary-foreground font-semibold" 
        : "text-muted-foreground hover:bg-accent hover:text-accent-foreground"
    )}
  >
    <Icon size={16} className="shrink-0" />
    {!isCollapsed && <span>{label}</span>}
  </Link>
)

const DashboardLayout = () => {
  const { user, logout } = useAuthStore()
  const { theme, setTheme } = useTheme()
  const location = useLocation()
  const [isCollapsed, setIsCollapsed] = React.useState(false)
  const [isMasterExpanded, setIsMasterExpanded] = React.useState(true)

  const navItems = [
    { to: "/dashboard", icon: LayoutDashboard, label: "Overview" },
    { to: "/dashboard/company", icon: Building2, label: "Company" },
    { to: "/dashboard/employees", icon: Briefcase, label: "Employees" },
    { to: "/dashboard/users", icon: Shield, label: "User Management" },
    // Master Data is handled separately as collapsible parent
    { to: "/dashboard/inventory", icon: Package, label: "Inventory" },
    { to: "/dashboard/manufacturing", icon: Factory, label: "Manufacturing" },
    { to: "/dashboard/purchasing", icon: ShoppingCart, label: "Purchasing" },
    { to: "/dashboard/sales", icon: TrendingUp, label: "Sales" },
    { to: "/dashboard/finance", icon: Coins, label: "Finance" },
    { to: "/dashboard/assets", icon: HardDrive, label: "Asset Management" },
    { to: "/dashboard/reports", icon: BarChart3, label: "Reports" },
    { to: "/dashboard/settings", icon: Settings, label: "Settings" },
  ]

  const masterSubItems = [
    { to: "/dashboard/master?tab=customers", icon: Users, label: "Customers" },
    { to: "/dashboard/master?tab=suppliers", icon: Truck, label: "Suppliers" },
    { to: "/dashboard/master?tab=warehouses", icon: Home, label: "Warehouses" },
    { to: "/dashboard/master?tab=categories", icon: Tag, label: "Product Categories" },
    { to: "/dashboard/master?tab=brands", icon: Package, label: "Product Brands" },
    { to: "/dashboard/master?tab=units", icon: Settings, label: "Units of Measure" },
    { to: "/dashboard/master?tab=taxes", icon: Percent, label: "Tax Rates" },
    { to: "/dashboard/master?tab=currencies", icon: Globe, label: "System Currencies" },
  ]

  return (
    <div className="min-h-screen flex bg-background">
      {/* Sidebar */}
      <aside className={cn(
        "border-r hidden md:flex flex-col transition-all duration-300 shrink-0",
        isCollapsed ? "w-16" : "w-64"
      )}>
        <div className="p-4 border-b flex items-center justify-between h-16 shrink-0">
          {!isCollapsed && (
            <Link to="/" className="flex items-center gap-2 font-bold text-base text-primary tracking-tight">
              <span>Go ERP System</span>
            </Link>
          )}
          <button 
            onClick={() => setIsCollapsed(!isCollapsed)}
            className={cn(
              "p-1.5 rounded-md hover:bg-accent text-muted-foreground transition-colors",
              isCollapsed ? "mx-auto" : ""
            )}
            title={isCollapsed ? "Expand Sidebar" : "Collapse Sidebar"}
          >
            {isCollapsed ? <ChevronRight size={16} /> : <ChevronLeft size={16} />}
          </button>
        </div>
        
        <nav className="flex-1 p-4 space-y-1 overflow-y-auto">
          {/* First part of Nav items */}
          {navItems.slice(0, 3).map((item) => (
            <SidebarItem 
              key={item.to} 
              {...item} 
              active={location.pathname === item.to} 
              isCollapsed={isCollapsed}
            />
          ))}

          {/* Master Data Parent */}
          <div className="space-y-1">
            <button
              onClick={() => {
                if (isCollapsed) {
                  setIsCollapsed(false)
                }
                setIsMasterExpanded(!isMasterExpanded)
              }}
              title={isCollapsed ? "Master Data" : undefined}
              className={cn(
                "w-full flex items-center justify-between px-3 py-1.5 rounded-md transition-colors text-xs font-medium text-muted-foreground hover:bg-accent hover:text-accent-foreground",
                isCollapsed ? "justify-center" : "",
                location.pathname.startsWith("/dashboard/master") ? "bg-accent text-accent-foreground font-semibold" : ""
              )}
            >
              <div className="flex items-center gap-3">
                <Database size={16} className="shrink-0" />
                {!isCollapsed && <span>Master Data</span>}
              </div>
              {!isCollapsed && (
                <ChevronDown 
                  size={14} 
                  className={cn("transition-transform duration-200", isMasterExpanded ? "transform rotate-180" : "")} 
                />
              )}
            </button>

            {/* Master Submenu Items */}
            {isMasterExpanded && !isCollapsed && (
              <div className="pl-6 space-y-1 border-l ml-4 mt-1">
                {masterSubItems.map((sub) => {
                  const SubIcon = sub.icon
                  const active = location.pathname + location.search === sub.to || (sub.to.includes("customers") && location.pathname + location.search === "/dashboard/master")
                  return (
                    <Link
                      key={sub.to}
                      to={sub.to}
                      className={cn(
                        "flex items-center gap-2 px-3 py-1 rounded-md transition-colors text-[11px] font-medium",
                        active 
                          ? "bg-primary/10 text-primary font-bold" 
                          : "text-muted-foreground hover:bg-accent hover:text-accent-foreground"
                      )}
                    >
                      <SubIcon size={12} className="shrink-0" />
                      <span>{sub.label}</span>
                    </Link>
                  )
                })}
              </div>
            )}
          </div>

          {/* Remaining Nav items */}
          {navItems.slice(3).map((item) => (
            <SidebarItem 
              key={item.to} 
              {...item} 
              active={location.pathname === item.to} 
              isCollapsed={isCollapsed}
            />
          ))}
        </nav>

        <div className="p-4 border-t space-y-2 shrink-0">
          <button
            onClick={() => setTheme(theme === "dark" ? "light" : "dark")}
            title={isCollapsed ? (theme === "dark" ? "Light Mode" : "Dark Mode") : undefined}
            className={cn(
              "flex w-full items-center gap-3 px-3 py-2 rounded-md text-xs font-medium text-muted-foreground hover:bg-accent hover:text-accent-foreground transition-colors",
              isCollapsed ? "justify-center" : ""
            )}
          >
            {theme === "dark" ? <Sun size={16} /> : <Moon size={16} />}
            {!isCollapsed && (theme === "dark" ? "Light Mode" : "Dark Mode")}
          </button>
          <button
            onClick={logout}
            title={isCollapsed ? "Logout" : undefined}
            className={cn(
              "flex w-full items-center gap-3 px-3 py-2 rounded-md text-xs font-medium text-destructive hover:bg-destructive/10 transition-colors",
              isCollapsed ? "justify-center" : ""
            )}
          >
            <LogOut size={16} />
            {!isCollapsed && "Logout"}
          </button>
        </div>
      </aside>

      {/* Main Content */}
      <div className="flex-1 flex flex-col min-w-0">
        <header className="h-16 border-b flex items-center justify-between px-6 bg-card">
          <div className="flex items-center gap-4 flex-1">
          </div>

          <div className="flex items-center gap-4">
            <div className="flex items-center gap-3">
              <div className="text-right hidden sm:block">
                <p className="text-sm font-medium">{user?.name || "User"}</p>
                <p className="text-xs text-muted-foreground">{user?.email || "user@example.com"}</p>
              </div>
              <div className="h-9 w-9 rounded-full bg-primary flex items-center justify-center text-primary-foreground font-bold">
                {user?.name?.[0] || "U"}
              </div>
            </div>
          </div>
        </header>

        <main className="flex-1 p-6 overflow-auto">
          <Outlet />
        </main>
      </div>
    </div>
  )
}

export default DashboardLayout

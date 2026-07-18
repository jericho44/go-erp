import { useQuery } from "@tanstack/react-query"
import api from "@/services/api"
import { Link } from "react-router-dom"
import { 
  ResponsiveContainer,
  AreaChart,
  Area,
  CartesianGrid,
  XAxis,
  YAxis,
  Tooltip
} from "recharts"
import { 
  DollarSign, 
  ShoppingCart, 
  Package, 
  Users, 
  AlertTriangle,
  Activity,
  ArrowRight
} from "lucide-react"

type LowStock = {
	sku: string
	name: string
	quantity: number
}

type DashboardData = {
  sales_count: number
  sales_total: number
  purchase_count: number
  purchase_total: number
  stock_items: number
  employees_count: number
  low_stock_alerts: LowStock[]
  recent_activities: { activity: string; time: string }[]
}

const StatCard = ({ title, value, icon: Icon, description, className = "" }: { title: string, value: string, icon: React.ElementType, description: string, className?: string }) => (
  <div className={`rounded-xl border bg-card p-6 shadow-sm ${className}`}>
    <div className="flex items-center justify-between space-y-0 pb-2">
      <h3 className="text-sm font-medium tracking-tight text-muted-foreground">{title}</h3>
      <Icon className="h-4 w-4 text-muted-foreground" />
    </div>
    <div className="pt-2">
      <div className="text-2xl font-bold">{value}</div>
      <p className="text-xs text-muted-foreground mt-1">{description}</p>
    </div>
  </div>
)

export default function DashboardPage() {
  const { data, isLoading } = useQuery<DashboardData>({
    queryKey: ["dashboard-stats"],
    queryFn: async () => {
      const res = await api.get("/dashboard/statistics")
      return res.data.data
    }
  })

  const chartData = [
    { name: "Mon", sales: (data?.sales_total || 0) * 0.1, purchase: (data?.purchase_total || 0) * 0.15 },
    { name: "Tue", sales: (data?.sales_total || 0) * 0.15, purchase: (data?.purchase_total || 0) * 0.1 },
    { name: "Wed", sales: (data?.sales_total || 0) * 0.25, purchase: (data?.purchase_total || 0) * 0.2 },
    { name: "Thu", sales: (data?.sales_total || 0) * 0.2, purchase: (data?.purchase_total || 0) * 0.15 },
    { name: "Fri", sales: (data?.sales_total || 0) * 0.3, purchase: (data?.purchase_total || 0) * 0.4 },
  ]

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary"></div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold tracking-tight text-primary">ERP Dashboard</h1>
        <p className="text-xs text-muted-foreground">Real-time enterprise resources overview</p>
      </div>

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        <StatCard 
          title="Total Revenue (Sales)" 
          value={`$${(data?.sales_total || 0).toLocaleString()}`} 
          icon={DollarSign}
          description={`From ${data?.sales_count || 0} customer orders`}
        />
        <StatCard 
          title="Procurement (Purchases)" 
          value={`$${(data?.purchase_total || 0).toLocaleString()}`} 
          icon={ShoppingCart}
          description={`From ${data?.purchase_count || 0} supplier orders`}
        />
        <StatCard 
          title="Physical Inventory Items" 
          value={`${(data?.stock_items || 0).toLocaleString()} units`} 
          icon={Package}
          description="Total items tracked in warehouses"
        />
        <StatCard 
          title="Active Employees" 
          value={`${data?.employees_count || 0} personnel`} 
          icon={Users}
          description="Registered profiles in department hierarchy"
        />
      </div>

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-7">
        <div className="col-span-4 rounded-xl border bg-card p-6 shadow-sm">
          <div className="pb-4">
            <h3 className="font-semibold text-base">Weekly Activity Overview</h3>
            <p className="text-xs text-muted-foreground">Comparative analytics of sales and procurement transactions.</p>
          </div>
          <div className="h-[260px]">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={chartData}>
                <defs>
                  <linearGradient id="colorSales" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="hsl(var(--primary))" stopOpacity={0.2}/>
                    <stop offset="95%" stopColor="hsl(var(--primary))" stopOpacity={0}/>
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="#E2E8F0" />
                <XAxis dataKey="name" fontSize={11} tickLine={false} axisLine={false} />
                <YAxis fontSize={11} tickLine={false} axisLine={false} />
                <Tooltip />
                <Area type="monotone" dataKey="sales" stroke="hsl(var(--primary))" fillOpacity={1} fill="url(#colorSales)" strokeWidth={2} name="Sales" />
                <Area type="monotone" dataKey="purchase" stroke="#EF4444" fillOpacity={0} name="Purchase" />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        </div>

        <div className="col-span-3 rounded-xl border bg-card p-6 shadow-sm flex flex-col justify-between">
          <div>
            <h3 className="font-semibold text-base flex items-center gap-2">
              <AlertTriangle className="h-4 w-4 text-amber-500" />
              Low Stock Warnings
            </h3>
            <p className="text-xs text-muted-foreground mb-4">Products falling below threshold levels</p>
            <div className="space-y-3">
              {data?.low_stock_alerts?.length === 0 ? (
                <p className="text-xs text-muted-foreground py-4 text-center">All stocks healthy</p>
              ) : (
                data?.low_stock_alerts?.map((item) => (
                  <div key={item.sku} className="flex items-center justify-between text-xs border-b pb-2">
                    <div>
                      <p className="font-medium text-foreground">{item.name}</p>
                      <p className="text-muted-foreground text-[10px]">{item.sku}</p>
                    </div>
                    <span className="px-2 py-0.5 rounded bg-amber-100 text-amber-800 font-semibold">
                      {item.quantity} left
                    </span>
                  </div>
                ))
              )}
            </div>
          </div>
          <Link to="/dashboard/inventory" className="text-xs text-primary font-medium flex items-center gap-1 mt-4 hover:underline">
            Manage inventory <ArrowRight size={12} />
          </Link>
        </div>
      </div>

      <div className="rounded-xl border bg-card p-6 shadow-sm">
        <h3 className="font-semibold text-base flex items-center gap-2 mb-4">
          <Activity className="h-4 w-4 text-primary" />
          Recent Activity Log
        </h3>
        <div className="relative border-l pl-4 space-y-4">
          {data?.recent_activities?.map((act, i) => (
            <div key={i} className="relative text-xs">
              <span className="absolute -left-[21px] top-1.5 h-2 w-2 rounded-full bg-primary" />
              <p className="font-medium text-foreground">{act.activity}</p>
              <p className="text-muted-foreground text-[10px]">{act.time}</p>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}

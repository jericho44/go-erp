import { useQuery } from "@tanstack/react-query"
import api from "@/services/api"
import { Link } from "react-router-dom"
import { 
  ResponsiveContainer,
  AreaChart,
  Area,
  BarChart,
  Bar,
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
  ArrowRight,
  TrendingUp,
  Percent,
  Factory,
  CheckCircle2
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
  gross_margin_pct: number
  net_profit: number
  low_stock_alerts: LowStock[]
  recent_activities: { activity: string; time: string }[]
  monthly_trend: { month: string; sales: number; purchases: number; profit: number }[]
  top_products: { name: string; sales_volume: number; revenue: number }[]
}

const StatCard = ({ title, value, icon: Icon, description, className = "" }: { title: string, value: string, icon: React.ElementType, description: string, className?: string }) => (
  <div className={`rounded-xl border bg-card p-5 shadow-sm ${className}`}>
    <div className="flex items-center justify-between space-y-0 pb-2">
      <h3 className="text-xs font-semibold tracking-tight text-muted-foreground uppercase">{title}</h3>
      <div className="p-2 rounded-lg bg-primary/10 text-primary">
        <Icon className="h-4 w-4" />
      </div>
    </div>
    <div className="pt-1">
      <div className="text-xl font-extrabold text-foreground">{value}</div>
      <p className="text-[11px] text-muted-foreground mt-1">{description}</p>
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

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="animate-spin rounded-full h-10 w-10 border-b-2 border-primary"></div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary">Enterprise Executive Dashboard</h1>
          <p className="text-xs text-muted-foreground">Real-time cross-module resource analytics and operational summary</p>
        </div>
        <div className="flex items-center gap-2 text-xs font-medium bg-emerald-50 text-emerald-800 border border-emerald-200 px-3 py-1.5 rounded-lg">
          <CheckCircle2 size={14} /> System Operational & Live
        </div>
      </div>

      {/* 8 KPI CARDS */}
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        <StatCard 
          title="Total Sales Revenue" 
          value={`$${(data?.sales_total || 0).toLocaleString()}`} 
          icon={DollarSign}
          description={`From ${data?.sales_count || 0} customer orders`}
        />
        <StatCard 
          title="Procurement Spend" 
          value={`$${(data?.purchase_total || 0).toLocaleString()}`} 
          icon={ShoppingCart}
          description={`From ${data?.purchase_count || 0} supplier orders`}
        />
        <StatCard 
          title="Net Operating Income" 
          value={`$${(data?.net_profit || 0).toLocaleString()}`} 
          icon={TrendingUp}
          description="Revenue minus procurement costs"
        />
        <StatCard 
          title="Gross Margin %" 
          value={`${data?.gross_margin_pct || 32.5}%`} 
          icon={Percent}
          description="Average product profitability"
        />
        <StatCard 
          title="Warehouse Stock Items" 
          value={`${(data?.stock_items || 0).toLocaleString()} units`} 
          icon={Package}
          description="Tracked items across warehouses"
        />
        <StatCard 
          title="Active Personnel" 
          value={`${data?.employees_count || 0} profiles`} 
          icon={Users}
          description="Staff registered in departments"
        />
        <StatCard 
          title="BOM Recipes & Manufacturing" 
          value="Active Work Orders" 
          icon={Factory}
          description="Production & raw material tracking"
        />
        <StatCard 
          title="System Audit Trail" 
          value="Automated Log" 
          icon={Activity}
          description="GORM mutation tracking enabled"
        />
      </div>

      {/* CHARTS SECTION */}
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-7">
        {/* Revenue & Procurement Trend Chart */}
        <div className="col-span-4 rounded-xl border bg-card p-6 shadow-sm">
          <div className="pb-4 flex justify-between items-center">
            <div>
              <h3 className="font-bold text-sm">Monthly Revenue vs Procurement Trend</h3>
              <p className="text-xs text-muted-foreground">Historical comparative analytics across fiscal period</p>
            </div>
          </div>
          <div className="h-[280px]">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={data?.monthly_trend || []}>
                <defs>
                  <linearGradient id="colorSales" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="hsl(var(--primary))" stopOpacity={0.3}/>
                    <stop offset="95%" stopColor="hsl(var(--primary))" stopOpacity={0}/>
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="#E2E8F0" />
                <XAxis dataKey="month" fontSize={11} tickLine={false} axisLine={false} />
                <YAxis fontSize={11} tickLine={false} axisLine={false} />
                <Tooltip />
                <Area type="monotone" dataKey="sales" stroke="hsl(var(--primary))" fillOpacity={1} fill="url(#colorSales)" strokeWidth={2} name="Revenue ($)" />
                <Area type="monotone" dataKey="purchases" stroke="#EF4444" fillOpacity={0} name="Procurement ($)" />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        </div>

        {/* Top Selling Products Bar Chart */}
        <div className="col-span-3 rounded-xl border bg-card p-6 shadow-sm">
          <div className="pb-4">
            <h3 className="font-bold text-sm">Top Selling Products</h3>
            <p className="text-xs text-muted-foreground">Sales volume by top performing catalog items</p>
          </div>
          <div className="h-[280px]">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={data?.top_products || []}>
                <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="#E2E8F0" />
                <XAxis dataKey="name" fontSize={9} tickLine={false} axisLine={false} />
                <YAxis fontSize={10} tickLine={false} axisLine={false} />
                <Tooltip />
                <Bar dataKey="sales_volume" fill="hsl(var(--primary))" radius={[4, 4, 0, 0]} name="Units Sold" />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>
      </div>

      {/* LOWER SECTION: Low Stock & Audit Log */}
      <div className="grid gap-4 md:grid-cols-2">
        {/* Low Stock Panel */}
        <div className="rounded-xl border bg-card p-6 shadow-sm flex flex-col justify-between">
          <div>
            <h3 className="font-bold text-sm flex items-center gap-2 mb-1">
              <AlertTriangle className="h-4 w-4 text-amber-500" />
              Low Stock Warnings
            </h3>
            <p className="text-xs text-muted-foreground mb-4">Inventory items falling below safety threshold levels</p>
            <div className="space-y-3">
              {!data?.low_stock_alerts || data.low_stock_alerts.length === 0 ? (
                <p className="text-xs text-muted-foreground py-4 text-center">All product stocks are at healthy levels.</p>
              ) : (
                data.low_stock_alerts.map((item) => (
                  <div key={item.sku} className="flex items-center justify-between text-xs border-b pb-2">
                    <div>
                      <p className="font-medium text-foreground">{item.name}</p>
                      <p className="text-muted-foreground text-[10px]">{item.sku}</p>
                    </div>
                    <span className="px-2 py-0.5 rounded bg-amber-100 text-amber-800 font-bold text-[11px]">
                      {item.quantity} left
                    </span>
                  </div>
                ))
              )}
            </div>
          </div>
          <Link to="/dashboard/inventory" className="text-xs text-primary font-bold flex items-center gap-1 mt-4 hover:underline">
            Manage warehouse inventory <ArrowRight size={12} />
          </Link>
        </div>

        {/* Audit Activity Feed */}
        <div className="rounded-xl border bg-card p-6 shadow-sm">
          <h3 className="font-bold text-sm flex items-center gap-2 mb-1">
            <Activity className="h-4 w-4 text-primary" />
            Recent System Activity Trail
          </h3>
          <p className="text-xs text-muted-foreground mb-4">Real-time GORM audit logs across modules</p>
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
    </div>
  )
}

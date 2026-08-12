import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import api from "@/services/api"
import { Button } from "@/components/ui/button"
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card"
import { 
  Table, 
  TableHeader, 
  TableRow, 
  TableHead, 
  TableBody, 
  TableCell 
} from "@/components/ui/table"
import { BarChart3, Download, FileSpreadsheet, Scale, TrendingUp, DollarSign } from "lucide-react"

type ReportType = "inventory" | "sales" | "purchase" | "finance" | "trial-balance" | "income-statement" | "balance-sheet"

export default function ReportPage() {
  const [activeReport, setActiveReport] = useState<ReportType>("trial-balance")

  // Fetch report data
  const { data: reportData, isLoading } = useQuery<any>({
    queryKey: ["report-data", activeReport],
    queryFn: async () => {
      const res = await api.get(`/reports/${activeReport}`)
      return res.data.data
    }
  })

  const handleExportExcel = () => {
    const baseUrl = import.meta.env.VITE_API_URL || "http://localhost:8080/api/v1"
    const token = localStorage.getItem("auth-token")
    window.open(`${baseUrl}/reports/excel/export?type=${activeReport}&token=${token}`, "_blank")
  }

  const handleExportCSV = () => {
    const baseUrl = import.meta.env.VITE_API_URL || "http://localhost:8080/api/v1"
    const token = localStorage.getItem("auth-token")
    window.open(`${baseUrl}/reports/${activeReport}/export?token=${token}`, "_blank")
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary flex items-center gap-2">
            <BarChart3 className="h-6 w-6 text-primary" />
            Financial & Operational Reports
          </h1>
          <p className="text-xs text-muted-foreground">Formal Financial Reports (Trial Balance, Income Statement, Balance Sheet) and Operational Analytics</p>
        </div>
        <div className="flex gap-2">
          <Button size="sm" variant="outline" className="gap-1.5 text-xs font-semibold" onClick={handleExportCSV}>
            <Download size={14} /> Export CSV
          </Button>
          <Button size="sm" variant="default" className="gap-1.5 text-xs font-semibold bg-emerald-600 hover:bg-emerald-700" onClick={handleExportExcel}>
            <FileSpreadsheet size={14} /> Export Excel (.xlsx)
          </Button>
        </div>
      </div>

      <div className="grid md:grid-cols-4 gap-6">
        {/* Reports Navigation */}
        <div className="space-y-1">
          <p className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground px-3 mb-1">Formal Financial Reports</p>
          {[
            { id: "trial-balance", label: "Trial Balance Sheet", icon: Scale },
            { id: "income-statement", label: "Income Statement (P&L)", icon: TrendingUp },
            { id: "balance-sheet", label: "Balance Sheet Statement", icon: DollarSign },
          ].map((rep) => {
            const Icon = rep.icon
            return (
              <button
                key={rep.id}
                onClick={() => setActiveReport(rep.id as ReportType)}
                className={`w-full text-left px-3 py-2 rounded-lg text-xs font-semibold flex items-center gap-2 transition-colors ${
                  activeReport === rep.id ? "bg-primary text-primary-foreground" : "text-muted-foreground hover:bg-accent hover:text-accent-foreground"
                }`}
              >
                <Icon size={14} /> {rep.label}
              </button>
            )
          })}

          <p className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground px-3 mt-4 mb-1">Operational Analytics</p>
          {[
            { id: "inventory", label: "Inventory Valuation" },
            { id: "sales", label: "Sales Performance" },
            { id: "purchase", label: "Procurement Analytics" },
            { id: "finance", label: "Chart of Accounts Summary" },
          ].map((rep) => (
            <button
              key={rep.id}
              onClick={() => setActiveReport(rep.id as ReportType)}
              className={`w-full text-left px-3 py-2 rounded-lg text-xs font-semibold transition-colors ${
                activeReport === rep.id ? "bg-primary text-primary-foreground" : "text-muted-foreground hover:bg-accent hover:text-accent-foreground"
              }`}
            >
              {rep.label}
            </button>
          ))}
        </div>

        {/* Report Preview Panel */}
        <div className="md:col-span-3">
          <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-xs font-bold capitalize flex items-center gap-2">
                <BarChart3 size={14} className="text-primary" />
                {activeReport.replace("-", " ").toUpperCase()} Report
              </CardTitle>
            </CardHeader>
            <CardContent>
              {isLoading ? (
                <p className="text-xs text-muted-foreground text-center py-8">Generating report data...</p>
              ) : (
                <div className="overflow-x-auto space-y-4">
                  {/* Trial Balance */}
                  {activeReport === "trial-balance" && Array.isArray(reportData) && (
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead className="text-xs font-bold">Account Code</TableHead>
                          <TableHead className="text-xs font-bold">Account Name</TableHead>
                          <TableHead className="text-xs font-bold">Type</TableHead>
                          <TableHead className="text-xs font-bold text-right">Debit</TableHead>
                          <TableHead className="text-xs font-bold text-right">Credit</TableHead>
                          <TableHead className="text-xs font-bold text-right">Net Balance</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {reportData.map((row: any, idx: number) => (
                          <TableRow key={idx}>
                            <TableCell className="text-xs font-bold font-mono">{row.code}</TableCell>
                            <TableCell className="text-xs font-medium">{row.name}</TableCell>
                            <TableCell className="text-xs capitalize">{row.type}</TableCell>
                            <TableCell className="text-xs font-mono text-right">${row.total_debit?.toLocaleString()}</TableCell>
                            <TableCell className="text-xs font-mono text-right">${row.total_credit?.toLocaleString()}</TableCell>
                            <TableCell className="text-xs font-mono font-bold text-right text-primary">${row.net_balance?.toLocaleString()}</TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  )}

                  {/* Income Statement */}
                  {activeReport === "income-statement" && reportData && (
                    <div className="space-y-3 max-w-lg mx-auto py-4">
                      <div className="flex justify-between border-b pb-2 text-xs">
                        <span className="font-semibold text-muted-foreground">Total Revenue / Sales</span>
                        <span className="font-bold text-emerald-600">${(reportData.total_revenue || 0).toLocaleString()}</span>
                      </div>
                      <div className="flex justify-between border-b pb-2 text-xs">
                        <span className="font-semibold text-muted-foreground">Cost of Goods Sold (COGS)</span>
                        <span className="font-bold text-rose-600">(${ (reportData.cogs || 0).toLocaleString() })</span>
                      </div>
                      <div className="flex justify-between border-b pb-2 text-xs bg-accent/50 p-2 rounded">
                        <span className="font-bold text-foreground">GROSS PROFIT</span>
                        <span className="font-bold text-primary">${(reportData.gross_profit || 0).toLocaleString()}</span>
                      </div>
                      <div className="flex justify-between border-b pb-2 text-xs">
                        <span className="font-semibold text-muted-foreground">Operating Expenses</span>
                        <span className="font-bold text-rose-600">(${ (reportData.operating_exp || 0).toLocaleString() })</span>
                      </div>
                      <div className="flex justify-between text-sm bg-primary/10 p-3 rounded-lg border border-primary/20">
                        <span className="font-bold text-primary">NET OPERATING INCOME</span>
                        <span className="font-extrabold text-primary">${(reportData.net_income || 0).toLocaleString()}</span>
                      </div>
                    </div>
                  )}

                  {/* Balance Sheet */}
                  {activeReport === "balance-sheet" && reportData && (
                    <div className="grid md:grid-cols-3 gap-4 py-4">
                      <Card className="bg-emerald-50/50 border-emerald-200">
                        <CardHeader className="py-3"><CardTitle className="text-xs font-bold text-emerald-800">Total Assets</CardTitle></CardHeader>
                        <CardContent><p className="text-xl font-bold text-emerald-700">${(reportData.total_assets || 0).toLocaleString()}</p></CardContent>
                      </Card>
                      <Card className="bg-rose-50/50 border-rose-200">
                        <CardHeader className="py-3"><CardTitle className="text-xs font-bold text-rose-800">Total Liabilities</CardTitle></CardHeader>
                        <CardContent><p className="text-xl font-bold text-rose-700">${(reportData.total_liabilities || 0).toLocaleString()}</p></CardContent>
                      </Card>
                      <Card className="bg-blue-50/50 border-blue-200">
                        <CardHeader className="py-3"><CardTitle className="text-xs font-bold text-blue-800">Total Equity</CardTitle></CardHeader>
                        <CardContent><p className="text-xl font-bold text-blue-700">${(reportData.total_equity || 0).toLocaleString()}</p></CardContent>
                      </Card>
                    </div>
                  )}

                  {/* Operational Tables */}
                  {activeReport === "inventory" && Array.isArray(reportData) && (
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead className="text-xs font-bold">SKU</TableHead>
                          <TableHead className="text-xs font-bold">Product Name</TableHead>
                          <TableHead className="text-xs font-bold">Warehouse</TableHead>
                          <TableHead className="text-xs font-bold text-right">Quantity</TableHead>
                          <TableHead className="text-xs font-bold text-right">Valuation</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {reportData.map((row: any, idx: number) => (
                          <TableRow key={idx}>
                            <TableCell className="text-xs font-bold">{row.sku}</TableCell>
                            <TableCell className="text-xs font-medium">{row.name}</TableCell>
                            <TableCell className="text-xs text-muted-foreground">{row.warehouse_name}</TableCell>
                            <TableCell className="text-xs text-right">{row.quantity}</TableCell>
                            <TableCell className="text-xs font-bold text-right text-primary">${row.valuation?.toLocaleString()}</TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  )}
                </div>
              )}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  )
}

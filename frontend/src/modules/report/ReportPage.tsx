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
import { BarChart3, Download, Eye, FileSpreadsheet } from "lucide-react"

type ReportType = "inventory" | "sales" | "purchase" | "finance"

export default function ReportPage() {
  const [activeReport, setActiveReport] = useState<ReportType>("inventory")

  // Fetch report data
  const { data: reportData = [], isLoading } = useQuery<any[]>({
    queryKey: ["report-data", activeReport],
    queryFn: async () => {
      const res = await api.get(`/reports/${activeReport}`)
      return res.data.data || []
    }
  })

  const getExportUrl = (type: ReportType) => {
    const token = localStorage.getItem("auth-token")
    const baseUrl = import.meta.env.VITE_API_URL || "http://localhost:8080/api/v1"
    return `${baseUrl}/reports/${type}/export?token=${token}`
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary">Analytical Reports</h1>
          <p className="text-xs text-muted-foreground">Analyze inventory valuation, sales orders pipeline, procurement orders, and general balance sheet sheets</p>
        </div>
        <div className="flex gap-2">
          <a href={getExportUrl(activeReport)} download>
            <Button size="sm" variant="outline" className="flex items-center gap-2 text-xs font-semibold">
              <Download size={14} />
              Export CSV
            </Button>
          </a>
        </div>
      </div>

      <div className="grid md:grid-cols-4 gap-6">
        {/* Reports Navigation */}
        <div className="space-y-1">
          {[
            { id: "inventory", label: "Inventory Valuation" },
            { id: "sales", label: "Sales Performance" },
            { id: "purchase", label: "Procurement Analytics" },
            { id: "finance", label: "General Balance Sheet" },
          ].map((rep) => (
            <button
              key={rep.id}
              onClick={() => setActiveReport(rep.id as ReportType)}
              className={`w-full text-left px-3 py-2 rounded-lg text-xs font-semibold transition-colors ${activeReport === rep.id ? "bg-primary text-primary-foreground" : "text-muted-foreground hover:bg-accent hover:text-accent-foreground"}`}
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
                {activeReport} Report Preview
              </CardTitle>
            </CardHeader>
            <CardContent>
              {isLoading ? (
                <p className="text-xs text-muted-foreground text-center py-8">Generating report data...</p>
              ) : reportData.length === 0 ? (
                <p className="text-xs text-muted-foreground text-center py-8">No matching logs for this report range.</p>
              ) : (
                <div className="overflow-x-auto">
                  {activeReport === "inventory" && (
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
                        {reportData.map((row, idx) => (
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

                  {activeReport === "sales" && (
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead className="text-xs font-bold">SO Number</TableHead>
                          <TableHead className="text-xs font-bold">SO Date</TableHead>
                          <TableHead className="text-xs font-bold">Customer Name</TableHead>
                          <TableHead className="text-xs font-bold text-right">Grand Total</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {reportData.map((row, idx) => (
                          <TableRow key={idx}>
                            <TableCell className="text-xs font-bold text-primary">{row.so_number}</TableCell>
                            <TableCell className="text-xs text-muted-foreground">{new Date(row.so_date).toLocaleDateString()}</TableCell>
                            <TableCell className="text-xs font-medium">{row.customer_name}</TableCell>
                            <TableCell className="text-xs font-bold text-right">${row.grand_total?.toLocaleString()}</TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  )}

                  {activeReport === "purchase" && (
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead className="text-xs font-bold">PO Number</TableHead>
                          <TableHead className="text-xs font-bold">PO Date</TableHead>
                          <TableHead className="text-xs font-bold">Supplier Name</TableHead>
                          <TableHead className="text-xs font-bold text-right">Grand Total</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {reportData.map((row, idx) => (
                          <TableRow key={idx}>
                            <TableCell className="text-xs font-bold text-primary">{row.po_number}</TableCell>
                            <TableCell className="text-xs text-muted-foreground">{new Date(row.po_date).toLocaleDateString()}</TableCell>
                            <TableCell className="text-xs font-medium">{row.supplier_name}</TableCell>
                            <TableCell className="text-xs font-bold text-right">${row.grand_total?.toLocaleString()}</TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  )}

                  {activeReport === "finance" && (
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead className="text-xs font-bold">Account Code</TableHead>
                          <TableHead className="text-xs font-bold">Account Name</TableHead>
                          <TableHead className="text-xs font-bold">Account Type</TableHead>
                          <TableHead className="text-xs font-bold text-right">Running Balance</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {reportData.map((row, idx) => (
                          <TableRow key={idx}>
                            <TableCell className="text-xs font-bold">{row.code}</TableCell>
                            <TableCell className="text-xs font-medium">{row.name}</TableCell>
                            <TableCell className="text-xs capitalize">{row.type}</TableCell>
                            <TableCell className="text-xs font-bold text-right text-green-600">${row.balance?.toLocaleString()}</TableCell>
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

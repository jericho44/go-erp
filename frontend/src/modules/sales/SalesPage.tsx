import { useState } from "react"
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import api from "@/services/api"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card"
import { 
  Table, 
  TableHeader, 
  TableRow, 
  TableHead, 
  TableBody, 
  TableCell 
} from "@/components/ui/table"
import { toast } from "sonner"
import { DollarSign, FileText, Send, Landmark } from "lucide-react"

export default function SalesPage() {
  const [activeTab, setActiveTab] = useState<"quotations" | "orders" | "deliveries" | "invoices">("orders")
  const [showAddForm, setShowAddForm] = useState(false)
  const queryClient = useQueryClient()

  // Queries
  const { data: quotations = [] } = useQuery<any[]>({
    queryKey: ["sales-quotations"],
    queryFn: async () => {
      const res = await api.get("/sales/quotations")
      return res.data.data
    }
  })

  const { data: orders = [] } = useQuery<any[]>({
    queryKey: ["sales-orders"],
    queryFn: async () => {
      const res = await api.get("/sales/orders")
      return res.data.data
    }
  })

  const { data: deliveries = [] } = useQuery<any[]>({
    queryKey: ["sales-deliveries"],
    queryFn: async () => {
      const res = await api.get("/sales/deliveries")
      return res.data.data
    }
  })

  const { data: invoices = [] } = useQuery<any[]>({
    queryKey: ["sales-invoices"],
    queryFn: async () => {
      const res = await api.get("/sales/invoices")
      return res.data.data
    }
  })

  // Dropdown options
  const { data: customers = [] } = useQuery<any[]>({
    queryKey: ["customers"],
    queryFn: async () => {
      const res = await api.get("/master/customers")
      return res.data.data
    }
  })

  const { data: warehouses = [] } = useQuery<any[]>({
    queryKey: ["warehouses"],
    queryFn: async () => {
      const res = await api.get("/master/warehouses")
      return res.data.data
    }
  })

  const { data: products = [] } = useQuery<any[]>({
    queryKey: ["products"],
    queryFn: async () => {
      const res = await api.get("/inventory/products")
      return res.data.data
    }
  })

  // Mutations
  const createSQMutation = useMutation({
    mutationFn: (req: any) => api.post("/sales/quotations", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["sales-quotations"] })
      toast.success("Sales Quotation created successfully")
      setShowAddForm(false)
    }
  })

  const createSOMutation = useMutation({
    mutationFn: (req: any) => api.post("/sales/orders", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["sales-orders"] })
      toast.success("Sales Order confirmed successfully")
      setShowAddForm(false)
    }
  })

  const createDOMutation = useMutation({
    mutationFn: (req: any) => api.post("/sales/deliveries", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["sales-deliveries"] })
      queryClient.invalidateQueries({ queryKey: ["stocks"] })
      toast.success("Delivery Order processed, inventory stock deducted")
      setShowAddForm(false)
    },
    onError: (err: any) => {
      toast.error(err.message || "Failed to process delivery. Check stock levels.")
    }
  })

  const createInvMutation = useMutation({
    mutationFn: (req: any) => api.post("/sales/invoices", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["sales-invoices"] })
      toast.success("Sales Invoice issued, bookkeeping ledger posted")
      setShowAddForm(false)
    }
  })

  const acceptSQMutation = useMutation({
    mutationFn: (uuid: string) => api.post(`/sales/quotations/${uuid}/accept`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["sales-quotations"] })
      toast.success("Quotation accepted by customer")
    }
  })

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary">Sales & Customer Pipelines</h1>
          <p className="text-xs text-muted-foreground">Manage quotes, customer sales orders, shipping fulfillment, and customer receivable invoices</p>
        </div>
        <Button size="sm" onClick={() => setShowAddForm(!showAddForm)}>
          <DollarSign size={16} className="mr-1" />
          {showAddForm ? "Cancel" : "Create Transaction"}
        </Button>
      </div>

      {/* Tabs */}
      <div className="flex gap-2 border-b pb-1 text-sm font-medium">
        <button 
          onClick={() => { setActiveTab("quotations"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "quotations" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Quotations
        </button>
        <button 
          onClick={() => { setActiveTab("orders"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "orders" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Sales Orders
        </button>
        <button 
          onClick={() => { setActiveTab("deliveries"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "deliveries" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Delivery Orders
        </button>
        <button 
          onClick={() => { setActiveTab("invoices"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "invoices" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Invoices (Receivable)
        </button>
      </div>

      {showAddForm ? (
        <Card className="max-w-2xl">
          <CardHeader>
            <CardTitle className="text-sm font-bold">New Sales Pipeline Entry Form</CardTitle>
          </CardHeader>
          <CardContent>
            {activeTab === "quotations" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createSQMutation.mutate({
                  customer_uuid: fd.get("customer_uuid") as string,
                  expiry_date: new Date(fd.get("expiry_date") as string),
                  items: [
                    {
                      product_uuid: fd.get("product_uuid") as string,
                      quantity: parseFloat(fd.get("quantity") as string),
                      price: parseFloat(fd.get("price") as string)
                    }
                  ]
                })
              }} className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Customer</label>
                    <select name="customer_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select customer</option>
                      {customers.map((c) => (
                        <option key={c.uuid} value={c.uuid}>{c.name}</option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Quotation Expiry Date</label>
                    <Input type="date" name="expiry_date" required />
                  </div>
                </div>
                <div className="grid grid-cols-3 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Product</label>
                    <select name="product_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select product</option>
                      {products.map((p) => (
                        <option key={p.uuid} value={p.uuid}>{p.name}</option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Quantity</label>
                    <Input type="number" name="quantity" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Quoted Price ($)</label>
                    <Input type="number" step="0.01" name="price" required />
                  </div>
                </div>
                <Button type="submit" size="sm" className="w-full">Issue Sales Quotation</Button>
              </form>
            )}

            {activeTab === "orders" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createSOMutation.mutate({
                  customer_uuid: fd.get("customer_uuid") as string,
                  sales_quotation_uuid: fd.get("sq_uuid") as string || undefined,
                  items: [
                    {
                      product_uuid: fd.get("product_uuid") as string,
                      quantity: parseFloat(fd.get("quantity") as string),
                      price: parseFloat(fd.get("price") as string)
                    }
                  ]
                })
              }} className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Customer</label>
                    <select name="customer_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select customer</option>
                      {customers.map((c) => (
                        <option key={c.uuid} value={c.uuid}>{c.name}</option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Link Quotation (Optional)</label>
                    <select name="sq_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs">
                      <option value="">None</option>
                      {quotations.filter(q => q.status === "accepted").map((q) => (
                        <option key={q.uuid} value={q.uuid}>{q.quotation_number}</option>
                      ))}
                    </select>
                  </div>
                </div>
                <div className="grid grid-cols-3 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Product</label>
                    <select name="product_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select product</option>
                      {products.map((p) => (
                        <option key={p.uuid} value={p.uuid}>{p.name}</option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Quantity</label>
                    <Input type="number" name="quantity" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Sales Unit Price ($)</label>
                    <Input type="number" step="0.01" name="price" required />
                  </div>
                </div>
                <Button type="submit" size="sm" className="w-full">Create Sales Order</Button>
              </form>
            )}

            {activeTab === "deliveries" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createDOMutation.mutate({
                  sales_order_uuid: fd.get("so_uuid") as string,
                  warehouse_uuid: fd.get("warehouse_uuid") as string,
                  items: [
                    {
                      product_uuid: fd.get("product_uuid") as string,
                      quantity_shipped: parseFloat(fd.get("quantity") as string)
                    }
                  ]
                })
              }} className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Sales Order</label>
                    <select name="so_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select SO</option>
                      {orders.map((o) => (
                        <option key={o.uuid} value={o.uuid}>{o.so_number}</option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Ship from Warehouse</label>
                    <select name="warehouse_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select warehouse</option>
                      {warehouses.map((w) => (
                        <option key={w.uuid} value={w.uuid}>{w.name}</option>
                      ))}
                    </select>
                  </div>
                </div>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Product</label>
                    <select name="product_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select product</option>
                      {products.map((p) => (
                        <option key={p.uuid} value={p.uuid}>{p.name}</option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Quantity Shipped</label>
                    <Input type="number" name="quantity" required />
                  </div>
                </div>
                <Button type="submit" size="sm" className="w-full">Release Delivery Order</Button>
              </form>
            )}

            {activeTab === "invoices" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createInvMutation.mutate({
                  sales_order_uuid: fd.get("so_uuid") as string,
                  invoice_number: fd.get("invoice_number") as string,
                  invoice_date: new Date(fd.get("invoice_date") as string),
                  due_date: new Date(fd.get("due_date") as string),
                })
              }} className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Sales Order</label>
                    <select name="so_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select SO</option>
                      {orders.map((o) => (
                        <option key={o.uuid} value={o.uuid}>{o.so_number}</option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Invoice Reference</label>
                    <Input name="invoice_number" placeholder="e.g. INV-CUST-1234" required />
                  </div>
                </div>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Invoice Date</label>
                    <Input type="date" name="invoice_date" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Due Date</label>
                    <Input type="date" name="due_date" required />
                  </div>
                </div>
                <Button type="submit" size="sm" className="w-full">Issue Customer Invoice</Button>
              </form>
            )}
          </CardContent>
        </Card>
      ) : (
        <Card>
          <CardContent className="pt-6">
            {activeTab === "quotations" && (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Quote Number</TableHead>
                    <TableHead className="text-xs font-bold">Customer</TableHead>
                    <TableHead className="text-xs font-bold text-right">Value</TableHead>
                    <TableHead className="text-xs font-bold">Status</TableHead>
                    <TableHead className="text-xs font-bold text-right">Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {quotations.map((q) => (
                    <TableRow key={q.uuid}>
                      <TableCell className="text-xs font-bold text-primary">{q.quotation_number}</TableCell>
                      <TableCell className="text-xs font-medium">{q.customer?.name || "Standard Customer"}</TableCell>
                      <TableCell className="text-xs font-semibold text-right">${q.grand_total.toLocaleString()}</TableCell>
                      <TableCell className="text-xs">
                        <span className={`px-2 py-0.5 rounded text-[10px] font-semibold ${q.status === "accepted" ? "bg-green-100 text-green-800" : "bg-amber-100 text-amber-800"}`}>
                          {q.status}
                        </span>
                      </TableCell>
                      <TableCell className="text-xs text-right">
                        {q.status === "draft" && (
                          <Button size="icon" className="h-6 w-16 text-[10px]" onClick={() => acceptSQMutation.mutate(q.uuid)}>
                            Accept
                          </Button>
                        )}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}

            {activeTab === "orders" && (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">SO Number</TableHead>
                    <TableHead className="text-xs font-bold">Date</TableHead>
                    <TableHead className="text-xs font-bold text-right">Grand Total</TableHead>
                    <TableHead className="text-xs font-bold">Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {orders.map((o) => (
                    <TableRow key={o.uuid}>
                      <TableCell className="text-xs font-bold text-primary">{o.so_number}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">{new Date(o.so_date).toLocaleDateString()}</TableCell>
                      <TableCell className="text-xs font-semibold text-right">${o.grand_total.toLocaleString()}</TableCell>
                      <TableCell className="text-xs">
                        <span className={`px-2 py-0.5 rounded text-[10px] font-semibold ${o.status === "completed" ? "bg-green-100 text-green-800" : "bg-blue-100 text-blue-800"}`}>
                          {o.status}
                        </span>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}

            {activeTab === "deliveries" && (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Delivery Number</TableHead>
                    <TableHead className="text-xs font-bold">Fulfillment Date</TableHead>
                    <TableHead className="text-xs font-bold">SO Link</TableHead>
                    <TableHead className="text-xs font-bold">Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {deliveries.map((d) => (
                    <TableRow key={d.uuid}>
                      <TableCell className="text-xs font-bold text-primary">{d.delivery_number}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">{new Date(d.delivery_date).toLocaleDateString()}</TableCell>
                      <TableCell className="text-xs font-medium">{d.so_number}</TableCell>
                      <TableCell className="text-xs">
                        <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-green-100 text-green-800">
                          {d.status}
                        </span>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}

            {activeTab === "invoices" && (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Invoice Number</TableHead>
                    <TableHead className="text-xs font-bold">Invoice Date</TableHead>
                    <TableHead className="text-xs font-bold text-right">Grand Total</TableHead>
                    <TableHead className="text-xs font-bold">Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {invoices.map((inv) => (
                    <TableRow key={inv.uuid}>
                      <TableCell className="text-xs font-bold text-primary">{inv.invoice_number}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">{new Date(inv.invoice_date).toLocaleDateString()}</TableCell>
                      <TableCell className="text-xs font-semibold text-right">${inv.grand_total.toLocaleString()}</TableCell>
                      <TableCell className="text-xs">
                        <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-green-100 text-green-800">
                          {inv.status}
                        </span>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </CardContent>
        </Card>
      )}
    </div>
  )
}

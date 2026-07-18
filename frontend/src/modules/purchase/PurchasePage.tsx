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
import { ShoppingCart, FileText, PackagePlus, Receipt } from "lucide-react"

export default function PurchasePage() {
  const [activeTab, setActiveTab] = useState<"requests" | "orders" | "receipts" | "invoices">("orders")
  const [showAddForm, setShowAddForm] = useState(false)
  const queryClient = useQueryClient()

  // Queries
  const { data: requests = [] } = useQuery<any[]>({
    queryKey: ["purchase-requests"],
    queryFn: async () => {
      const res = await api.get("/purchasing/requests")
      return res.data.data
    }
  })

  const { data: orders = [] } = useQuery<any[]>({
    queryKey: ["purchase-orders"],
    queryFn: async () => {
      const res = await api.get("/purchasing/orders")
      return res.data.data
    }
  })

  const { data: receipts = [] } = useQuery<any[]>({
    queryKey: ["purchase-receipts"],
    queryFn: async () => {
      const res = await api.get("/purchasing/receipts")
      return res.data.data
    }
  })

  const { data: invoices = [] } = useQuery<any[]>({
    queryKey: ["purchase-invoices"],
    queryFn: async () => {
      const res = await api.get("/purchasing/invoices")
      return res.data.data
    }
  })

  // Select helpers
  const { data: suppliers = [] } = useQuery<any[]>({
    queryKey: ["suppliers"],
    queryFn: async () => {
      const res = await api.get("/master/suppliers")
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
  const createPRMutation = useMutation({
    mutationFn: (req: any) => api.post("/purchasing/requests", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["purchase-requests"] })
      toast.success("Purchase Request submitted successfully")
      setShowAddForm(false)
    }
  })

  const createPOMutation = useMutation({
    mutationFn: (req: any) => api.post("/purchasing/orders", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["purchase-orders"] })
      toast.success("Purchase Order issued successfully")
      setShowAddForm(false)
    }
  })

  const createGRMutation = useMutation({
    mutationFn: (req: any) => api.post("/purchasing/receipts", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["purchase-receipts"] })
      queryClient.invalidateQueries({ queryKey: ["stocks"] })
      toast.success("Goods Receipt completed, inventory stock updated")
      setShowAddForm(false)
    }
  })

  const createInvMutation = useMutation({
    mutationFn: (req: any) => api.post("/purchasing/invoices", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["purchase-invoices"] })
      toast.success("Purchase Invoice created, bookkeeping ledger posted")
      setShowAddForm(false)
    }
  })

  const approvePRMutation = useMutation({
    mutationFn: (uuid: string) => api.post(`/purchasing/requests/${uuid}/approve`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["purchase-requests"] })
      toast.success("Purchase Request approved")
    }
  })

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary">Purchasing & Procurement</h1>
          <p className="text-xs text-muted-foreground">Manage purchase requests, purchase orders, goods intake receipts, and accounts payable invoices</p>
        </div>
        <Button size="sm" onClick={() => setShowAddForm(!showAddForm)}>
          <ShoppingCart size={16} className="mr-1" />
          {showAddForm ? "Cancel" : "Create Transaction"}
        </Button>
      </div>

      {/* Tabs */}
      <div className="flex gap-2 border-b pb-1 text-sm font-medium">
        <button 
          onClick={() => { setActiveTab("requests"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "requests" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Purchase Requests
        </button>
        <button 
          onClick={() => { setActiveTab("orders"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "orders" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Purchase Orders
        </button>
        <button 
          onClick={() => { setActiveTab("receipts"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "receipts" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Goods Receipts
        </button>
        <button 
          onClick={() => { setActiveTab("invoices"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "invoices" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Invoices (Payable)
        </button>
      </div>

      {showAddForm ? (
        <Card className="max-w-2xl">
          <CardHeader>
            <CardTitle className="text-sm font-bold">New Purchasing Entry Form</CardTitle>
          </CardHeader>
          <CardContent>
            {activeTab === "requests" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createPRMutation.mutate({
                  required_date: new Date(fd.get("required_date") as string),
                  notes: fd.get("notes") as string,
                  items: [
                    {
                      product_uuid: fd.get("product_uuid") as string,
                      quantity: parseFloat(fd.get("quantity") as string)
                    }
                  ]
                })
              }} className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Required Date</label>
                    <Input type="date" name="required_date" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Product</label>
                    <select name="product_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select product</option>
                      {products.map((p) => (
                        <option key={p.uuid} value={p.uuid}>{p.name} ({p.sku})</option>
                      ))}
                    </select>
                  </div>
                </div>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Quantity</label>
                    <Input type="number" name="quantity" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Notes</label>
                    <Input name="notes" placeholder="Remarks" />
                  </div>
                </div>
                <Button type="submit" size="sm" className="w-full">Submit Purchase Request</Button>
              </form>
            )}

            {activeTab === "orders" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createPOMutation.mutate({
                  supplier_uuid: fd.get("supplier_uuid") as string,
                  purchase_request_uuid: fd.get("pr_uuid") as string || undefined,
                  notes: fd.get("notes") as string,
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
                    <label className="text-xs font-semibold block mb-1">Supplier</label>
                    <select name="supplier_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select supplier</option>
                      {suppliers.map((s) => (
                        <option key={s.uuid} value={s.uuid}>{s.name}</option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Purchase Request (Optional)</label>
                    <select name="pr_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs">
                      <option value="">None</option>
                      {requests.filter(r => r.status === "approved").map((r) => (
                        <option key={r.uuid} value={r.uuid}>{r.request_number}</option>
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
                    <label className="text-xs font-semibold block mb-1">Unit Price ($)</label>
                    <Input type="number" step="0.01" name="price" required />
                  </div>
                </div>
                <Input name="notes" placeholder="Notes" />
                <Button type="submit" size="sm" className="w-full">Create Purchase Order</Button>
              </form>
            )}

            {activeTab === "receipts" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createGRMutation.mutate({
                  purchase_order_uuid: fd.get("po_uuid") as string,
                  warehouse_uuid: fd.get("warehouse_uuid") as string,
                  items: [
                    {
                      product_uuid: fd.get("product_uuid") as string,
                      quantity_received: parseFloat(fd.get("quantity") as string)
                    }
                  ]
                })
              }} className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Purchase Order</label>
                    <select name="po_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select PO</option>
                      {orders.map((o) => (
                        <option key={o.uuid} value={o.uuid}>{o.po_number}</option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Intake Warehouse</label>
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
                    <label className="text-xs font-semibold block mb-1">Quantity Received</label>
                    <Input type="number" name="quantity" required />
                  </div>
                </div>
                <Button type="submit" size="sm" className="w-full">Complete Goods Receipt</Button>
              </form>
            )}

            {activeTab === "invoices" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createInvMutation.mutate({
                  purchase_order_uuid: fd.get("po_uuid") as string,
                  invoice_number: fd.get("invoice_number") as string,
                  invoice_date: new Date(fd.get("invoice_date") as string),
                  due_date: new Date(fd.get("due_date") as string),
                })
              }} className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Purchase Order</label>
                    <select name="po_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select PO</option>
                      {orders.map((o) => (
                        <option key={o.uuid} value={o.uuid}>{o.po_number}</option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Invoice Code</label>
                    <Input name="invoice_number" placeholder="e.g. INV-SUPP-1234" required />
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
                <Button type="submit" size="sm" className="w-full">Issue Supplier Invoice</Button>
              </form>
            )}
          </CardContent>
        </Card>
      ) : (
        <Card>
          <CardContent className="pt-6">
            {activeTab === "requests" && (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Request Number</TableHead>
                    <TableHead className="text-xs font-bold">Request Date</TableHead>
                    <TableHead className="text-xs font-bold">Status</TableHead>
                    <TableHead className="text-xs font-bold text-right">Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {requests.map((r) => (
                    <TableRow key={r.uuid}>
                      <TableCell className="text-xs font-bold text-primary">{r.request_number}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">{new Date(r.request_date).toLocaleDateString()}</TableCell>
                      <TableCell className="text-xs">
                        <span className={`px-2 py-0.5 rounded text-[10px] font-semibold ${r.status === "approved" ? "bg-green-100 text-green-800" : "bg-amber-100 text-amber-800"}`}>
                          {r.status}
                        </span>
                      </TableCell>
                      <TableCell className="text-xs text-right">
                        {r.status === "draft" && (
                          <Button size="icon" className="h-6 w-16 text-[10px]" onClick={() => approvePRMutation.mutate(r.uuid)}>
                            Approve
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
                    <TableHead className="text-xs font-bold">PO Number</TableHead>
                    <TableHead className="text-xs font-bold">Date</TableHead>
                    <TableHead className="text-xs font-bold text-right">Grand Total</TableHead>
                    <TableHead className="text-xs font-bold">Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {orders.map((o) => (
                    <TableRow key={o.uuid}>
                      <TableCell className="text-xs font-bold text-primary">{o.po_number}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">{new Date(o.po_date).toLocaleDateString()}</TableCell>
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

            {activeTab === "receipts" && (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Receipt Number</TableHead>
                    <TableHead className="text-xs font-bold">Date</TableHead>
                    <TableHead className="text-xs font-bold">PO Link</TableHead>
                    <TableHead className="text-xs font-bold">Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {receipts.map((rc) => (
                    <TableRow key={rc.uuid}>
                      <TableCell className="text-xs font-bold text-primary">{rc.receipt_number}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">{new Date(rc.receipt_date).toLocaleDateString()}</TableCell>
                      <TableCell className="text-xs font-medium">{rc.po_number}</TableCell>
                      <TableCell className="text-xs">
                        <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-green-100 text-green-800">
                          {rc.status}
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

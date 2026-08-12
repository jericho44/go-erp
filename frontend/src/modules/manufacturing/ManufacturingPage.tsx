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
import { Factory, Plus, Play, Package, FileText, CheckCircle2 } from "lucide-react"

type BOMItem = {
  uuid: string
  product_uuid: string
  product_name: string
  product_sku: string
  quantity: number
}

type BOM = {
  uuid: string
  product_uuid: string
  product_name: string
  code: string
  name: string
  yield_quantity: number
  description: string
  status: string
  items?: BOMItem[]
}

type ProductionOrder = {
  uuid: string
  order_number: string
  bom_name: string
  product_name: string
  order_date: string
  planned_quantity: number
  actual_quantity: number
  status: string
  notes: string
}

export default function ManufacturingPage() {
  const queryClient = useQueryClient()
  const [activeTab, setActiveTab] = useState<"bom" | "orders">("bom")
  const [isBOMModalOpen, setIsBOMModalOpen] = useState(false)
  const [isOrderModalOpen, setIsOrderModalOpen] = useState(false)
  const [selectedBOMForOrder, setSelectedBOMForOrder] = useState<string>("")
  const [selectedOrderForExec, setSelectedOrderForExec] = useState<ProductionOrder | null>(null)

  // Fetch Products
  const { data: products = [] } = useQuery<any[]>({
    queryKey: ["products-list"],
    queryFn: async () => {
      const res = await api.get("/inventory/products?per_page=100")
      return res.data.data
    }
  })

  // Fetch Warehouses
  const { data: warehouses = [] } = useQuery<any[]>({
    queryKey: ["warehouses-list"],
    queryFn: async () => {
      const res = await api.get("/master/warehouses?per_page=50")
      return res.data.data
    }
  })

  // Fetch BOMs
  const { data: boms = [], isLoading: isLoadingBOMs } = useQuery<BOM[]>({
    queryKey: ["manufacturing-boms"],
    queryFn: async () => {
      const res = await api.get("/manufacturing/bom")
      return res.data.data
    }
  })

  // Fetch Production Orders
  const { data: orders = [], isLoading: isLoadingOrders } = useQuery<ProductionOrder[]>({
    queryKey: ["manufacturing-orders"],
    queryFn: async () => {
      const res = await api.get("/manufacturing/orders")
      return res.data.data
    }
  })

  // Create BOM Mutation
  const createBOMMutation = useMutation({
    mutationFn: (newBOM: any) => api.post("/manufacturing/bom", newBOM),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["manufacturing-boms"] })
      toast.success("Bill of Materials created successfully")
      setIsBOMModalOpen(false)
    },
    onError: (err: any) => {
      toast.error(err?.response?.data?.message || "Failed to create BOM")
    }
  })

  // Create Order Mutation
  const createOrderMutation = useMutation({
    mutationFn: (newOrder: any) => api.post("/manufacturing/orders", newOrder),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["manufacturing-orders"] })
      toast.success("Production order created successfully")
      setIsOrderModalOpen(false)
    },
    onError: (err: any) => {
      toast.error(err?.response?.data?.message || "Failed to create production order")
    }
  })

  // Execute Order Mutation
  const executeOrderMutation = useMutation({
    mutationFn: ({ uuid, payload }: { uuid: string; payload: any }) => 
      api.post(`/manufacturing/orders/${uuid}/execute`, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["manufacturing-orders"] })
      queryClient.invalidateQueries({ queryKey: ["inventory-stock"] })
      toast.success("Production executed and stock updated!")
      setSelectedOrderForExec(null)
    },
    onError: (err: any) => {
      toast.error(err?.response?.data?.message || "Failed to execute production")
    }
  })

  const [bomItems, setBOMItems] = useState<{ product_uuid: string; quantity: number }[]>([
    { product_uuid: "", quantity: 1 }
  ])

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary flex items-center gap-2">
            <Factory className="h-6 w-6 text-primary" />
            Manufacturing & Production (BOM)
          </h1>
          <p className="text-xs text-muted-foreground">Manage Bill of Materials (BOM), production planning, and raw material deduction execution</p>
        </div>
        <div className="flex gap-2">
          {activeTab === "bom" ? (
            <Button size="sm" onClick={() => setIsBOMModalOpen(true)} className="gap-1">
              <Plus size={14} /> Create BOM
            </Button>
          ) : (
            <Button size="sm" onClick={() => setIsOrderModalOpen(true)} className="gap-1">
              <Plus size={14} /> Create Work Order
            </Button>
          )}
        </div>
      </div>

      {/* Tabs Header */}
      <div className="flex border-b space-x-4 text-xs font-semibold">
        <button
          onClick={() => setActiveTab("bom")}
          className={`pb-2 flex items-center gap-1.5 transition-colors border-b-2 ${
            activeTab === "bom"
              ? "border-primary text-primary font-bold"
              : "border-transparent text-muted-foreground hover:text-foreground"
          }`}
        >
          <FileText size={14} /> Bill of Materials (BOM Recipes)
        </button>
        <button
          onClick={() => setActiveTab("orders")}
          className={`pb-2 flex items-center gap-1.5 transition-colors border-b-2 ${
            activeTab === "orders"
              ? "border-primary text-primary font-bold"
              : "border-transparent text-muted-foreground hover:text-foreground"
          }`}
        >
          <Package size={14} /> Production Orders (Work Orders)
        </button>
      </div>

      {/* TAB 1: BOM */}
      {activeTab === "bom" && (
        <Card>
          <CardHeader>
            <CardTitle className="text-sm font-bold">Registered Bill of Materials</CardTitle>
          </CardHeader>
          <CardContent>
            {isLoadingBOMs ? (
              <p className="text-xs text-muted-foreground py-6 text-center">Loading BOMs...</p>
            ) : boms.length === 0 ? (
              <p className="text-xs text-muted-foreground py-6 text-center">No BOM recipes defined yet.</p>
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Code</TableHead>
                    <TableHead className="text-xs font-bold">BOM Name</TableHead>
                    <TableHead className="text-xs font-bold">Target Product</TableHead>
                    <TableHead className="text-xs font-bold">Yield Qty</TableHead>
                    <TableHead className="text-xs font-bold">Materials Needed</TableHead>
                    <TableHead className="text-xs font-bold text-center">Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {boms.map((b) => (
                    <TableRow key={b.uuid}>
                      <TableCell className="text-xs font-mono font-bold">{b.code}</TableCell>
                      <TableCell className="text-xs font-medium">{b.name}</TableCell>
                      <TableCell className="text-xs font-semibold text-primary">{b.product_name}</TableCell>
                      <TableCell className="text-xs font-bold">{b.yield_quantity} units</TableCell>
                      <TableCell className="text-xs">
                        <div className="space-y-0.5">
                          {b.items?.map((it) => (
                            <span key={it.uuid} className="block text-[11px] text-muted-foreground">
                              • {it.product_name} ({it.quantity} qty)
                            </span>
                          ))}
                        </div>
                      </TableCell>
                      <TableCell className="text-xs text-center">
                        <span className="px-2 py-0.5 rounded bg-emerald-100 text-emerald-800 text-[10px] font-bold uppercase">
                          {b.status}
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

      {/* TAB 2: Production Orders */}
      {activeTab === "orders" && (
        <Card>
          <CardHeader>
            <CardTitle className="text-sm font-bold">Work Orders & Production Execution</CardTitle>
          </CardHeader>
          <CardContent>
            {isLoadingOrders ? (
              <p className="text-xs text-muted-foreground py-6 text-center">Loading Work Orders...</p>
            ) : orders.length === 0 ? (
              <p className="text-xs text-muted-foreground py-6 text-center">No production orders created yet.</p>
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Order #</TableHead>
                    <TableHead className="text-xs font-bold">BOM / Product</TableHead>
                    <TableHead className="text-xs font-bold">Order Date</TableHead>
                    <TableHead className="text-xs font-bold">Planned Qty</TableHead>
                    <TableHead className="text-xs font-bold">Actual Produced</TableHead>
                    <TableHead className="text-xs font-bold text-center">Status</TableHead>
                    <TableHead className="text-xs font-bold text-right">Action</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {orders.map((o) => (
                    <TableRow key={o.uuid}>
                      <TableCell className="text-xs font-mono font-bold text-primary">{o.order_number}</TableCell>
                      <TableCell className="text-xs font-medium">
                        <div>{o.bom_name}</div>
                        <div className="text-[10px] text-muted-foreground">{o.product_name}</div>
                      </TableCell>
                      <TableCell className="text-xs">{new Date(o.order_date).toLocaleDateString()}</TableCell>
                      <TableCell className="text-xs font-bold">{o.planned_quantity} units</TableCell>
                      <TableCell className="text-xs font-bold text-emerald-600">{o.actual_quantity || 0} units</TableCell>
                      <TableCell className="text-xs text-center">
                        <span className={`px-2 py-0.5 rounded text-[10px] font-bold uppercase ${
                          o.status === "completed" 
                            ? "bg-emerald-100 text-emerald-800" 
                            : "bg-amber-100 text-amber-800"
                        }`}>
                          {o.status}
                        </span>
                      </TableCell>
                      <TableCell className="text-xs text-right">
                        {o.status !== "completed" && (
                          <Button 
                            size="sm" 
                            variant="default"
                            className="gap-1 h-7 text-xs bg-emerald-600 hover:bg-emerald-700"
                            onClick={() => setSelectedOrderForExec(o)}
                          >
                            <Play size={12} /> Run Production
                          </Button>
                        )}
                        {o.status === "completed" && (
                          <span className="text-[11px] text-muted-foreground flex items-center justify-end gap-1 font-semibold text-emerald-600">
                            <CheckCircle2 size={12} /> Executed
                          </span>
                        )}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </CardContent>
        </Card>
      )}

      {/* CREATE BOM MODAL */}
      {isBOMModalOpen && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
          <div className="bg-background border rounded-xl shadow-lg max-w-lg w-full p-6 space-y-4 max-h-[90vh] overflow-y-auto">
            <h2 className="text-base font-bold flex items-center gap-2">
              <Factory size={18} className="text-primary" /> Create Bill of Materials (BOM)
            </h2>
            <form onSubmit={(e) => {
              e.preventDefault()
              const fd = new FormData(e.currentTarget)
              createBOMMutation.mutate({
                product_uuid: fd.get("product_uuid"),
                code: fd.get("code"),
                name: fd.get("name"),
                yield_quantity: Number(fd.get("yield_quantity")),
                description: fd.get("description"),
                items: bomItems.filter(i => i.product_uuid && i.quantity > 0)
              })
            }} className="space-y-3">
              <div>
                <label className="text-xs font-semibold block mb-1">Target Product (Finished Goods)</label>
                <select name="product_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                  <option value="">Select Finished Goods Product</option>
                  {products.map((p) => (
                    <option key={p.uuid} value={p.uuid}>{p.name} ({p.sku})</option>
                  ))}
                </select>
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="text-xs font-semibold block mb-1">BOM Code</label>
                  <Input name="code" placeholder="e.g. BOM-LAPTOP-01" required />
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">Yield Quantity (Batch Output)</label>
                  <Input name="yield_quantity" type="number" step="0.1" defaultValue="1" required />
                </div>
              </div>

              <div>
                <label className="text-xs font-semibold block mb-1">BOM Name / Description</label>
                <Input name="name" placeholder="e.g. Assembly Recipe for Laptop Pro" required />
              </div>

              <div className="border-t pt-3">
                <div className="flex justify-between items-center mb-2">
                  <label className="text-xs font-bold text-primary">Raw Material Ingredients</label>
                  <Button type="button" size="sm" variant="outline" className="h-6 text-[10px]" onClick={() => setBOMItems([...bomItems, { product_uuid: "", quantity: 1 }])}>
                    + Add Material
                  </Button>
                </div>
                {bomItems.map((item, idx) => (
                  <div key={idx} className="flex gap-2 mb-2 items-center">
                    <select
                      value={item.product_uuid}
                      onChange={(e) => {
                        const updated = [...bomItems]
                        updated[idx].product_uuid = e.target.value
                        setBOMItems(updated)
                      }}
                      className="flex-1 bg-background border rounded px-2 py-1 text-xs"
                      required
                    >
                      <option value="">Select Raw Material</option>
                      {products.map((p) => (
                        <option key={p.uuid} value={p.uuid}>{p.name} ({p.sku})</option>
                      ))}
                    </select>
                    <Input
                      type="number"
                      step="0.01"
                      placeholder="Qty"
                      className="w-20 text-xs"
                      value={item.quantity}
                      onChange={(e) => {
                        const updated = [...bomItems]
                        updated[idx].quantity = Number(e.target.value)
                        setBOMItems(updated)
                      }}
                      required
                    />
                  </div>
                ))}
              </div>

              <div className="flex justify-end gap-2 pt-2 border-t">
                <Button type="button" variant="outline" size="sm" onClick={() => setIsBOMModalOpen(false)}>Cancel</Button>
                <Button type="submit" size="sm" disabled={createBOMMutation.isPending}>Save BOM</Button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* CREATE WORK ORDER MODAL */}
      {isOrderModalOpen && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
          <div className="bg-background border rounded-xl shadow-lg max-w-md w-full p-6 space-y-4">
            <h2 className="text-base font-bold flex items-center gap-2">
              <Package size={18} className="text-primary" /> Create Production Work Order
            </h2>
            <form onSubmit={(e) => {
              e.preventDefault()
              const fd = new FormData(e.currentTarget)
              createOrderMutation.mutate({
                bom_uuid: fd.get("bom_uuid"),
                planned_quantity: Number(fd.get("planned_quantity")),
                order_date: new Date(fd.get("order_date") as string).toISOString(),
                notes: fd.get("notes")
              })
            }} className="space-y-3">
              <div>
                <label className="text-xs font-semibold block mb-1">Select BOM Recipe</label>
                <select name="bom_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                  <option value="">Select BOM Recipe</option>
                  {boms.map((b) => (
                    <option key={b.uuid} value={b.uuid}>{b.name} ({b.code}) - Produces {b.product_name}</option>
                  ))}
                </select>
              </div>

              <div>
                <label className="text-xs font-semibold block mb-1">Planned Production Quantity</label>
                <Input name="planned_quantity" type="number" defaultValue="10" min="1" required />
              </div>

              <div>
                <label className="text-xs font-semibold block mb-1">Planned Order Date</label>
                <Input name="order_date" type="date" defaultValue={new Date().toISOString().split("T")[0]} required />
              </div>

              <div>
                <label className="text-xs font-semibold block mb-1">Notes</label>
                <Input name="notes" placeholder="e.g. Production Batch #12 for Q3 Stock" />
              </div>

              <div className="flex justify-end gap-2 pt-2 border-t">
                <Button type="button" variant="outline" size="sm" onClick={() => setIsOrderModalOpen(false)}>Cancel</Button>
                <Button type="submit" size="sm" disabled={createOrderMutation.isPending}>Create Order</Button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* EXECUTE PRODUCTION MODAL */}
      {selectedOrderForExec && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
          <div className="bg-background border rounded-xl shadow-lg max-w-md w-full p-6 space-y-4">
            <h2 className="text-base font-bold text-emerald-600 flex items-center gap-2">
              <Play size={18} /> Execute Production Order #{selectedOrderForExec.order_number}
            </h2>
            <p className="text-xs text-muted-foreground">
              Executing will automatically deduct raw materials from the selected warehouse and add finished goods to stock.
            </p>
            <form onSubmit={(e) => {
              e.preventDefault()
              const fd = new FormData(e.currentTarget)
              executeOrderMutation.mutate({
                uuid: selectedOrderForExec.uuid,
                payload: {
                  warehouse_uuid: fd.get("warehouse_uuid"),
                  actual_quantity: Number(fd.get("actual_quantity"))
                }
              })
            }} className="space-y-3">
              <div>
                <label className="text-xs font-semibold block mb-1">Target Warehouse</label>
                <select name="warehouse_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                  <option value="">Select Warehouse</option>
                  {warehouses.map((w: any) => (
                    <option key={w.uuid} value={w.uuid}>{w.name} ({w.code})</option>
                  ))}
                </select>
              </div>

              <div>
                <label className="text-xs font-semibold block mb-1">Actual Produced Quantity</label>
                <Input name="actual_quantity" type="number" step="0.1" defaultValue={selectedOrderForExec.planned_quantity} required />
              </div>

              <div className="flex justify-end gap-2 pt-2 border-t">
                <Button type="button" variant="outline" size="sm" onClick={() => setSelectedOrderForExec(null)}>Cancel</Button>
                <Button type="submit" size="sm" className="bg-emerald-600 hover:bg-emerald-700" disabled={executeOrderMutation.isPending}>Confirm & Run</Button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}

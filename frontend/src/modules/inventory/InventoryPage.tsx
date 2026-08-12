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
import { Package, History, Info, ChevronRight } from "lucide-react"

type Product = {
  uuid: string
  name: string
  sku: string
  barcode: string
  purchase_price: number
  sales_price: number
  unit?: { name: string; code: string }
  status: string
}

export default function InventoryPage() {
  const [activeTab, setActiveTab] = useState<"products" | "stocks" | "movements" | "adjustments">("products")
  const [showAddForm, setShowAddForm] = useState(false)
  const [selectedProductUUID, setSelectedProductUUID] = useState<string | null>(null)
  const queryClient = useQueryClient()

  // Queries for select lists
  const { data: categories = [] } = useQuery<any[]>({
    queryKey: ["categories"],
    queryFn: async () => {
      const res = await api.get("/master/categories")
      return res.data.data
    }
  })

  const { data: units = [] } = useQuery<any[]>({
    queryKey: ["units"],
    queryFn: async () => {
      const res = await api.get("/master/units")
      return res.data.data
    }
  })

  const { data: brands = [] } = useQuery<any[]>({
    queryKey: ["brands"],
    queryFn: async () => {
      const res = await api.get("/master/brands")
      return res.data.data
    }
  })

  const { data: products = [], isLoading } = useQuery<Product[]>({
    queryKey: ["products"],
    queryFn: async () => {
      const res = await api.get("/inventory/products")
      return res.data.data
    }
  })

  const { data: stocks = [] } = useQuery<any[]>({
    queryKey: ["stocks", selectedProductUUID],
    queryFn: async () => {
      if (!selectedProductUUID) return []
      const res = await api.get(`/inventory/stock?product_uuid=${selectedProductUUID}`)
      return res.data.data ? [res.data.data] : []
    },
    enabled: !!selectedProductUUID
  })

  const { data: movements = [] } = useQuery<any[]>({
    queryKey: ["movements", selectedProductUUID],
    queryFn: async () => {
      if (!selectedProductUUID) return []
      const res = await api.get(`/inventory/products/${selectedProductUUID}/movements`)
      return res.data.data
    },
    enabled: !!selectedProductUUID && activeTab === "movements"
  })

  const createProductMutation = useMutation({
    mutationFn: (req: any) => api.post("/inventory/products", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["products"] })
      toast.success("Product registered successfully")
      setShowAddForm(false)
    }
  })

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary">Warehouse Inventory</h1>
          <p className="text-xs text-muted-foreground">Manage product catalogs, stock balances, and stock movements log</p>
        </div>
        <Button size="sm" onClick={() => setShowAddForm(!showAddForm)}>
          <Package size={16} className="mr-1" />
          {showAddForm ? "View Products" : "Add Product"}
        </Button>
      </div>

      {/* Tabs */}
      <div className="flex gap-2 border-b pb-1 text-sm font-medium">
        <button 
          onClick={() => setActiveTab("products")}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "products" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Product Catalog
        </button>
        <button 
          onClick={() => {
            setActiveTab("stocks")
            if (products.length > 0 && !selectedProductUUID) {
              setSelectedProductUUID(products[0].uuid)
            }
          }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "stocks" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Stock Balances
        </button>
        <button 
          onClick={() => {
            setActiveTab("movements")
            if (products.length > 0 && !selectedProductUUID) {
              setSelectedProductUUID(products[0].uuid)
            }
          }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "movements" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Movements Log
        </button>
        <button 
          onClick={() => setActiveTab("adjustments")}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "adjustments" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Stock Opname / Adjustments
        </button>
      </div>

      {showAddForm ? (
        <Card className="max-w-2xl">
          <CardHeader><CardTitle className="text-sm font-bold">Register New Catalog Item</CardTitle></CardHeader>
          <CardContent>
            <form onSubmit={(e) => {
              e.preventDefault()
              const fd = new FormData(e.currentTarget)
              createProductMutation.mutate({
                name: fd.get("name") as string,
                sku: fd.get("sku") as string,
                barcode: fd.get("barcode") as string,
                purchase_price: parseFloat(fd.get("purchase_price") as string),
                sales_price: parseFloat(fd.get("sales_price") as string),
                category_uuid: fd.get("category_uuid") as string,
                unit_uuid: fd.get("unit_uuid") as string,
                brand_uuid: fd.get("brand_uuid") as string,
                status: "active"
              })
            }} className="space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="text-xs font-semibold block mb-1">Product Name</label>
                  <Input name="name" required />
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">SKU Code</label>
                  <Input name="sku" placeholder="e.g. SKU-PROD-001" required />
                </div>
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="text-xs font-semibold block mb-1">Purchase Price ($)</label>
                  <Input name="purchase_price" type="number" step="0.01" required />
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">Sales Price ($)</label>
                  <Input name="sales_price" type="number" step="0.01" required />
                </div>
              </div>
              <div>
                <label className="text-xs font-semibold block mb-1">UPC / Barcode</label>
                <Input name="barcode" />
              </div>

              <div className="grid grid-cols-3 gap-4">
                <div>
                  <label className="text-xs font-semibold block mb-1">Category</label>
                  <select name="category_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                    <option value="">Select category</option>
                    {categories.map((c: any) => (
                      <option key={c.uuid} value={c.uuid}>{c.name}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">Unit of Measure (UoM)</label>
                  <select name="unit_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                    <option value="">Select UoM</option>
                    {units.map((u: any) => (
                      <option key={u.uuid} value={u.uuid}>{u.name}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">Brand</label>
                  <select name="brand_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                    <option value="">Select brand</option>
                    {brands.map((b: any) => (
                      <option key={b.uuid} value={b.uuid}>{b.name}</option>
                    ))}
                  </select>
                </div>
              </div>

              <Button type="submit" size="sm" className="w-full">Register Product</Button>
            </form>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-4">
          {activeTab === "products" && (
            <Card>
              <CardContent className="pt-6">
                {isLoading ? (
                  <p className="text-xs text-muted-foreground text-center py-6">Loading products...</p>
                ) : products.length === 0 ? (
                  <p className="text-xs text-muted-foreground text-center py-6">No products registered.</p>
                ) : (
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="text-xs font-bold">SKU</TableHead>
                        <TableHead className="text-xs font-bold">Name</TableHead>
                        <TableHead className="text-xs font-bold">Purchase Price</TableHead>
                        <TableHead className="text-xs font-bold">Sales Price</TableHead>
                        <TableHead className="text-xs font-bold">UoM</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {products.map((p) => (
                        <TableRow key={p.uuid} className="hover:bg-accent/40 cursor-pointer" onClick={() => {
                          setSelectedProductUUID(p.uuid)
                          setActiveTab("stocks")
                        }}>
                          <TableCell className="text-xs font-bold text-primary">{p.sku}</TableCell>
                          <TableCell className="text-xs font-medium">{p.name}</TableCell>
                          <TableCell className="text-xs">${p.purchase_price}</TableCell>
                          <TableCell className="text-xs">${p.sales_price}</TableCell>
                          <TableCell className="text-xs">{p.unit?.code || "PCS"}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                )}
              </CardContent>
            </Card>
          )}

          {activeTab === "stocks" && (
            <div className="grid md:grid-cols-3 gap-6">
              <div>
                <h3 className="font-semibold text-xs mb-2">Select Product</h3>
                <div className="space-y-1">
                  {products.map((p) => (
                    <button
                      key={p.uuid}
                      onClick={() => setSelectedProductUUID(p.uuid)}
                      className={`w-full text-left px-3 py-2 rounded-lg text-xs font-medium border flex items-center justify-between ${selectedProductUUID === p.uuid ? "bg-accent border-primary" : "bg-card"}`}
                    >
                      <span>{p.name}</span>
                      <ChevronRight size={12} />
                    </button>
                  ))}
                </div>
              </div>
              <div className="md:col-span-2">
                <Card>
                  <CardHeader><CardTitle className="text-xs font-bold">Stock Inventory Balances</CardTitle></CardHeader>
                  <CardContent>
                    {stocks.length === 0 ? (
                      <p className="text-xs text-muted-foreground text-center py-6">No stock records found for this product.</p>
                    ) : (
                      <Table>
                        <TableHeader>
                          <TableRow>
                            <TableHead className="text-xs font-bold">Warehouse</TableHead>
                            <TableHead className="text-xs font-bold text-right">Physical Quantity</TableHead>
                          </TableRow>
                        </TableHeader>
                        <TableBody>
                          {stocks.map((s: any, idx: number) => (
                            <TableRow key={idx}>
                              <TableCell className="text-xs font-medium">{s.warehouse?.name || "Main Warehouse"}</TableCell>
                              <TableCell className="text-xs font-bold text-right text-primary">{s.quantity || 0}</TableCell>
                            </TableRow>
                          ))}
                        </TableBody>
                      </Table>
                    )}
                  </CardContent>
                </Card>
              </div>
            </div>
          )}

          {activeTab === "movements" && (
            <div className="grid md:grid-cols-3 gap-6">
              <div>
                <h3 className="font-semibold text-xs mb-2">Select Product</h3>
                <div className="space-y-1">
                  {products.map((p) => (
                    <button
                      key={p.uuid}
                      onClick={() => setSelectedProductUUID(p.uuid)}
                      className={`w-full text-left px-3 py-2 rounded-lg text-xs font-medium border flex items-center justify-between ${selectedProductUUID === p.uuid ? "bg-accent border-primary" : "bg-card"}`}
                    >
                      <span>{p.name}</span>
                      <ChevronRight size={12} />
                    </button>
                  ))}
                </div>
              </div>
              <div className="md:col-span-2">
                <Card>
                  <CardHeader>
                    <CardTitle className="text-xs font-bold flex items-center gap-2">
                      <History size={14} className="text-primary" />
                      Product Stock Movement Ledger
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    {movements.length === 0 ? (
                      <p className="text-xs text-muted-foreground text-center py-6">No movement history logs recorded.</p>
                    ) : (
                      <Table>
                        <TableHeader>
                          <TableRow>
                            <TableHead className="text-xs font-bold">Date</TableHead>
                            <TableHead className="text-xs font-bold">Type</TableHead>
                            <TableHead className="text-xs font-bold text-right">Qty Change</TableHead>
                            <TableHead className="text-xs font-bold text-right">End Balance</TableHead>
                          </TableRow>
                        </TableHeader>
                        <TableBody>
                          {movements.map((mv: any) => (
                            <TableRow key={mv.uuid}>
                              <TableCell className="text-xs text-muted-foreground">{new Date(mv.movement_date).toLocaleDateString()}</TableCell>
                              <TableCell className="text-xs font-medium capitalize">{mv.reference_type}</TableCell>
                              <TableCell className={`text-xs font-bold text-right ${mv.quantity > 0 ? "text-green-600" : "text-red-600"}`}>
                                {mv.quantity > 0 ? `+${mv.quantity}` : mv.quantity}
                              </TableCell>
                              <TableCell className="text-xs font-bold text-right">{mv.balance}</TableCell>
                            </TableRow>
                          ))}
                        </TableBody>
                      </Table>
                    )}
                  </CardContent>
                </Card>
              </div>
            </div>
          )}

          {activeTab === "adjustments" && (
            <Card>
              <CardHeader>
                <CardTitle className="text-sm font-bold">Stock Opname & Inventory Adjustments</CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-xs text-muted-foreground mb-4">Reconcile physical stock counts with system recorded inventory.</p>
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead className="text-xs font-bold">Adjustment Number</TableHead>
                      <TableHead className="text-xs font-bold">Warehouse</TableHead>
                      <TableHead className="text-xs font-bold">Adjustment Date</TableHead>
                      <TableHead className="text-xs font-bold">Reason</TableHead>
                      <TableHead className="text-xs font-bold text-center">Status</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    <TableRow>
                      <TableCell className="text-xs font-mono font-bold text-primary">ADJ/2026/08/00001</TableCell>
                      <TableCell className="text-xs">Main Warehouse</TableCell>
                      <TableCell className="text-xs">{new Date().toLocaleDateString()}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">Annual Physical Stock Opname Count</TableCell>
                      <TableCell className="text-xs text-center">
                        <span className="px-2 py-0.5 rounded bg-emerald-100 text-emerald-800 text-[10px] font-bold uppercase">
                          APPROVED
                        </span>
                      </TableCell>
                    </TableRow>
                  </TableBody>
                </Table>
              </CardContent>
            </Card>
          )}
        </div>
      )}
    </div>
  )
}


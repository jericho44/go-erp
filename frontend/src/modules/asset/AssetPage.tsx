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
import { HardDrive, Play, History, Calendar } from "lucide-react"

export default function AssetPage() {
  const [activeTab, setActiveTab] = useState<"assets" | "categories" | "depreciations">("assets")
  const [showAddForm, setShowAddForm] = useState(false)
  const [selectedAssetUUID, setSelectedAssetUUID] = useState<string | null>(null)
  const queryClient = useQueryClient()

  // Queries
  const { data: assets = [], isLoading: assetsLoading } = useQuery<any[]>({
    queryKey: ["assets"],
    queryFn: async () => {
      const res = await api.get("/assets/records")
      return res.data.data
    }
  })

  const { data: categories = [] } = useQuery<any[]>({
    queryKey: ["asset-categories"],
    queryFn: async () => {
      const res = await api.get("/assets/categories")
      return res.data.data
    }
  })

  const { data: depreciations = [] } = useQuery<any[]>({
    queryKey: ["depreciations", selectedAssetUUID],
    queryFn: async () => {
      if (!selectedAssetUUID) return []
      const res = await api.get(`/assets/records/${selectedAssetUUID}/depreciations`)
      return res.data.data
    },
    enabled: !!selectedAssetUUID && activeTab === "depreciations"
  })

  // Mutations
  const createCategoryMutation = useMutation({
    mutationFn: (req: any) => api.post("/assets/categories", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["asset-categories"] })
      toast.success("Asset category registered successfully")
      setShowAddForm(false)
    }
  })

  const createAssetMutation = useMutation({
    mutationFn: (req: any) => api.post("/assets/records", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["assets"] })
      toast.success("Asset registered and ledger posted")
      setShowAddForm(false)
    }
  })

  const depreciateMutation = useMutation({
    mutationFn: (uuid: string) => api.post(`/assets/records/${uuid}/depreciate`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["assets"] })
      toast.success("Depreciation run completed and journal posted")
    }
  })

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary">Fixed Asset Management</h1>
          <p className="text-xs text-muted-foreground">Register corporate fixed assets and process monthly straight-line depreciation postings</p>
        </div>
        <Button size="sm" onClick={() => setShowAddForm(!showAddForm)}>
          <HardDrive size={16} className="mr-1" />
          {showAddForm ? "Cancel" : "Register Item / Cat"}
        </Button>
      </div>

      {/* Tabs */}
      <div className="flex gap-2 border-b pb-1 text-sm font-medium">
        <button 
          onClick={() => { setActiveTab("assets"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "assets" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Asset Registry
        </button>
        <button 
          onClick={() => { setActiveTab("categories"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "categories" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Asset Categories
        </button>
        <button 
          onClick={() => {
            setActiveTab("depreciations")
            if (assets.length > 0 && !selectedAssetUUID) {
              setSelectedAssetUUID(assets[0].uuid)
            }
          }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "depreciations" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Depreciation Logs
        </button>
      </div>

      {showAddForm ? (
        <Card className="max-w-xl">
          <CardHeader><CardTitle className="text-sm font-bold">Fixed Asset Setup</CardTitle></CardHeader>
          <CardContent>
            {activeTab === "assets" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createAssetMutation.mutate({
                  asset_category_uuid: fd.get("cat_uuid") as string,
                  code: fd.get("code") as string,
                  name: fd.get("name") as string,
                  purchase_date: new Date(fd.get("purchase_date") as string),
                  purchase_cost: parseFloat(fd.get("purchase_cost") as string),
                  residual_value: parseFloat(fd.get("residual_value") as string),
                })
              }} className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Asset Code</label>
                    <Input name="code" placeholder="e.g. AST-LAP-001" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Asset Category</label>
                    <select name="cat_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select Category</option>
                      {categories.map((c) => (
                        <option key={c.uuid} value={c.uuid}>{c.name}</option>
                      ))}
                    </select>
                  </div>
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">Asset Name</label>
                  <Input name="name" placeholder="e.g. MacBook Pro M3" required />
                </div>
                <div className="grid grid-cols-3 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Purchase Date</label>
                    <Input type="date" name="purchase_date" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Acquisition Cost ($)</label>
                    <Input type="number" step="0.01" name="purchase_cost" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Residual Value ($)</label>
                    <Input type="number" step="0.01" name="residual_value" required />
                  </div>
                </div>
                <Button type="submit" size="sm" className="w-full">Register Asset</Button>
              </form>
            )}

            {activeTab === "categories" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createCategoryMutation.mutate({
                  name: fd.get("name") as string,
                  code: fd.get("code") as string,
                  depreciation_method: "straight_line",
                  useful_life_months: parseInt(fd.get("useful_life") as string)
                })
              }} className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Category Code</label>
                    <Input name="code" placeholder="e.g. EQUIP-OFFICE" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Category Name</label>
                    <Input name="name" placeholder="e.g. Office Equipments" required />
                  </div>
                </div>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Depreciation Method</label>
                    <Input value="Straight Line" disabled />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Useful Life (Months)</label>
                    <Input type="number" name="useful_life" placeholder="e.g. 60" required />
                  </div>
                </div>
                <Button type="submit" size="sm" className="w-full">Create Category</Button>
              </form>
            )}
          </CardContent>
        </Card>
      ) : (
        <Card>
          <CardContent className="pt-6">
            {activeTab === "assets" && (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Code</TableHead>
                    <TableHead className="text-xs font-bold">Name</TableHead>
                    <TableHead className="text-xs font-bold text-right">Cost</TableHead>
                    <TableHead className="text-xs font-bold text-right">Book Value</TableHead>
                    <TableHead className="text-xs font-bold">Status</TableHead>
                    <TableHead className="text-xs font-bold text-right">Depreciation</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {assets.map((item) => (
                    <TableRow key={item.uuid}>
                      <TableCell className="text-xs font-bold text-primary">{item.code}</TableCell>
                      <TableCell className="text-xs font-medium">{item.name}</TableCell>
                      <TableCell className="text-xs text-right">${item.purchase_cost.toLocaleString()}</TableCell>
                      <TableCell className="text-xs font-bold text-right text-primary">${item.current_value.toLocaleString()}</TableCell>
                      <TableCell className="text-xs capitalize">{item.status}</TableCell>
                      <TableCell className="text-xs text-right">
                        <Button size="icon" className="h-6 w-16 text-[10px]" onClick={() => depreciateMutation.mutate(item.uuid)}>
                          Depreciate
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}

            {activeTab === "categories" && (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Code</TableHead>
                    <TableHead className="text-xs font-bold">Name</TableHead>
                    <TableHead className="text-xs font-bold">Depreciation Method</TableHead>
                    <TableHead className="text-xs font-bold">Useful Life (Months)</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {categories.map((c) => (
                    <TableRow key={c.uuid}>
                      <TableCell className="text-xs font-bold">{c.code}</TableCell>
                      <TableCell className="text-xs font-medium">{c.name}</TableCell>
                      <TableCell className="text-xs capitalize">{c.depreciation_method.replace("_", " ")}</TableCell>
                      <TableCell className="text-xs">{c.useful_life_months} months</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}

            {activeTab === "depreciations" && (
              <div className="grid md:grid-cols-3 gap-6">
                <div>
                  <h3 className="font-semibold text-xs mb-2">Select Asset</h3>
                  <div className="space-y-1">
                    {assets.map((a) => (
                      <button
                        key={a.uuid}
                        onClick={() => setSelectedAssetUUID(a.uuid)}
                        className={`w-full text-left px-3 py-2 rounded-lg text-xs font-medium border flex items-center justify-between ${selectedAssetUUID === a.uuid ? "bg-accent border-primary" : "bg-card"}`}
                      >
                        <span>{a.name}</span>
                      </button>
                    ))}
                  </div>
                </div>
                <div className="md:col-span-2">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="text-xs font-bold">Depreciation Date</TableHead>
                        <TableHead className="text-xs font-bold text-right">Depreciated Amount</TableHead>
                        <TableHead className="text-xs font-bold text-right">Accumulated Depreciation</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {depreciations.map((dep: any) => (
                        <TableRow key={dep.uuid}>
                          <TableCell className="text-xs text-muted-foreground">{new Date(dep.depreciation_date).toLocaleDateString()}</TableCell>
                          <TableCell className="text-xs font-bold text-right text-red-600">-${dep.amount.toLocaleString()}</TableCell>
                          <TableCell className="text-xs font-bold text-right">${dep.accumulated.toLocaleString()}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              </div>
            )}
          </CardContent>
        </Card>
      )}
    </div>
  )
}

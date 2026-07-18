import React, { useState, useEffect } from "react"
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import api from "@/services/api"
import { useSearchParams } from "react-router-dom"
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
import { Users, Truck, Tag, Settings, Home, Percent, Globe, Package } from "lucide-react"

type MenuItem = "customers" | "suppliers" | "warehouses" | "categories" | "brands" | "units" | "taxes" | "currencies"

export default function MasterPage() {
  const [searchParams] = useSearchParams()
  const activeTab = (searchParams.get("tab") as MenuItem) || "customers"
  const [showForm, setShowForm] = useState(false)
  const queryClient = useQueryClient()

  useEffect(() => {
    setShowForm(false)
  }, [activeTab])

  const getCreateLabel = (tab: MenuItem) => {
    switch (tab) {
      case "customers": return "+ Create Customer"
      case "suppliers": return "+ Create Supplier"
      case "warehouses": return "+ Create Warehouse"
      case "categories": return "+ Create Category"
      case "brands": return "+ Create Brand"
      case "units": return "+ Create Unit"
      case "taxes": return "+ Create Tax"
      case "currencies": return "+ Create Currency"
      default: return "+ Create"
    }
  }

  // Queries
  const { data: customers = [] } = useQuery<any[]>({
    queryKey: ["customers"],
    queryFn: async () => {
      const res = await api.get("/master/customers")
      return res.data.data
    },
    enabled: activeTab === "customers"
  })

  const { data: suppliers = [] } = useQuery<any[]>({
    queryKey: ["suppliers"],
    queryFn: async () => {
      const res = await api.get("/master/suppliers")
      return res.data.data
    },
    enabled: activeTab === "suppliers"
  })

  const { data: warehouses = [] } = useQuery<any[]>({
    queryKey: ["warehouses"],
    queryFn: async () => {
      const res = await api.get("/master/warehouses")
      return res.data.data
    },
    enabled: activeTab === "warehouses"
  })

  const { data: categories = [] } = useQuery<any[]>({
    queryKey: ["categories"],
    queryFn: async () => {
      const res = await api.get("/master/categories")
      return res.data.data
    },
    enabled: activeTab === "categories"
  })

  const { data: brands = [] } = useQuery<any[]>({
    queryKey: ["brands"],
    queryFn: async () => {
      const res = await api.get("/master/brands")
      return res.data.data
    },
    enabled: activeTab === "brands"
  })

  const { data: units = [] } = useQuery<any[]>({
    queryKey: ["units"],
    queryFn: async () => {
      const res = await api.get("/master/units")
      return res.data.data
    },
    enabled: activeTab === "units"
  })

  const { data: taxes = [] } = useQuery<any[]>({
    queryKey: ["taxes"],
    queryFn: async () => {
      const res = await api.get("/master/taxes")
      return res.data.data
    },
    enabled: activeTab === "taxes"
  })

  const { data: currencies = [] } = useQuery<any[]>({
    queryKey: ["currencies"],
    queryFn: async () => {
      const res = await api.get("/master/currencies")
      return res.data.data
    },
    enabled: activeTab === "currencies"
  })

  // Mutations
  const createMutation = useMutation({
    mutationFn: (req: { path: string; data: any }) => api.post(`/master/${req.path}`, req.data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: [variables.path] })
      toast.success("Master record created successfully")
      setShowForm(false)
    }
  })

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary">Master Data Registry</h1>
          <p className="text-xs text-muted-foreground">Manage core entity files: customers, suppliers, inventory metrics, taxes, and currencies</p>
        </div>
      </div>

      <div className="space-y-6">
          {activeTab === "customers" && (
            <div className="space-y-6">
              {showForm && (
                <Card className="transition-all duration-300 animate-in slide-in-from-top-4">
                  <CardHeader><CardTitle className="text-xs font-bold text-primary">New Customer Registration</CardTitle></CardHeader>
                  <CardContent>
                    <form onSubmit={(e) => {
                      e.preventDefault()
                      const fd = new FormData(e.currentTarget)
                      createMutation.mutate({
                        path: "customers",
                        data: {
                          name: fd.get("name") as string,
                          code: fd.get("code") as string,
                          email: fd.get("email") as string,
                          phone: fd.get("phone") as string,
                        }
                      })
                      e.currentTarget.reset()
                    }} className="space-y-4">
                      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Customer Name</label>
                          <Input name="name" placeholder="Name" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Customer Code</label>
                          <Input name="code" placeholder="Code (e.g. CUST-01)" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Email Address</label>
                          <Input name="email" type="email" placeholder="m@example.com" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Phone Number</label>
                          <Input name="phone" placeholder="Phone" />
                        </div>
                      </div>
                      <Button type="submit" size="sm" className="w-full">Create Customer</Button>
                    </form>
                  </CardContent>
                </Card>
              )}

              <Card>
                <CardHeader className="flex flex-row items-center justify-between">
                  <CardTitle className="text-xs font-bold text-primary">Customer Directory</CardTitle>
                  <Button 
                    size="sm" 
                    onClick={() => setShowForm(!showForm)}
                    variant={showForm ? "outline" : "default"}
                    className="text-xs font-semibold"
                  >
                    {showForm ? "Cancel" : getCreateLabel(activeTab)}
                  </Button>
                </CardHeader>
                <CardContent>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="text-xs font-bold">Code</TableHead>
                        <TableHead className="text-xs font-bold">Customer Name</TableHead>
                        <TableHead className="text-xs font-bold">Email</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {customers.map((c) => (
                        <TableRow key={c.uuid}>
                          <TableCell className="text-xs font-bold">{c.code}</TableCell>
                          <TableCell className="text-xs font-medium">{c.name}</TableCell>
                          <TableCell className="text-xs text-muted-foreground">{c.email}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </CardContent>
              </Card>
            </div>
          )}

          {activeTab === "suppliers" && (
            <div className="space-y-6">
              {showForm && (
                <Card className="transition-all duration-300 animate-in slide-in-from-top-4">
                  <CardHeader><CardTitle className="text-xs font-bold text-primary">New Supplier Registration</CardTitle></CardHeader>
                  <CardContent>
                    <form onSubmit={(e) => {
                      e.preventDefault()
                      const fd = new FormData(e.currentTarget)
                      createMutation.mutate({
                        path: "suppliers",
                        data: {
                          name: fd.get("name") as string,
                          code: fd.get("code") as string,
                          email: fd.get("email") as string,
                          phone: fd.get("phone") as string,
                        }
                      })
                      e.currentTarget.reset()
                    }} className="space-y-4">
                      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Supplier Name</label>
                          <Input name="name" placeholder="Name" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Supplier Code</label>
                          <Input name="code" placeholder="Code (e.g. SUPP-01)" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Email Address</label>
                          <Input name="email" type="email" placeholder="m@example.com" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Phone Number</label>
                          <Input name="phone" placeholder="Phone" />
                        </div>
                      </div>
                      <Button type="submit" size="sm" className="w-full">Create Supplier</Button>
                    </form>
                  </CardContent>
                </Card>
              )}

              <Card>
                <CardHeader className="flex flex-row items-center justify-between">
                  <CardTitle className="text-xs font-bold text-primary">Supplier Directory</CardTitle>
                  <Button 
                    size="sm" 
                    onClick={() => setShowForm(!showForm)}
                    variant={showForm ? "outline" : "default"}
                    className="text-xs font-semibold"
                  >
                    {showForm ? "Cancel" : getCreateLabel(activeTab)}
                  </Button>
                </CardHeader>
                <CardContent>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="text-xs font-bold">Code</TableHead>
                        <TableHead className="text-xs font-bold">Supplier Name</TableHead>
                        <TableHead className="text-xs font-bold">Email</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {suppliers.map((s) => (
                        <TableRow key={s.uuid}>
                          <TableCell className="text-xs font-bold">{s.code}</TableCell>
                          <TableCell className="text-xs font-medium">{s.name}</TableCell>
                          <TableCell className="text-xs text-muted-foreground">{s.email}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </CardContent>
              </Card>
            </div>
          )}

          {activeTab === "warehouses" && (
            <div className="space-y-6">
              {showForm && (
                <Card className="transition-all duration-300 animate-in slide-in-from-top-4">
                  <CardHeader><CardTitle className="text-xs font-bold text-primary">New Warehouse Registration</CardTitle></CardHeader>
                  <CardContent>
                    <form onSubmit={(e) => {
                      e.preventDefault()
                      const fd = new FormData(e.currentTarget)
                      createMutation.mutate({
                        path: "warehouses",
                        data: {
                          name: fd.get("name") as string,
                          code: fd.get("code") as string,
                          location: fd.get("location") as string,
                        }
                      })
                      e.currentTarget.reset()
                    }} className="space-y-4">
                      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Warehouse Name</label>
                          <Input name="name" placeholder="Warehouse Name" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Warehouse Code</label>
                          <Input name="code" placeholder="Code (e.g. WH-01)" required />
                        </div>
                        <div className="space-y-1 md:col-span-2">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Location / Address</label>
                          <Input name="location" placeholder="City / Address" required />
                        </div>
                      </div>
                      <Button type="submit" size="sm" className="w-full">Create Warehouse</Button>
                    </form>
                  </CardContent>
                </Card>
              )}

              <Card>
                <CardHeader className="flex flex-row items-center justify-between">
                  <CardTitle className="text-xs font-bold text-primary">System Warehouses</CardTitle>
                  <Button 
                    size="sm" 
                    onClick={() => setShowForm(!showForm)}
                    variant={showForm ? "outline" : "default"}
                    className="text-xs font-semibold"
                  >
                    {showForm ? "Cancel" : getCreateLabel(activeTab)}
                  </Button>
                </CardHeader>
                <CardContent>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="text-xs font-bold">Code</TableHead>
                        <TableHead className="text-xs font-bold">Name</TableHead>
                        <TableHead className="text-xs font-bold">Location</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {warehouses.map((w) => (
                        <TableRow key={w.uuid}>
                          <TableCell className="text-xs font-bold">{w.code}</TableCell>
                          <TableCell className="text-xs font-medium">{w.name}</TableCell>
                          <TableCell className="text-xs text-muted-foreground">{w.location}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </CardContent>
              </Card>
            </div>
          )}

          {activeTab === "categories" && (
            <div className="space-y-6">
              {showForm && (
                <Card className="transition-all duration-300 animate-in slide-in-from-top-4">
                  <CardHeader><CardTitle className="text-xs font-bold text-primary">New Category Registration</CardTitle></CardHeader>
                  <CardContent>
                    <form onSubmit={(e) => {
                      e.preventDefault()
                      const fd = new FormData(e.currentTarget)
                      createMutation.mutate({
                        path: "categories",
                        data: {
                          name: fd.get("name") as string,
                          code: fd.get("code") as string,
                        }
                      })
                      e.currentTarget.reset()
                    }} className="space-y-4">
                      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Category Name</label>
                          <Input name="name" placeholder="Category Name" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Category Code</label>
                          <Input name="code" placeholder="Code (e.g. CAT-01)" required />
                        </div>
                      </div>
                      <Button type="submit" size="sm" className="w-full">Create Category</Button>
                    </form>
                  </CardContent>
                </Card>
              )}

              <Card>
                <CardHeader className="flex flex-row items-center justify-between">
                  <CardTitle className="text-xs font-bold text-primary">Product Categories</CardTitle>
                  <Button 
                    size="sm" 
                    onClick={() => setShowForm(!showForm)}
                    variant={showForm ? "outline" : "default"}
                    className="text-xs font-semibold"
                  >
                    {showForm ? "Cancel" : getCreateLabel(activeTab)}
                  </Button>
                </CardHeader>
                <CardContent>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="text-xs font-bold">Code</TableHead>
                        <TableHead className="text-xs font-bold">Category Name</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {categories.map((c) => (
                        <TableRow key={c.uuid}>
                          <TableCell className="text-xs font-bold">{c.code}</TableCell>
                          <TableCell className="text-xs font-medium">{c.name}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </CardContent>
              </Card>
            </div>
          )}

          {activeTab === "brands" && (
            <div className="space-y-6">
              {showForm && (
                <Card className="transition-all duration-300 animate-in slide-in-from-top-4">
                  <CardHeader><CardTitle className="text-xs font-bold text-primary">New Brand Registration</CardTitle></CardHeader>
                  <CardContent>
                    <form onSubmit={(e) => {
                      e.preventDefault()
                      const fd = new FormData(e.currentTarget)
                      createMutation.mutate({
                        path: "brands",
                        data: {
                          name: fd.get("name") as string,
                          code: fd.get("code") as string,
                        }
                      })
                      e.currentTarget.reset()
                    }} className="space-y-4">
                      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Brand Name</label>
                          <Input name="name" placeholder="Brand Name" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Brand Code</label>
                          <Input name="code" placeholder="Code (e.g. BRND-01)" required />
                        </div>
                      </div>
                      <Button type="submit" size="sm" className="w-full">Create Brand</Button>
                    </form>
                  </CardContent>
                </Card>
              )}

              <Card>
                <CardHeader className="flex flex-row items-center justify-between">
                  <CardTitle className="text-xs font-bold text-primary">Product Brands</CardTitle>
                  <Button 
                    size="sm" 
                    onClick={() => setShowForm(!showForm)}
                    variant={showForm ? "outline" : "default"}
                    className="text-xs font-semibold"
                  >
                    {showForm ? "Cancel" : getCreateLabel(activeTab)}
                  </Button>
                </CardHeader>
                <CardContent>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="text-xs font-bold">Code</TableHead>
                        <TableHead className="text-xs font-bold">Brand Name</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {brands.map((b) => (
                        <TableRow key={b.uuid}>
                          <TableCell className="text-xs font-bold">{b.code}</TableCell>
                          <TableCell className="text-xs font-medium">{b.name}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </CardContent>
              </Card>
            </div>
          )}

          {activeTab === "units" && (
            <div className="space-y-6">
              {showForm && (
                <Card className="transition-all duration-300 animate-in slide-in-from-top-4">
                  <CardHeader><CardTitle className="text-xs font-bold text-primary">New Unit of Measure Registration</CardTitle></CardHeader>
                  <CardContent>
                    <form onSubmit={(e) => {
                      e.preventDefault()
                      const fd = new FormData(e.currentTarget)
                      createMutation.mutate({
                        path: "units",
                        data: {
                          name: fd.get("name") as string,
                          code: fd.get("code") as string,
                        }
                      })
                      e.currentTarget.reset()
                    }} className="space-y-4">
                      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Unit Name</label>
                          <Input name="name" placeholder="Unit Name (e.g. Pieces)" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Unit Code</label>
                          <Input name="code" placeholder="Code (e.g. PCS)" required />
                        </div>
                      </div>
                      <Button type="submit" size="sm" className="w-full">Create Unit</Button>
                    </form>
                  </CardContent>
                </Card>
              )}

              <Card>
                <CardHeader className="flex flex-row items-center justify-between">
                  <CardTitle className="text-xs font-bold text-primary">Units of Measure</CardTitle>
                  <Button 
                    size="sm" 
                    onClick={() => setShowForm(!showForm)}
                    variant={showForm ? "outline" : "default"}
                    className="text-xs font-semibold"
                  >
                    {showForm ? "Cancel" : getCreateLabel(activeTab)}
                  </Button>
                </CardHeader>
                <CardContent>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="text-xs font-bold">Code</TableHead>
                        <TableHead className="text-xs font-bold">Unit Name</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {units.map((u) => (
                        <TableRow key={u.uuid}>
                          <TableCell className="text-xs font-bold">{u.code}</TableCell>
                          <TableCell className="text-xs font-medium">{u.name}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </CardContent>
              </Card>
            </div>
          )}

          {activeTab === "taxes" && (
            <div className="space-y-6">
              {showForm && (
                <Card className="transition-all duration-300 animate-in slide-in-from-top-4">
                  <CardHeader><CardTitle className="text-xs font-bold text-primary">New Tax Rate Registration</CardTitle></CardHeader>
                  <CardContent>
                    <form onSubmit={(e) => {
                      e.preventDefault()
                      const fd = new FormData(e.currentTarget)
                      createMutation.mutate({
                        path: "taxes",
                        data: {
                          name: fd.get("name") as string,
                          code: fd.get("code") as string,
                          rate: parseFloat(fd.get("rate") as string),
                        }
                      })
                      e.currentTarget.reset()
                    }} className="space-y-4">
                      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Tax Name</label>
                          <Input name="name" placeholder="Tax Name" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Tax Code</label>
                          <Input name="code" placeholder="Code (e.g. VAT11)" required />
                        </div>
                        <div className="space-y-1 md:col-span-2">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Rate (%)</label>
                          <Input name="rate" type="number" step="0.01" placeholder="Rate (%)" required />
                        </div>
                      </div>
                      <Button type="submit" size="sm" className="w-full">Create Tax Rate</Button>
                    </form>
                  </CardContent>
                </Card>
              )}

              <Card>
                <CardHeader className="flex flex-row items-center justify-between">
                  <CardTitle className="text-xs font-bold text-primary">Tax Rates</CardTitle>
                  <Button 
                    size="sm" 
                    onClick={() => setShowForm(!showForm)}
                    variant={showForm ? "outline" : "default"}
                    className="text-xs font-semibold"
                  >
                    {showForm ? "Cancel" : getCreateLabel(activeTab)}
                  </Button>
                </CardHeader>
                <CardContent>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="text-xs font-bold">Code</TableHead>
                        <TableHead className="text-xs font-bold">Name</TableHead>
                        <TableHead className="text-xs font-bold">Rate (%)</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {taxes.map((t) => (
                        <TableRow key={t.uuid}>
                          <TableCell className="text-xs font-bold">{t.code}</TableCell>
                          <TableCell className="text-xs font-medium">{t.name}</TableCell>
                          <TableCell className="text-xs text-muted-foreground">{t.rate}%</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </CardContent>
              </Card>
            </div>
          )}

          {activeTab === "currencies" && (
            <div className="space-y-6">
              {showForm && (
                <Card className="transition-all duration-300 animate-in slide-in-from-top-4">
                  <CardHeader><CardTitle className="text-xs font-bold text-primary">New Currency Registration</CardTitle></CardHeader>
                  <CardContent>
                    <form onSubmit={(e) => {
                      e.preventDefault()
                      const fd = new FormData(e.currentTarget)
                      createMutation.mutate({
                        path: "currencies",
                        data: {
                          name: fd.get("name") as string,
                          code: fd.get("code") as string,
                          symbol: fd.get("symbol") as string,
                        }
                      })
                      e.currentTarget.reset()
                    }} className="space-y-4">
                      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Currency Name</label>
                          <Input name="name" placeholder="Currency Name (e.g. US Dollar)" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Currency Code</label>
                          <Input name="code" placeholder="Code (e.g. USD)" required />
                        </div>
                        <div className="space-y-1">
                          <label className="text-[10px] font-bold text-muted-foreground uppercase">Symbol</label>
                          <Input name="symbol" placeholder="Symbol (e.g. $)" required />
                        </div>
                      </div>
                      <Button type="submit" size="sm" className="w-full">Create Currency</Button>
                    </form>
                  </CardContent>
                </Card>
              )}

              <Card>
                <CardHeader className="flex flex-row items-center justify-between">
                  <CardTitle className="text-xs font-bold text-primary">System Currencies</CardTitle>
                  <Button 
                    size="sm" 
                    onClick={() => setShowForm(!showForm)}
                    variant={showForm ? "outline" : "default"}
                    className="text-xs font-semibold"
                  >
                    {showForm ? "Cancel" : getCreateLabel(activeTab)}
                  </Button>
                </CardHeader>
                <CardContent>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="text-xs font-bold">Code</TableHead>
                        <TableHead className="text-xs font-bold">Name</TableHead>
                        <TableHead className="text-xs font-bold">Symbol</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {currencies.map((c) => (
                        <TableRow key={c.uuid}>
                          <TableCell className="text-xs font-bold">{c.code}</TableCell>
                          <TableCell className="text-xs font-medium">{c.name}</TableCell>
                          <TableCell className="text-xs text-muted-foreground">{c.symbol}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </CardContent>
              </Card>
            </div>
          )}
      </div>
    </div>
  )
}

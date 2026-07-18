import { useState } from "react"
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import api from "@/services/api"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card"
import { toast } from "sonner"
import { Building2, Landmark, ShieldCheck, MapPin, Briefcase } from "lucide-react"

type Profile = {
  uuid: string
  name: string
  address: string
  phone: string
  email: string
  tax_number: string
}

type Branch = {
  uuid: string
  name: string
  code: string
  address: string
}

type Dept = {
  uuid: string
  name: string
  code: string
}

type Pos = {
  uuid: string
  name: string
  code: string
}

export default function CompanyPage() {
  const [activeTab, setActiveTab] = useState<"profile" | "branches" | "departments" | "positions">("profile")
  const queryClient = useQueryClient()

  // Queries
  const { data: profile } = useQuery<Profile>({
    queryKey: ["company-profile"],
    queryFn: async () => {
      const res = await api.get("/company")
      return res.data.data
    }
  })

  const { data: branches = [] } = useQuery<Branch[]>({
    queryKey: ["company-branches"],
    queryFn: async () => {
      const res = await api.get("/company/branches")
      return res.data.data
    }
  })

  const { data: departments = [] } = useQuery<Dept[]>({
    queryKey: ["company-departments"],
    queryFn: async () => {
      const res = await api.get("/company/departments")
      return res.data.data
    }
  })

  const { data: positions = [] } = useQuery<Pos[]>({
    queryKey: ["company-positions"],
    queryFn: async () => {
      const res = await api.get("/company/positions")
      return res.data.data
    }
  })

  // Mutators
  const updateProfileMutation = useMutation({
    mutationFn: (req: Partial<Profile>) => api.post("/company", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["company-profile"] })
      toast.success("Company profile updated successfully")
    }
  })

  const createBranchMutation = useMutation({
    mutationFn: (req: any) => api.post("/company/branches", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["company-branches"] })
      toast.success("Branch created successfully")
    }
  })

  const createDeptMutation = useMutation({
    mutationFn: (req: any) => api.post("/company/departments", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["company-departments"] })
      toast.success("Department created successfully")
    }
  })

  const createPosMutation = useMutation({
    mutationFn: (req: any) => api.post("/company/positions", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["company-positions"] })
      toast.success("Position created successfully")
    }
  })

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary">Company Management</h1>
          <p className="text-xs text-muted-foreground">Manage organization structure, branches, and corporate entities</p>
        </div>
      </div>

      {/* Tabs */}
      <div className="flex gap-2 border-b pb-1 text-sm font-medium">
        <button 
          onClick={() => setActiveTab("profile")}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "profile" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Company Profile
        </button>
        <button 
          onClick={() => setActiveTab("branches")}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "branches" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Branches
        </button>
        <button 
          onClick={() => setActiveTab("departments")}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "departments" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Departments
        </button>
        <button 
          onClick={() => setActiveTab("positions")}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "positions" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Positions
        </button>
      </div>

      {/* Tab Panels */}
      {activeTab === "profile" && (
        <Card>
          <CardHeader>
            <CardTitle className="text-base flex items-center gap-2">
              <Building2 size={18} className="text-primary" />
              General Details
            </CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={(e) => {
              e.preventDefault()
              const fd = new FormData(e.currentTarget)
              updateProfileMutation.mutate({
                name: fd.get("name") as string,
                address: fd.get("address") as string,
                phone: fd.get("phone") as string,
                email: fd.get("email") as string,
                tax_number: fd.get("tax_number") as string,
              })
            }} className="space-y-4 max-w-xl">
              <div>
                <label className="text-xs font-semibold block mb-1">Company Name</label>
                <Input name="name" defaultValue={profile?.name || ""} required />
              </div>
              <div>
                <label className="text-xs font-semibold block mb-1">Office Address</label>
                <Input name="address" defaultValue={profile?.address || ""} required />
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="text-xs font-semibold block mb-1">Corporate Phone</label>
                  <Input name="phone" defaultValue={profile?.phone || ""} />
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">Corporate Email</label>
                  <Input name="email" type="email" defaultValue={profile?.email || ""} />
                </div>
              </div>
              <div>
                <label className="text-xs font-semibold block mb-1">Tax ID / NPWP</label>
                <Input name="tax_number" defaultValue={profile?.tax_number || ""} />
              </div>
              <Button type="submit" size="sm">Save Profile Changes</Button>
            </form>
          </CardContent>
        </Card>
      )}

      {activeTab === "branches" && (
        <div className="grid md:grid-cols-3 gap-6">
          <div className="md:col-span-2 space-y-4">
            <h3 className="font-semibold text-sm">Branches list</h3>
            <div className="grid gap-4">
              {branches.map((b) => (
                <div key={b.uuid} className="p-4 rounded-xl border bg-card flex items-start gap-3">
                  <MapPin className="text-primary mt-1" size={16} />
                  <div>
                    <h4 className="font-bold text-xs">{b.name} <span className="text-muted-foreground font-normal">({b.code})</span></h4>
                    <p className="text-[10px] text-muted-foreground">{b.address}</p>
                  </div>
                </div>
              ))}
            </div>
          </div>
          <Card className="h-fit">
            <CardHeader><CardTitle className="text-xs font-bold">New Branch</CardTitle></CardHeader>
            <CardContent>
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createBranchMutation.mutate({
                  name: fd.get("name") as string,
                  code: fd.get("code") as string,
                  address: fd.get("address") as string,
                })
                e.currentTarget.reset()
              }} className="space-y-3">
                <Input name="name" placeholder="Branch Name" required />
                <Input name="code" placeholder="Branch Code (e.g. BR-JKT)" required />
                <Input name="address" placeholder="Address" required />
                <Button type="submit" size="sm" className="w-full">Create Branch</Button>
              </form>
            </CardContent>
          </Card>
        </div>
      )}

      {activeTab === "departments" && (
        <div className="grid md:grid-cols-3 gap-6">
          <div className="md:col-span-2 space-y-4">
            <h3 className="font-semibold text-sm">Departments list</h3>
            <div className="grid gap-2">
              {departments.map((d) => (
                <div key={d.uuid} className="p-3 rounded-lg border bg-card flex items-center justify-between">
                  <span className="font-bold text-xs">{d.name}</span>
                  <span className="text-[10px] font-semibold bg-accent text-accent-foreground px-2 py-0.5 rounded">{d.code}</span>
                </div>
              ))}
            </div>
          </div>
          <Card className="h-fit">
            <CardHeader><CardTitle className="text-xs font-bold">New Department</CardTitle></CardHeader>
            <CardContent>
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createDeptMutation.mutate({
                  name: fd.get("name") as string,
                  code: fd.get("code") as string,
                })
                e.currentTarget.reset()
              }} className="space-y-3">
                <Input name="name" placeholder="Department Name" required />
                <Input name="code" placeholder="Code (e.g. DEPT-HR)" required />
                <Button type="submit" size="sm" className="w-full">Create Department</Button>
              </form>
            </CardContent>
          </Card>
        </div>
      )}

      {activeTab === "positions" && (
        <div className="grid md:grid-cols-3 gap-6">
          <div className="md:col-span-2 space-y-4">
            <h3 className="font-semibold text-sm">Positions / Job Roles</h3>
            <div className="grid gap-2">
              {positions.map((p) => (
                <div key={p.uuid} className="p-3 rounded-lg border bg-card flex items-center justify-between">
                  <span className="font-bold text-xs">{p.name}</span>
                  <span className="text-[10px] font-semibold bg-accent text-accent-foreground px-2 py-0.5 rounded">{p.code}</span>
                </div>
              ))}
            </div>
          </div>
          <Card className="h-fit">
            <CardHeader><CardTitle className="text-xs font-bold">New Job Position</CardTitle></CardHeader>
            <CardContent>
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createPosMutation.mutate({
                  name: fd.get("name") as string,
                  code: fd.get("code") as string,
                })
                e.currentTarget.reset()
              }} className="space-y-3">
                <Input name="name" placeholder="Job Title" required />
                <Input name="code" placeholder="Code (e.g. POS-SE)" required />
                <Button type="submit" size="sm" className="w-full">Create Position</Button>
              </form>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  )
}

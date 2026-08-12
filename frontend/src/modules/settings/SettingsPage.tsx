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
import { Settings, Building2, ShieldAlert, Upload, Image as ImageIcon } from "lucide-react"

type CompanyProfile = {
  uuid: string
  name: string
  legal_name: string
  tax_number: string
  address: string
  phone: string
  email: string
  website: string
  fiscal_year_start: number
  base_currency: string
  logo_url: string
}

type AuditLog = {
  uuid: string
  action: string
  module: string
  record_uuid: string
  user_name: string
  old_data: string
  new_data: string
  created_at: string
}

export default function SettingsPage() {
  const queryClient = useQueryClient()
  const [activeTab, setActiveTab] = useState<"company" | "sequences" | "audit">("company")

  // Company Profile Query
  const { data: companyProfile, isLoading: isLoadingCompany } = useQuery<CompanyProfile>({
    queryKey: ["company-profile"],
    queryFn: async () => {
      const res = await api.get("/settings/company")
      return res.data.data
    }
  })

  // Sequences Query
  const { data: sequences = [], isLoading: isLoadingSeq } = useQuery<any[]>({
    queryKey: ["settings-sequences"],
    queryFn: async () => {
      const res = await api.get("/settings/sequences")
      return res.data.data
    }
  })

  // Audit Logs Query
  const { data: auditLogs = [], isLoading: isLoadingAudit } = useQuery<AuditLog[]>({
    queryKey: ["audit-logs"],
    queryFn: async () => {
      const res = await api.get("/audit/logs")
      return res.data.data
    },
    enabled: activeTab === "audit"
  })

  // Update Profile Mutation
  const updateCompanyMutation = useMutation({
    mutationFn: (payload: any) => api.put("/settings/company", payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["company-profile"] })
      toast.success("Company profile updated successfully")
    }
  })

  // Upload Logo Mutation
  const uploadLogoMutation = useMutation({
    mutationFn: (formData: FormData) => 
      api.post("/settings/company/logo", formData, {
        headers: { "Content-Type": "multipart/form-data" }
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["company-profile"] })
      toast.success("Company logo uploaded!")
    },
    onError: (err: any) => {
      toast.error(err?.response?.data?.message || "Failed to upload logo")
    }
  })

  // Update Sequence Mutation
  const updateSequenceMutation = useMutation({
    mutationFn: (variables: { module: string; prefix: string; format: string }) => 
      api.put(`/settings/sequences/${variables.module}`, { prefix: variables.prefix, format: variables.format }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["settings-sequences"] })
      toast.success("Module numbering sequences updated successfully")
    }
  })

  const baseUrl = import.meta.env.VITE_API_URL || "http://localhost:8080"
  const logoSrc = companyProfile?.logo_url ? `${baseUrl.replace("/api/v1", "")}${companyProfile.logo_url}` : null

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary flex items-center gap-2">
            <Settings className="h-6 w-6 text-primary" />
            System Settings & Security Audit Log
          </h1>
          <p className="text-xs text-muted-foreground">Configure enterprise profile, logo branding, sequence schemes, and review complete GORM mutation audit trails</p>
        </div>
      </div>

      {/* Tabs */}
      <div className="flex border-b space-x-4 text-xs font-semibold">
        <button
          onClick={() => setActiveTab("company")}
          className={`pb-2 flex items-center gap-1.5 border-b-2 transition-colors ${
            activeTab === "company" ? "border-primary text-primary font-bold" : "border-transparent text-muted-foreground"
          }`}
        >
          <Building2 size={14} /> Company Profile & Branding
        </button>
        <button
          onClick={() => setActiveTab("sequences")}
          className={`pb-2 flex items-center gap-1.5 border-b-2 transition-colors ${
            activeTab === "sequences" ? "border-primary text-primary font-bold" : "border-transparent text-muted-foreground"
          }`}
        >
          <Settings size={14} /> Numbering Sequences
        </button>
        <button
          onClick={() => setActiveTab("audit")}
          className={`pb-2 flex items-center gap-1.5 border-b-2 transition-colors ${
            activeTab === "audit" ? "border-primary text-primary font-bold" : "border-transparent text-muted-foreground"
          }`}
        >
          <ShieldAlert size={14} /> Audit Trail & Security Log
        </button>
      </div>

      {/* TAB 1: Company Profile & Logo */}
      {activeTab === "company" && (
        <div className="grid md:grid-cols-3 gap-6">
          <Card className="md:col-span-2">
            <CardHeader>
              <CardTitle className="text-sm font-bold flex items-center gap-2">
                <Building2 size={16} className="text-primary" />
                Enterprise Information Profile
              </CardTitle>
            </CardHeader>
            <CardContent>
              {isLoadingCompany ? (
                <p className="text-xs text-muted-foreground text-center py-6">Loading profile...</p>
              ) : (
                <form onSubmit={(e) => {
                  e.preventDefault()
                  const fd = new FormData(e.currentTarget)
                  updateCompanyMutation.mutate({
                    name: fd.get("name"),
                    legal_name: fd.get("legal_name"),
                    tax_number: fd.get("tax_number"),
                    address: fd.get("address"),
                    phone: fd.get("phone"),
                    email: fd.get("email"),
                    website: fd.get("website"),
                    fiscal_year_start: Number(fd.get("fiscal_year_start")),
                    base_currency: fd.get("base_currency"),
                  })
                }} className="space-y-4">
                  <div className="grid grid-cols-2 gap-3">
                    <div>
                      <label className="text-xs font-semibold block mb-1">Company Name</label>
                      <Input name="name" defaultValue={companyProfile?.name} required />
                    </div>
                    <div>
                      <label className="text-xs font-semibold block mb-1">Legal Name</label>
                      <Input name="legal_name" defaultValue={companyProfile?.legal_name} />
                    </div>
                  </div>

                  <div className="grid grid-cols-2 gap-3">
                    <div>
                      <label className="text-xs font-semibold block mb-1">Tax ID / NPWP</label>
                      <Input name="tax_number" defaultValue={companyProfile?.tax_number} />
                    </div>
                    <div>
                      <label className="text-xs font-semibold block mb-1">Base Currency</label>
                      <Input name="base_currency" defaultValue={companyProfile?.base_currency || "IDR"} />
                    </div>
                  </div>

                  <div>
                    <label className="text-xs font-semibold block mb-1">Head Office Address</label>
                    <Input name="address" defaultValue={companyProfile?.address} />
                  </div>

                  <div className="grid grid-cols-3 gap-3">
                    <div>
                      <label className="text-xs font-semibold block mb-1">Phone</label>
                      <Input name="phone" defaultValue={companyProfile?.phone} />
                    </div>
                    <div>
                      <label className="text-xs font-semibold block mb-1">Email</label>
                      <Input name="email" defaultValue={companyProfile?.email} />
                    </div>
                    <div>
                      <label className="text-xs font-semibold block mb-1">Website</label>
                      <Input name="website" defaultValue={companyProfile?.website} />
                    </div>
                  </div>

                  <div>
                    <label className="text-xs font-semibold block mb-1">Fiscal Year Start Month (1-12)</label>
                    <Input name="fiscal_year_start" type="number" min="1" max="12" defaultValue={companyProfile?.fiscal_year_start || 1} required />
                  </div>

                  <Button type="submit" size="sm" disabled={updateCompanyMutation.isPending}>Save Profile Updates</Button>
                </form>
              )}
            </CardContent>
          </Card>

          {/* Logo Branding Upload */}
          <Card className="h-fit">
            <CardHeader>
              <CardTitle className="text-xs font-bold flex items-center gap-2">
                <ImageIcon size={14} className="text-primary" />
                Company Branding Logo
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4 text-center">
              <div className="border-2 border-dashed rounded-xl p-4 flex flex-col items-center justify-center bg-accent/20">
                {logoSrc ? (
                  <img src={logoSrc} alt="Company Logo" className="h-20 object-contain mb-2 rounded" />
                ) : (
                  <div className="h-20 w-20 rounded bg-accent flex items-center justify-center text-muted-foreground mb-2">
                    <ImageIcon size={32} />
                  </div>
                )}
                <p className="text-[11px] text-muted-foreground">Supported: PNG, JPG, WEBP, SVG</p>
              </div>

              <form onSubmit={(e) => {
                e.preventDefault()
                const fileInput = (e.currentTarget.elements.namedItem("logo") as HTMLInputElement)
                if (fileInput.files?.[0]) {
                  const fd = new FormData()
                  fd.append("logo", fileInput.files[0])
                  uploadLogoMutation.mutate(fd)
                }
              }} className="space-y-3">
                <Input name="logo" type="file" accept="image/*" required className="text-xs" />
                <Button type="submit" size="sm" variant="outline" className="w-full gap-1" disabled={uploadLogoMutation.isPending}>
                  <Upload size={14} /> Upload New Logo
                </Button>
              </form>
            </CardContent>
          </Card>
        </div>
      )}

      {/* TAB 2: Sequences */}
      {activeTab === "sequences" && (
        <div className="grid md:grid-cols-3 gap-6">
          <Card className="md:col-span-2">
            <CardHeader>
              <CardTitle className="text-sm font-bold flex items-center gap-2">
                <Settings size={16} className="text-primary" />
                Module Numbering Sequences
              </CardTitle>
            </CardHeader>
            <CardContent>
              {isLoadingSeq ? (
                <p className="text-xs text-muted-foreground text-center py-6">Loading sequences...</p>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead className="text-xs font-bold">Module</TableHead>
                      <TableHead className="text-xs font-bold">Prefix</TableHead>
                      <TableHead className="text-xs font-bold">Format Pattern</TableHead>
                      <TableHead className="text-xs font-bold text-right">Next ID</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {sequences.map((seq) => (
                      <TableRow key={seq.uuid}>
                        <TableCell className="text-xs font-bold capitalize">{seq.module.replace("_", " ")}</TableCell>
                        <TableCell className="text-xs font-mono">{seq.prefix}</TableCell>
                        <TableCell className="text-xs font-medium text-muted-foreground">{seq.format}</TableCell>
                        <TableCell className="text-xs font-bold text-right text-primary">{seq.next_sequence}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>

          <Card className="h-fit">
            <CardHeader>
              <CardTitle className="text-xs font-bold flex items-center gap-2">
                <Settings size={14} className="text-primary" />
                Modify Sequence Scheme
              </CardTitle>
            </CardHeader>
            <CardContent>
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                updateSequenceMutation.mutate({
                  module: fd.get("module") as string,
                  prefix: fd.get("prefix") as string,
                  format: fd.get("format") as string,
                })
                e.currentTarget.reset()
              }} className="space-y-3">
                <div>
                  <label className="text-xs font-semibold block mb-1">Target Module</label>
                  <select name="module" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                    <option value="">Select Module</option>
                    {sequences.map((seq) => (
                      <option key={seq.uuid} value={seq.module}>{seq.module.replace("_", " ").toUpperCase()}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">New Prefix</label>
                  <Input name="prefix" placeholder="e.g. SO" required />
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">Sequence Format</label>
                  <Input name="format" placeholder="e.g. {PREFIX}/{YYYY}/{MM}/{SEQ}" required />
                </div>
                <Button type="submit" size="sm" className="w-full">Update Format</Button>
              </form>
            </CardContent>
          </Card>
        </div>
      )}

      {/* TAB 3: Audit Trail Log */}
      {activeTab === "audit" && (
        <Card>
          <CardHeader>
            <CardTitle className="text-sm font-bold flex items-center gap-2">
              <ShieldAlert size={16} className="text-primary" />
              Automatic GORM Mutation Audit Log
            </CardTitle>
          </CardHeader>
          <CardContent>
            {isLoadingAudit ? (
              <p className="text-xs text-muted-foreground text-center py-6">Loading audit logs...</p>
            ) : auditLogs.length === 0 ? (
              <p className="text-xs text-muted-foreground text-center py-6">No audit log entries recorded yet.</p>
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Timestamp</TableHead>
                    <TableHead className="text-xs font-bold">Action</TableHead>
                    <TableHead className="text-xs font-bold">Target Table/Module</TableHead>
                    <TableHead className="text-xs font-bold">User</TableHead>
                    <TableHead className="text-xs font-bold">Record ID</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {auditLogs.map((log) => (
                    <TableRow key={log.uuid}>
                      <TableCell className="text-xs font-mono text-muted-foreground">{new Date(log.created_at).toLocaleString()}</TableCell>
                      <TableCell className="text-xs">
                        <span className={`px-2 py-0.5 rounded text-[10px] font-bold uppercase ${
                          log.action === "create" ? "bg-emerald-100 text-emerald-800" :
                          log.action === "update" ? "bg-blue-100 text-blue-800" : "bg-rose-100 text-rose-800"
                        }`}>
                          {log.action}
                        </span>
                      </TableCell>
                      <TableCell className="text-xs font-bold capitalize">{log.module}</TableCell>
                      <TableCell className="text-xs">{log.user_name || "System Admin"}</TableCell>
                      <TableCell className="text-xs font-mono text-muted-foreground">{log.record_uuid || "-"}</TableCell>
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

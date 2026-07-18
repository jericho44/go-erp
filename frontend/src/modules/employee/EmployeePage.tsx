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
import { Briefcase, Building, Mail, MapPin, UserPlus } from "lucide-react"

type Profile = {
  uuid: string
  first_name: string
  last_name: string
  email: string
  phone: string
  status: string
}

export default function EmployeePage() {
  const queryClient = useQueryClient()
  const [showAddForm, setShowAddForm] = useState(false)

  // Fetch branches, departments, positions
  const { data: branches = [] } = useQuery<any[]>({
    queryKey: ["company-branches"],
    queryFn: async () => {
      const res = await api.get("/company/branches")
      return res.data.data
    }
  })

  const { data: departments = [] } = useQuery<any[]>({
    queryKey: ["company-departments"],
    queryFn: async () => {
      const res = await api.get("/company/departments")
      return res.data.data
    }
  })

  const { data: positions = [] } = useQuery<any[]>({
    queryKey: ["company-positions"],
    queryFn: async () => {
      const res = await api.get("/company/positions")
      return res.data.data
    }
  })

  const { data: employees = [], isLoading } = useQuery<Profile[]>({
    queryKey: ["employees"],
    queryFn: async () => {
      const res = await api.get("/employees")
      return res.data.data
    }
  })

  const createEmployeeMutation = useMutation({
    mutationFn: (req: any) => api.post("/employees", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["employees"] })
      toast.success("Employee profile registered successfully")
      setShowAddForm(false)
    }
  })

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary">Employees Directory</h1>
          <p className="text-xs text-muted-foreground">Manage personnel profiles, contracts, and department assignments</p>
        </div>
        <Button size="sm" onClick={() => setShowAddForm(!showAddForm)}>
          <UserPlus size={16} className="mr-1" />
          {showAddForm ? "View Directory" : "Register Employee"}
        </Button>
      </div>

      {showAddForm ? (
        <Card className="max-w-2xl">
          <CardHeader>
            <CardTitle className="text-sm font-bold">New Employee Profile Registration</CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={(e) => {
              e.preventDefault()
              const fd = new FormData(e.currentTarget)
              createEmployeeMutation.mutate({
                first_name: fd.get("first_name") as string,
                last_name: fd.get("last_name") as string,
                email: fd.get("email") as string,
                phone: fd.get("phone") as string,
                employee_number: fd.get("employee_number") as string,
                status: "active",
                branch_uuid: fd.get("branch_uuid") as string,
                department_uuid: fd.get("department_uuid") as string,
                position_uuid: fd.get("position_uuid") as string,
              })
            }} className="space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="text-xs font-semibold block mb-1">First Name</label>
                  <Input name="first_name" required />
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">Last Name</label>
                  <Input name="last_name" required />
                </div>
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="text-xs font-semibold block mb-1">Email Address</label>
                  <Input name="email" type="email" required />
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">Phone Number</label>
                  <Input name="phone" required />
                </div>
              </div>
              <div>
                <label className="text-xs font-semibold block mb-1">Employee Number (ID)</label>
                <Input name="employee_number" placeholder="e.g. EMP-00123" required />
              </div>

              <div className="grid grid-cols-3 gap-4">
                <div>
                  <label className="text-xs font-semibold block mb-1">Branch</label>
                  <select name="branch_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs focus:ring-1 focus:ring-primary" required>
                    <option value="">Select branch</option>
                    {branches.map((b: any) => (
                      <option key={b.uuid} value={b.uuid}>{b.name}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">Department</label>
                  <select name="department_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs focus:ring-1 focus:ring-primary" required>
                    <option value="">Select dept</option>
                    {departments.map((d: any) => (
                      <option key={d.uuid} value={d.uuid}>{d.name}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">Job Position</label>
                  <select name="position_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs focus:ring-1 focus:ring-primary" required>
                    <option value="">Select title</option>
                    {positions.map((p: any) => (
                      <option key={p.uuid} value={p.uuid}>{p.name}</option>
                    ))}
                  </select>
                </div>
              </div>
              <Button type="submit" size="sm" className="w-full">Register Employee Profile</Button>
            </form>
          </CardContent>
        </Card>
      ) : (
        <Card>
          <CardContent className="pt-6">
            {isLoading ? (
              <p className="text-xs text-muted-foreground text-center py-6">Loading directory...</p>
            ) : employees.length === 0 ? (
              <p className="text-xs text-muted-foreground text-center py-6">No employee records registered yet.</p>
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Name</TableHead>
                    <TableHead className="text-xs font-bold">Email</TableHead>
                    <TableHead className="text-xs font-bold">Phone</TableHead>
                    <TableHead className="text-xs font-bold">Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {employees.map((emp) => (
                    <TableRow key={emp.uuid}>
                      <TableCell className="text-xs font-medium text-foreground">
                        {emp.first_name} {emp.last_name}
                      </TableCell>
                      <TableCell className="text-xs text-muted-foreground">{emp.email}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">{emp.phone}</TableCell>
                      <TableCell className="text-xs">
                        <span className="px-2 py-0.5 rounded-full text-[10px] font-bold bg-green-100 text-green-700">
                          {emp.status}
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

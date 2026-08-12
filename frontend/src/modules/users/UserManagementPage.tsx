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
import { Users, Shield, Key, Check, X, Search } from "lucide-react"

type UserItem = {
  uuid: string
  name: string
  email: string
  status: string
  roles: string[]
  permissions: string[]
  created_at: string
}

type RoleItem = {
  uuid: string
  name: string
  description: string
  permissions: string[]
}

type PermissionItem = {
  uuid: string
  name: string
  description: string
}

export default function UserManagementPage() {
  const queryClient = useQueryClient()
  const [search, setSearch] = useState("")
  const [selectedUserForRoles, setSelectedUserForRoles] = useState<UserItem | null>(null)
  const [selectedUserForPerms, setSelectedUserForPerms] = useState<UserItem | null>(null)

  // Fetch Users
  const { data: users = [], isLoading: isLoadingUsers } = useQuery<UserItem[]>({
    queryKey: ["users-list", search],
    queryFn: async () => {
      const res = await api.get(`/users?search=${search}`)
      return res.data.data
    }
  })

  // Fetch Roles
  const { data: roles = [] } = useQuery<RoleItem[]>({
    queryKey: ["roles-list"],
    queryFn: async () => {
      const res = await api.get("/roles")
      return res.data.data
    }
  })

  // Fetch System Permissions
  const { data: allPermissions = [] } = useQuery<PermissionItem[]>({
    queryKey: ["permissions-list"],
    queryFn: async () => {
      const res = await api.get("/permissions")
      return res.data.data
    }
  })

  // State for Role selection
  const [selectedRoleUUIDs, setSelectedRoleUUIDs] = useState<string[]>([])

  // State for Granular Permissions override map (perm_name -> boolean)
  const [userPermMap, setUserPermMap] = useState<Record<string, boolean>>({})

  // Update Status Mutation
  const updateStatusMutation = useMutation({
    mutationFn: ({ uuid, status }: { uuid: string; status: string }) =>
      api.put(`/users/${uuid}/status`, { status }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["users-list"] })
      toast.success("User status updated")
    }
  })

  // Assign Roles Mutation (Role as Template: auto-loads role permissions)
  const assignRolesMutation = useMutation({
    mutationFn: ({ uuid, role_uuids }: { uuid: string; role_uuids: string[] }) =>
      api.post(`/users/${uuid}/roles`, { role_uuids }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["users-list"] })
      toast.success("Roles assigned & default permissions templated!")
      setSelectedUserForRoles(null)
    }
  })

  // Assign Granular Permissions Mutation
  const assignPermissionsMutation = useMutation({
    mutationFn: ({ uuid, permissions }: { uuid: string; permissions: { permission_name: string; is_allowed: boolean }[] }) =>
      api.post(`/users/${uuid}/permissions`, { permissions }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["users-list"] })
      toast.success("Granular user permissions updated!")
      setSelectedUserForPerms(null)
    }
  })

  const handleOpenRoleModal = (user: UserItem) => {
    setSelectedUserForRoles(user)
    const activeRoleUUIDs = roles
      .filter((r) => user.roles.includes(r.name))
      .map((r) => r.uuid)
    setSelectedRoleUUIDs(activeRoleUUIDs)
  }

  const handleOpenPermModal = (user: UserItem) => {
    setSelectedUserForPerms(user)
    // Populate granular permissions map from user's current effective permissions
    const map: Record<string, boolean> = {}
    allPermissions.forEach((p) => {
      map[p.name] = user.permissions.includes(p.name)
    })
    setUserPermMap(map)
  }

  const handleRoleToggle = (role: RoleItem) => {
    let next: string[]
    if (selectedRoleUUIDs.includes(role.uuid)) {
      next = selectedRoleUUIDs.filter((u) => u !== role.uuid)
    } else {
      next = [...selectedRoleUUIDs, role.uuid]
    }
    setSelectedRoleUUIDs(next)
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary flex items-center gap-2">
            <Users className="h-6 w-6 text-primary" />
            User Management & RBAC Security
          </h1>
          <p className="text-xs text-muted-foreground">Manage system users, assign role templates, and configure granular per-user permissions</p>
        </div>
      </div>

      <div className="flex items-center gap-4">
        <div className="relative flex-1 max-w-sm">
          <Search size={14} className="absolute left-3 top-2.5 text-muted-foreground" />
          <Input 
            placeholder="Search by name or email..." 
            className="pl-9 text-xs" 
            value={search} 
            onChange={(e) => setSearch(e.target.value)} 
          />
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm font-bold">System Users & Security Matrix</CardTitle>
        </CardHeader>
        <CardContent>
          {isLoadingUsers ? (
            <p className="text-xs text-muted-foreground py-6 text-center">Loading users...</p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="text-xs font-bold">User Name</TableHead>
                  <TableHead className="text-xs font-bold">Email</TableHead>
                  <TableHead className="text-xs font-bold">Assigned Roles</TableHead>
                  <TableHead className="text-xs font-bold">Effective Permissions</TableHead>
                  <TableHead className="text-xs font-bold text-center">Status</TableHead>
                  <TableHead className="text-xs font-bold text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {users.map((u) => (
                  <TableRow key={u.uuid}>
                    <TableCell className="text-xs font-bold">{u.name}</TableCell>
                    <TableCell className="text-xs text-muted-foreground">{u.email}</TableCell>
                    <TableCell className="text-xs">
                      <div className="flex flex-wrap gap-1">
                        {u.roles?.length === 0 ? (
                          <span className="text-[10px] text-muted-foreground italic">No role</span>
                        ) : (
                          u.roles?.map((r) => (
                            <span key={r} className="px-2 py-0.5 rounded bg-primary/10 text-primary text-[10px] font-bold uppercase">
                              {r}
                            </span>
                          ))
                        )}
                      </div>
                    </TableCell>
                    <TableCell className="text-xs">
                      <span className="text-xs font-semibold text-muted-foreground">
                        {u.permissions?.length || 0} permissions active
                      </span>
                    </TableCell>
                    <TableCell className="text-xs text-center">
                      <select
                        value={u.status}
                        onChange={(e) => updateStatusMutation.mutate({ uuid: u.uuid, status: e.target.value })}
                        className={`text-[10px] font-bold rounded px-2 py-1 uppercase ${
                          u.status === "active" ? "bg-emerald-100 text-emerald-800" : "bg-rose-100 text-rose-800"
                        }`}
                      >
                        <option value="active">Active</option>
                        <option value="inactive">Inactive</option>
                        <option value="suspended">Suspended</option>
                      </select>
                    </TableCell>
                    <TableCell className="text-xs text-right">
                      <div className="flex justify-end gap-1">
                        <Button 
                          size="sm" 
                          variant="outline" 
                          className="h-7 text-[11px] gap-1"
                          onClick={() => handleOpenRoleModal(u)}
                        >
                          <Shield size={12} /> Assign Role
                        </Button>
                        <Button 
                          size="sm" 
                          variant="default" 
                          className="h-7 text-[11px] gap-1"
                          onClick={() => handleOpenPermModal(u)}
                        >
                          <Key size={12} /> Granular Perms
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {/* ASSIGN ROLE MODAL (Template role assignments) */}
      {selectedUserForRoles && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
          <div className="bg-background border rounded-xl shadow-lg max-w-md w-full p-6 space-y-4">
            <h2 className="text-base font-bold flex items-center gap-2">
              <Shield size={18} className="text-primary" /> Assign Role Template to {selectedUserForRoles.name}
            </h2>
            <p className="text-xs text-muted-foreground">
              Selecting a role automatically templates its permissions to the user.
            </p>
            <div className="space-y-2">
              {roles.map((r) => {
                const isSelected = selectedRoleUUIDs.includes(r.uuid)
                return (
                  <div
                    key={r.uuid}
                    onClick={() => handleRoleToggle(r)}
                    className={`p-3 border rounded-lg cursor-pointer transition-colors flex items-center justify-between ${
                      isSelected ? "border-primary bg-primary/5" : "hover:bg-accent"
                    }`}
                  >
                    <div>
                      <p className="text-xs font-bold capitalize">{r.name}</p>
                      <p className="text-[10px] text-muted-foreground">{r.description || "System security role"}</p>
                    </div>
                    {isSelected && <Check size={16} className="text-primary font-bold" />}
                  </div>
                )
              })}
            </div>
            <div className="flex justify-end gap-2 pt-3 border-t">
              <Button size="sm" variant="outline" onClick={() => setSelectedUserForRoles(null)}>Cancel</Button>
              <Button 
                size="sm" 
                onClick={() => assignRolesMutation.mutate({ uuid: selectedUserForRoles.uuid, role_uuids: selectedRoleUUIDs })}
                disabled={assignRolesMutation.isPending}
              >
                Apply Role Template
              </Button>
            </div>
          </div>
        </div>
      )}

      {/* GRANULAR PERMISSIONS MODAL */}
      {selectedUserForPerms && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
          <div className="bg-background border rounded-xl shadow-lg max-w-xl w-full p-6 space-y-4 max-h-[85vh] overflow-y-auto">
            <h2 className="text-base font-bold flex items-center gap-2">
              <Key size={18} className="text-primary" /> Granular Permission Overrides for {selectedUserForPerms.name}
            </h2>
            <p className="text-xs text-muted-foreground">
              Customize explicit permission allowances for this user independently of their role template.
            </p>

            <div className="grid grid-cols-2 gap-2">
              {allPermissions.map((p) => {
                const isAllowed = !!userPermMap[p.name]
                return (
                  <div
                    key={p.uuid}
                    onClick={() => setUserPermMap({ ...userPermMap, [p.name]: !isAllowed })}
                    className={`p-2 border rounded flex items-center justify-between cursor-pointer transition-colors ${
                      isAllowed ? "bg-emerald-50 border-emerald-300 text-emerald-900" : "bg-card hover:bg-accent"
                    }`}
                  >
                    <span className="text-[11px] font-mono font-medium">{p.name}</span>
                    {isAllowed ? (
                      <span className="px-1.5 py-0.5 rounded bg-emerald-600 text-white text-[9px] font-bold">ALLOWED</span>
                    ) : (
                      <span className="px-1.5 py-0.5 rounded bg-slate-200 text-slate-600 text-[9px]">DENIED</span>
                    )}
                  </div>
                )
              })}
            </div>

            <div className="flex justify-end gap-2 pt-3 border-t">
              <Button size="sm" variant="outline" onClick={() => setSelectedUserForPerms(null)}>Cancel</Button>
              <Button
                size="sm"
                onClick={() => {
                  const permPayload = Object.keys(userPermMap).map((k) => ({
                    permission_name: k,
                    is_allowed: userPermMap[k]
                  }))
                  assignPermissionsMutation.mutate({ uuid: selectedUserForPerms.uuid, permissions: permPayload })
                }}
                disabled={assignPermissionsMutation.isPending}
              >
                Save Granular Perms
              </Button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

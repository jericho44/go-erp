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
import { Scale, BookOpen, Wallet, Landmark } from "lucide-react"

export default function FinancePage() {
  const [activeTab, setActiveTab] = useState<"coa" | "cash" | "bank" | "journals">("coa")
  const [showAddForm, setShowAddForm] = useState(false)
  const queryClient = useQueryClient()

  // Queries
  const { data: coa = [], isLoading: coaLoading } = useQuery<any[]>({
    queryKey: ["finance-coa"],
    queryFn: async () => {
      const res = await api.get("/finance/coa")
      return res.data.data
    }
  })

  const { data: cashAccounts = [] } = useQuery<any[]>({
    queryKey: ["finance-cash"],
    queryFn: async () => {
      const res = await api.get("/finance/cash")
      return res.data.data
    }
  })

  const { data: bankAccounts = [] } = useQuery<any[]>({
    queryKey: ["finance-bank"],
    queryFn: async () => {
      const res = await api.get("/finance/bank")
      return res.data.data
    }
  })

  const { data: journals = [] } = useQuery<any[]>({
    queryKey: ["finance-journals"],
    queryFn: async () => {
      const res = await api.get("/finance/journals")
      return res.data.data
    }
  })

  // Mutations
  const createCOAMutation = useMutation({
    mutationFn: (req: any) => api.post("/finance/coa", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["finance-coa"] })
      toast.success("Account created successfully in Chart of Accounts")
      setShowAddForm(false)
    }
  })

  const createCashMutation = useMutation({
    mutationFn: (req: any) => api.post("/finance/cash", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["finance-cash"] })
      toast.success("Cash box register successfully linked")
      setShowAddForm(false)
    }
  })

  const createBankMutation = useMutation({
    mutationFn: (req: any) => api.post("/finance/bank", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["finance-bank"] })
      toast.success("Bank checking account successfully linked")
      setShowAddForm(false)
    }
  })

  const postJournalMutation = useMutation({
    mutationFn: (req: any) => api.post("/finance/journals", req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["finance-journals"] })
      queryClient.invalidateQueries({ queryKey: ["finance-coa"] })
      toast.success("General Journal entry posted successfully")
      setShowAddForm(false)
    },
    onError: (err: any) => {
      toast.error(err.message || "Failed to post journal. Check debit/credit balance.")
    }
  })

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary">Financial Ledger & Bookkeeping</h1>
          <p className="text-xs text-muted-foreground">Manage corporate Chart of Accounts, cash drawer registries, bank ledgers, and general journals</p>
        </div>
        <Button size="sm" onClick={() => setShowAddForm(!showAddForm)}>
          <Scale size={16} className="mr-1" />
          {showAddForm ? "Cancel" : "Add Registry / Voucher"}
        </Button>
      </div>

      {/* Tabs */}
      <div className="flex gap-2 border-b pb-1 text-sm font-medium">
        <button 
          onClick={() => { setActiveTab("coa"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "coa" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Chart of Accounts
        </button>
        <button 
          onClick={() => { setActiveTab("cash"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "cash" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Cash Boxes
        </button>
        <button 
          onClick={() => { setActiveTab("bank"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "bank" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Bank Accounts
        </button>
        <button 
          onClick={() => { setActiveTab("journals"); setShowAddForm(false) }}
          className={`px-4 py-2 border-b-2 transition-colors ${activeTab === "journals" ? "border-primary text-primary" : "border-transparent text-muted-foreground"}`}
        >
          Journal Entries
        </button>
      </div>

      {showAddForm ? (
        <Card className="max-w-xl">
          <CardHeader><CardTitle className="text-sm font-bold">Financial Registry Setup</CardTitle></CardHeader>
          <CardContent>
            {activeTab === "coa" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createCOAMutation.mutate({
                  code: fd.get("code") as string,
                  name: fd.get("name") as string,
                  type: fd.get("type") as string,
                  status: "active"
                })
              }} className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Account Code</label>
                    <Input name="code" placeholder="e.g. 113000" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Account Type</label>
                    <select name="type" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="asset">Asset</option>
                      <option value="liability">Liability</option>
                      <option value="equity">Equity</option>
                      <option value="revenue">Revenue</option>
                      <option value="expense">Expense</option>
                    </select>
                  </div>
                </div>
                <div>
                  <label className="text-xs font-semibold block mb-1">Account Name</label>
                  <Input name="name" placeholder="e.g. Accounts Receivable" required />
                </div>
                <Button type="submit" size="sm" className="w-full">Create Account</Button>
              </form>
            )}

            {activeTab === "cash" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createCashMutation.mutate({
                  name: fd.get("name") as string,
                  code: fd.get("code") as string,
                  chart_of_account_uuid: fd.get("coa_uuid") as string
                })
              }} className="space-y-4">
                <div>
                  <label className="text-xs font-semibold block mb-1">Cash Register Name</label>
                  <Input name="name" placeholder="e.g. Retail Cashier Drawer A" required />
                </div>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Code Reference</label>
                    <Input name="code" placeholder="e.g. CASH-RETAIL" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">General Ledger Mapping</label>
                    <select name="coa_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select Account</option>
                      {coa.filter(c => c.type === "asset").map((c) => (
                        <option key={c.uuid} value={c.uuid}>{c.code} - {c.name}</option>
                      ))}
                    </select>
                  </div>
                </div>
                <Button type="submit" size="sm" className="w-full">Link Cash Box</Button>
              </form>
            )}

            {activeTab === "bank" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                createBankMutation.mutate({
                  bank_name: fd.get("bank_name") as string,
                  account_number: fd.get("account_number") as string,
                  account_name: fd.get("account_name") as string,
                  chart_of_account_uuid: fd.get("coa_uuid") as string
                })
              }} className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Bank Institution</label>
                    <Input name="bank_name" placeholder="e.g. JPMorgan Chase" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Account Number</label>
                    <Input name="account_number" placeholder="checking account no." required />
                  </div>
                </div>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Holder Name</label>
                    <Input name="account_name" placeholder="Business profile name" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">General Ledger Mapping</label>
                    <select name="coa_uuid" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select Account</option>
                      {coa.filter(c => c.type === "asset").map((c) => (
                        <option key={c.uuid} value={c.uuid}>{c.code} - {c.name}</option>
                      ))}
                    </select>
                  </div>
                </div>
                <Button type="submit" size="sm" className="w-full">Link Bank Checking</Button>
              </form>
            )}

            {activeTab === "journals" && (
              <form onSubmit={(e) => {
                e.preventDefault()
                const fd = new FormData(e.currentTarget)
                postJournalMutation.mutate({
                  reference: "general",
                  notes: fd.get("notes") as string,
                  entries: [
                    {
                      coa_code: fd.get("debit_coa") as string,
                      debit: parseFloat(fd.get("amount") as string),
                      credit: 0
                    },
                    {
                      coa_code: fd.get("credit_coa") as string,
                      debit: 0,
                      credit: parseFloat(fd.get("amount") as string)
                    }
                  ]
                })
              }} className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Debit Account (Increase Assets/Expenses)</label>
                    <select name="debit_coa" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select Account</option>
                      {coa.map((c) => (
                        <option key={c.uuid} value={c.code}>{c.code} - {c.name}</option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Credit Account (Increase Liabilities/Revenues)</label>
                    <select name="credit_coa" className="w-full bg-background border rounded px-3 py-1.5 text-xs" required>
                      <option value="">Select Account</option>
                      {coa.map((c) => (
                        <option key={c.uuid} value={c.code}>{c.code} - {c.name}</option>
                      ))}
                    </select>
                  </div>
                </div>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="text-xs font-semibold block mb-1">Voucher Amount ($)</label>
                    <Input type="number" step="0.01" name="amount" required />
                  </div>
                  <div>
                    <label className="text-xs font-semibold block mb-1">Description / Memo</label>
                    <Input name="notes" placeholder="e.g. transfer cash to bank" required />
                  </div>
                </div>
                <Button type="submit" size="sm" className="w-full">Post Journal Voucher</Button>
              </form>
            )}
          </CardContent>
        </Card>
      ) : (
        <Card>
          <CardContent className="pt-6">
            {activeTab === "coa" && (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Code</TableHead>
                    <TableHead className="text-xs font-bold">Name</TableHead>
                    <TableHead className="text-xs font-bold">Type</TableHead>
                    <TableHead className="text-xs font-bold text-right">Balance</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {coa.map((item) => (
                    <TableRow key={item.uuid}>
                      <TableCell className="text-xs font-bold text-primary">{item.code}</TableCell>
                      <TableCell className="text-xs font-medium">{item.name}</TableCell>
                      <TableCell className="text-xs capitalize">{item.type}</TableCell>
                      <TableCell className="text-xs font-bold text-right">${item.balance.toLocaleString()}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}

            {activeTab === "cash" && (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Register Code</TableHead>
                    <TableHead className="text-xs font-bold">Cash Drawer Name</TableHead>
                    <TableHead className="text-xs font-bold">GL Account</TableHead>
                    <TableHead className="text-xs font-bold text-right">Running Balance</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {cashAccounts.map((c) => (
                    <TableRow key={c.uuid}>
                      <TableCell className="text-xs font-bold">{c.code}</TableCell>
                      <TableCell className="text-xs font-medium">{c.name}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">{c.coa?.code || "111000"}</TableCell>
                      <TableCell className="text-xs font-bold text-right text-green-600">${c.balance.toLocaleString()}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}

            {activeTab === "bank" && (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Bank Name</TableHead>
                    <TableHead className="text-xs font-bold">Account Number</TableHead>
                    <TableHead className="text-xs font-bold">Holder Name</TableHead>
                    <TableHead className="text-xs font-bold text-right">Running Balance</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {bankAccounts.map((b) => (
                    <TableRow key={b.uuid}>
                      <TableCell className="text-xs font-medium">{b.bank_name}</TableCell>
                      <TableCell className="text-xs font-mono">{b.account_number}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">{b.account_name}</TableCell>
                      <TableCell className="text-xs font-bold text-right text-primary">${b.balance.toLocaleString()}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}

            {activeTab === "journals" && (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="text-xs font-bold">Voucher Code</TableHead>
                    <TableHead className="text-xs font-bold">Posting Date</TableHead>
                    <TableHead className="text-xs font-bold">Reference / Memo</TableHead>
                    <TableHead className="text-xs font-bold">Status</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {journals.map((j) => (
                    <TableRow key={j.uuid}>
                      <TableCell className="text-xs font-bold text-primary">{j.journal_number}</TableCell>
                      <TableCell className="text-xs text-muted-foreground">{new Date(j.journal_date).toLocaleDateString()}</TableCell>
                      <TableCell className="text-xs font-medium">{j.notes}</TableCell>
                      <TableCell className="text-xs">
                        <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-green-100 text-green-800">
                          {j.is_posted ? "Posted" : "Draft"}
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

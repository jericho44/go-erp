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
import { Settings, Lock } from "lucide-react"

export default function SettingsPage() {
  const queryClient = useQueryClient()

  // Queries
  const { data: sequences = [], isLoading } = useQuery<any[]>({
    queryKey: ["settings-sequences"],
    queryFn: async () => {
      const res = await api.get("/settings/sequences")
      return res.data.data
    }
  })

  // Mutations
  const updateSequenceMutation = useMutation({
    mutationFn: (variables: { module: string; prefix: string; format: string }) => 
      api.put(`/settings/sequences/${variables.module}`, { prefix: variables.prefix, format: variables.format }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["settings-sequences"] })
      toast.success("Module numbering sequences updated successfully")
    }
  })

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-primary">System Settings</h1>
          <p className="text-xs text-muted-foreground">Adjust system sequence prefixes, numbering schemes, and module preferences</p>
        </div>
      </div>

      <div className="grid md:grid-cols-3 gap-6">
        <Card className="md:col-span-2">
          <CardHeader>
            <CardTitle className="text-sm font-bold flex items-center gap-2">
              <Settings size={16} className="text-primary" />
              Module Numbering Sequences
            </CardTitle>
          </CardHeader>
          <CardContent>
            {isLoading ? (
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
              <Lock size={14} className="text-primary" />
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
                <Input name="format" placeholder="e.g. {PREFIX}/{YEAR}/{MONTH}/{SEQ}" required />
              </div>
              <Button type="submit" size="sm" className="w-full">Update Format</Button>
            </form>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}

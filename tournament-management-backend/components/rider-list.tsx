"use client"

import { useEffect, useState } from "react"
import { apiFetch } from '@/lib/api'
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Trash2 } from 'lucide-react'
import { Badge } from "@/components/ui/badge"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { useToast } from "@/hooks/use-toast"

const API_URL = "http://localhost:8080"

interface Rider {
  id: number
  firstName: string
  lastName: string
  number: number
  phoneNumber?: string
  groupId?: number
}

export function RiderList() {
  const [riders, setRiders] = useState<Rider[]>([])
  const [groups, setGroups] = useState<{ id: number; name: string; riderCount?: number }[]>([])
  const [selectedGroup, setSelectedGroup] = useState<number | null>(null)
  const [loading, setLoading] = useState(false)
  const { toast } = useToast()

  const fetchRiders = async (groupId: number | null = null) => {
    setLoading(true)
    try {
      const url = groupId ? `${API_URL}/api/riders?groupId=${groupId}` : `${API_URL}/api/riders`
      const res = await apiFetch(url)
      if (!res.ok) throw new Error("Failed to fetch riders")
      const data = await res.json()
      // Backend returns array of riders
      setRiders(Array.isArray(data) ? data : [])
    } catch (err) {
      console.error('[v0] Error fetching riders:', err)
      toast({ title: 'خطا', description: 'دریافت لیست راننده‌ها با خطا مواجه شد', variant: 'destructive' })
      setRiders([])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchRiders()
    fetchGroups()
  }, [])

  const fetchGroups = async () => {
    try {
      const res = await apiFetch(`${API_URL}/api/groups`)
      if (!res.ok) throw new Error('Failed to fetch groups')
      const data = await res.json()
      setGroups(Array.isArray(data) ? data : [])
    } catch (err) {
      console.error('[v0] Error fetching groups:', err)
      setGroups([])
    }
  }

  return (
    <Card>
      <CardHeader className="flex items-center justify-between">
        <CardTitle>راننده‌های ثبت‌شده</CardTitle>
        <div className="flex items-center gap-2">
          <Button size="sm" onClick={fetchRiders} disabled={loading}>
            تازه‌سازی
          </Button>
        </div>
      </CardHeader>
      <CardContent>
        {loading ? (
          <div className="text-sm text-muted-foreground">در حال بارگذاری...</div>
        ) : riders.length === 0 ? (
          <div className="text-sm text-muted-foreground">هیچ راننده‌ای ثبت نشده است</div>
        ) : (
          <div className="space-y-2">
            {riders.map((r) => (
              <div key={r.id} className="flex items-center justify-between p-3 border rounded-lg shadow-sm">
                <div>
                  <div className="font-semibold">{r.firstName} {r.lastName}</div>
                  <div className="text-sm text-muted-foreground">شماره: {r.number}</div>
                </div>
                <div className="flex items-center gap-4">
                  <div className="text-sm text-muted-foreground">{r.phoneNumber || '-'}</div>
                  <Badge variant="secondary">{groups.find(g => g.id === r.groupId)?.name || '—'}</Badge>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="text-destructive"
                    onClick={async () => {
                      if (!confirm('آیا مطمئن هستید که می‌خواهید این راننده را حذف کنید؟')) return
                      try {
                        const res = await apiFetch(`${API_URL}/api/riders/${r.id}`, { method: 'DELETE' })
                        if (!res.ok) {
                          let errMsg = 'حذف راننده با خطا مواجه شد'
                          try { const body = await res.json(); errMsg = body.message || body.error || errMsg } catch(e){}
                          throw new Error(errMsg)
                        }
                        toast({ title: 'راننده حذف شد' })
                        fetchRiders(selectedGroup)
                      } catch (e: any) {
                        toast({ title: 'خطا', description: e.message || 'عملیات موفق نبود', variant: 'destructive' })
                      }
                    }}
                  >
                    <Trash2 className="h-4 w-4" />
                  </Button>
                </div>
              </div>
            ))}
          </div>
        )}
      </CardContent>
    </Card>
  )
}

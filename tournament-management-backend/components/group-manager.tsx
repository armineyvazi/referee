'use client'

import { useState, useEffect } from 'react'
import { apiFetch } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card } from '@/components/ui/card'
import { Plus, Trash2, Users, AlertCircle } from 'lucide-react'
import { useToast } from '@/hooks/use-toast'
import { Alert, AlertDescription } from '@/components/ui/alert'

interface Group {
  id: number
  name: string
  riderCount: number
  createdAt?: string
}

export function GroupManager() {
  const API_URL = "http://localhost:8080"
  const [groups, setGroups] = useState<Group[]>([])
  const [newGroupName, setNewGroupName] = useState('')
  const [loading, setLoading] = useState(true)
  const [isOffline, setIsOffline] = useState(false)
  const { toast } = useToast()

  useEffect(() => {
    fetchGroups()
  }, [])

  const fetchGroups = async () => {
    setLoading(true)
    try {
      const controller = new AbortController()
      const timeoutId = setTimeout(() => controller.abort(), 5000)

      const response = await apiFetch(`${API_URL}/api/groups`, {
        signal: controller.signal,
      })
      clearTimeout(timeoutId)

      if (!response.ok) throw new Error('Failed to fetch groups')
      const data = await response.json()
      setGroups(data || [])
      setIsOffline(false)
      
      // Save to localStorage as backup
      localStorage.setItem('racing_groups', JSON.stringify(data || []))
    } catch (error) {
      console.log('[v0] Backend unavailable, using localStorage')
      setIsOffline(true)
      
      // Load from localStorage
      const stored = localStorage.getItem('racing_groups')
      if (stored) {
        setGroups(JSON.parse(stored))
      } else {
        // Default groups if nothing in localStorage
        const defaultGroups = [
          { id: 1, name: '۲۵۰ جوانان', riderCount: 0 },
          { id: 2, name: '۴۵۰ متوسط', riderCount: 0 },
          { id: 3, name: 'سوپربایک آزاد', riderCount: 0 },
        ]
        setGroups(defaultGroups)
        localStorage.setItem('racing_groups', JSON.stringify(defaultGroups))
      }
    } finally {
      setLoading(false)
    }
  }

  const addGroup = async () => {
    if (!newGroupName.trim()) return

    if (isOffline) {
      // Offline mode: add to local state
      const newGroup: Group = {
        id: Date.now(),
        name: newGroupName,
        riderCount: 0,
      }
      const updatedGroups = [...groups, newGroup]
      setGroups(updatedGroups)
      localStorage.setItem('racing_groups', JSON.stringify(updatedGroups))
      setNewGroupName('')
      toast({ title: 'گروه با موفقیت اضافه شد (حالت آفلاین)' })
      return
    }

    try {
      const response = await apiFetch(`${API_URL}/api/groups`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name: newGroupName }),
      })

      if (!response.ok) throw new Error('Failed to create group')
      
      await fetchGroups()
      setNewGroupName('')
      toast({ title: 'گروه با موفقیت اضافه شد' })
    } catch (error) {
      toast({ 
        title: 'خطا در ایجاد گروه', 
        description: 'لطفا دوباره تلاش کنید',
        variant: 'destructive' 
      })
    }
  }

  const deleteGroup = async (id: number) => {
    if (isOffline) {
      // Offline mode: delete from local state
      const updatedGroups = groups.filter((g) => g.id !== id)
      setGroups(updatedGroups)
      localStorage.setItem('racing_groups', JSON.stringify(updatedGroups))
      toast({ title: 'گروه با موفقیت حذف شد (حالت آفلاین)' })
      return
    }

    try {
      const response = await apiFetch(`${API_URL}/api/groups/${id}`, {
        method: 'DELETE',
      })

      if (!response.ok) {
        // Try to parse backend error body and show a friendly message
        let errMsg = 'لطفا دوباره تلاش کنید'
        try {
          const errBody = await response.json()
          if (errBody && (errBody.message || errBody.error)) {
            errMsg = errBody.message || errBody.error
          } else if (typeof errBody === 'string') {
            errMsg = errBody
          }
        } catch (e) {
          // ignore JSON parse errors
        }

        toast({
          title: 'خطا در حذف گروه',
          description: errMsg,
          variant: 'destructive',
        })
        return
      }

      await fetchGroups()
      toast({ title: 'گروه با موفقیت حذف شد' })
    } catch (error) {
      toast({ 
        title: 'خطا در حذف گروه', 
        description: 'لطفا دوباره تلاش کنید',
        variant: 'destructive' 
      })
    }
  }

  const quickAddGroups = () => {
    const persianGroups = [
      '۲۵۰ جوانان',
      '۴۵۰ متوسط',
      'سوپربایک آزاد',
      '۱۲۵ مبتدی',
    ]
    
    persianGroups.forEach(async (name) => {
      if (!groups.find(g => g.name === name)) {
        setNewGroupName(name)
        await addGroup()
      }
    })
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center py-12">
        <div className="text-center">
          <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary mx-auto mb-4" />
          <p className="text-muted-foreground font-sans">در حال بارگذاری گروه‌ها...</p>
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6" dir="rtl">
      {isOffline && (
        <Alert variant="destructive">
          <AlertCircle className="h-4 w-4" />
          <AlertDescription className="font-sans">
            عدم اتصال به سرور - حالت آفلاین فعال است
          </AlertDescription>
        </Alert>
      )}

      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold font-sans">مدیریت گروه‌ها</h2>
          <p className="text-muted-foreground font-sans">پیکربندی دینامیک گروه‌های مسابقه</p>
        </div>
        <Button onClick={quickAddGroups} variant="outline" size="sm" className="font-sans">
          افزودن گروه‌های پیش‌فرض
        </Button>
      </div>

      {/* Add Group Card */}
      <Card className="p-6">
        <div className="flex gap-4">
          <div className="flex-1 space-y-2">
            <Label htmlFor="newGroup" className="text-sm font-medium font-sans">
              نام گروه
            </Label>
            <Input
              id="newGroup"
              value={newGroupName}
              onChange={(e) => setNewGroupName(e.target.value)}
              placeholder="نام گروه را وارد کنید"
              className="h-11 font-sans"
              onKeyDown={(e) => e.key === 'Enter' && addGroup()}
            />
          </div>
          <div className="flex items-end">
            <Button onClick={addGroup} className="h-11 gap-2 font-sans">
              <Plus className="h-4 w-4" />
              افزودن گروه جدید
            </Button>
          </div>
        </div>
      </Card>

      {/* Groups List */}
      {groups.length === 0 ? (
        <Card className="p-12 text-center">
          <Users className="mx-auto h-12 w-12 text-muted-foreground" />
          <p className="mt-4 text-muted-foreground font-sans">هیچ گروهی موجود نیست. برای شروع، یک گروه جدید اضافه کنید.</p>
        </Card>
      ) : (
        <div className="grid gap-4 md:grid-cols-2">
          {groups.map((group) => (
            <Card key={group.id} className="p-6">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-4">
                  <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10">
                    <Users className="h-5 w-5 text-primary" />
                  </div>
                  <div>
                    <h3 className="font-semibold font-sans">{group.name}</h3>
                    <p className="text-sm text-muted-foreground font-sans">
                      تعداد رانندگان: {group.riderCount}
                    </p>
                  </div>
                </div>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => deleteGroup(group.id)}
                  className="gap-2 text-destructive hover:bg-destructive/10 hover:text-destructive"
                >
                  <Trash2 className="h-4 w-4" />
                </Button>
              </div>
            </Card>
          ))}
        </div>
      )}
    </div>
  )
}

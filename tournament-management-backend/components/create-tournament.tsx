'use client'

import { useState } from 'react'
import { apiFetch } from '@/lib/api'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Plus } from 'lucide-react'
import { useToast } from '@/hooks/use-toast'

export function CreateTournament() {
  const [name, setName] = useState('')
  const [lapLimit, setLapLimit] = useState('10')
  const [startTime, setStartTime] = useState('')
  const [durationMinutes, setDurationMinutes] = useState('3')
  const [loading, setLoading] = useState(false)
  const { toast } = useToast()

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)

    try {
      const startTimeIso = startTime ? new Date(startTime).toISOString() : undefined
      const finishWindowSeconds = parseInt(durationMinutes || '0') * 60
      const response = await apiFetch('/api/tournaments', {
        method: 'POST',
        body: JSON.stringify({
          name,
          lapLimit: parseInt(lapLimit),
          startTime: startTimeIso,
          finishWindowSeconds,
          players: [], // Backend will accept empty players list for now
        }),
      })

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}))
        throw new Error(errorData.message || 'خطا در ایجاد مسابقه')
      }

      const data = await response.json()
      console.log('[v0] Tournament created:', data)

      toast({
        title: 'موفق',
        description: 'مسابقه با موفقیت ایجاد شد',
      })

      setName('')
      setLapLimit('10')
    } catch (error) {
      console.error('[v0] Error creating tournament:', error)
      toast({
        title: 'خطا',
        description: error instanceof Error ? error.message : 'ایجاد مسابقه با خطا مواجه شد',
        variant: 'destructive',
      })
    } finally {
      setLoading(false)
    }
  }

  return (
    <Card className="max-w-2xl mx-auto">
      <CardHeader>
        <CardTitle className="text-2xl">ایجاد مسابقه جدید</CardTitle>
        <CardDescription>مسابقه موتورسواری جدید خود را تنظیم کنید</CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit} className="space-y-6">
          <div className="space-y-2">
            <Label htmlFor="name">نام مسابقه</Label>
            <Input
              id="name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="مثال: مسابقات قهرمانی 2024"
              required
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="lapLimit">تعداد دور</Label>
            <Input
              id="lapLimit"
              type="number"
              min="1"
              value={lapLimit}
              onChange={(e) => setLapLimit(e.target.value)}
              required
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="startTime">زمان شروع (اختیاری)</Label>
            <Input
              id="startTime"
              type="datetime-local"
              value={startTime}
              onChange={(e) => setStartTime(e.target.value)}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="durationMinutes">مدت اضافه پس از اتمام (دقیقه)</Label>
            <Input
              id="durationMinutes"
              type="number"
              min="0"
              value={durationMinutes}
              onChange={(e) => setDurationMinutes(e.target.value)}
              required
            />
          </div>

          <Button type="submit" className="w-full gap-2" disabled={loading}>
            <Plus className="h-4 w-4" />
            {loading ? 'در حال ایجاد...' : 'ایجاد مسابقه'}
          </Button>
        </form>
      </CardContent>
    </Card>
  )
}

'use client'

import { useEffect, useState, useRef } from 'react'
import { apiFetch } from '@/lib/api'

const API_URL = "http://localhost:8080"
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Trophy, Clock, User, Flag, RotateCcw } from 'lucide-react'
import { useToast } from '@/hooks/use-toast'

interface PlayerStats {
  player_id: string
  player_name: string
  position: number
  laps_completed: number
  best_lap_time: number
  average_lap_time: number
  total_time: number
  is_finished: boolean
}

interface TournamentStats {
  tournament_id: string
  tournament_name: string
  status: string
  total_players: number
  player_stats: PlayerStats[]
}

interface LiveRaceProps {
  selectedTournamentId: string | null
}

export function LiveRace({ selectedTournamentId }: LiveRaceProps) {
  const [stats, setStats] = useState<TournamentStats | null>(null)
  const [loading, setLoading] = useState(false)
  const [connected, setConnected] = useState(false)
  const wsRef = useRef<WebSocket | null>(null)
  const { toast } = useToast()

  const formatTime = (nanoseconds: number) => {
    if (!nanoseconds) return '--:--:---'
    const ms = nanoseconds / 1000000
    const minutes = Math.floor(ms / 60000)
    const seconds = Math.floor((ms % 60000) / 1000)
    const milliseconds = Math.floor(ms % 1000)
    return `${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}:${milliseconds.toString().padStart(3, '0')}`
  }

  const fetchStats = async (tournamentId: string) => {
    try {
      const response = await apiFetch(`${API_URL}/api/tournaments/${tournamentId}/stats`)
      if (!response.ok) throw new Error('خطا در دریافت آمار')
      const data = await response.json()
      setStats(data)
    } catch (error) {
      toast({
        title: 'خطا',
        description: 'دریافت آمار مسابقه با خطا مواجه شد',
        variant: 'destructive',
      })
    }
  }

  useEffect(() => {
    if (!selectedTournamentId) return

    setLoading(true)
    fetchStats(selectedTournamentId).finally(() => setLoading(false))

    // WebSocket connection
    const ws = new WebSocket('ws://localhost:8080/ws')
    wsRef.current = ws

    ws.onopen = () => {
      setConnected(true)
      console.log('[v0] WebSocket connected')
    }

    ws.onmessage = (event) => {
      const message = JSON.parse(event.data)
      console.log('[v0] WebSocket message received:', message)

      if (message.tournament_id === selectedTournamentId) {
        // Refresh stats on any update
        fetchStats(selectedTournamentId)

        // Show toast for important events
        if (message.type === 'race_complete') {
          toast({
            title: '🏁 مسابقه تمام شد',
            description: `${message.player_name} مسابقه را تمام کرد!`,
          })
        }
      }
    }

    ws.onerror = () => {
      setConnected(false)
      console.log('[v0] WebSocket error')
    }

    ws.onclose = () => {
      setConnected(false)
      console.log('[v0] WebSocket closed')
    }

    return () => {
      ws.close()
    }
  }, [selectedTournamentId])

  const handleRollback = async () => {
    try {
      const response = await apiFetch(`${API_URL}/api/laps/rollback`, {
        method: 'DELETE',
      })
      if (!response.ok) throw new Error('خطا در بازگشت دور')
      toast({
        title: 'موفق',
        description: 'آخرین دور با موفقیت حذف شد',
      })
      if (selectedTournamentId) {
        fetchStats(selectedTournamentId)
      }
    } catch (error) {
      toast({
        title: 'خطا',
        description: 'بازگشت دور با خطا مواجه شد',
        variant: 'destructive',
      })
    }
  }

  if (!selectedTournamentId) {
    return (
      <Card>
        <CardContent className="py-12 text-center">
          <Trophy className="mx-auto h-12 w-12 text-muted-foreground mb-4" />
          <p className="text-muted-foreground">لطفاً یک مسابقه را انتخاب کنید</p>
        </CardContent>
      </Card>
    )
  }

  if (loading) {
    return (
      <Card>
        <CardContent className="py-12 text-center">
          <div className="text-muted-foreground">در حال بارگذاری...</div>
        </CardContent>
      </Card>
    )
  }

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <div>
              <CardTitle className="text-2xl">{stats?.tournament_name}</CardTitle>
              <p className="text-sm text-muted-foreground mt-1">
                {stats?.total_players} راننده در حال رقابت
              </p>
            </div>
            <div className="flex items-center gap-2">
              <Badge variant={connected ? 'default' : 'destructive'}>
                {connected ? '🔴 زنده' : 'قطع شده'}
              </Badge>
              <Button onClick={handleRollback} variant="outline" size="sm" className="gap-2">
                <RotateCcw className="h-4 w-4" />
                بازگشت دور
              </Button>
            </div>
          </div>
        </CardHeader>
      </Card>

      <div className="grid gap-4">
        {stats?.player_stats.map((player) => (
          <Card
            key={player.player_id}
            className={`transition-all ${
              player.position === 1 && player.is_finished ? 'border-yellow-500 border-2' : ''
            }`}
          >
            <CardContent className="py-4">
              <div className="flex items-center gap-4">
                <div className="flex items-center justify-center w-12 h-12 rounded-full bg-primary text-primary-foreground font-bold text-xl">
                  {player.position}
                </div>

                <div className="flex-1 space-y-2">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-2">
                      <User className="h-4 w-4 text-muted-foreground" />
                      <span className="font-semibold text-lg">{player.player_name}</span>
                      {player.is_finished && (
                        <Badge variant="secondary" className="gap-1">
                          <Flag className="h-3 w-3" />
                          پایان
                        </Badge>
                      )}
                    </div>
                    <Badge variant="outline">دور {player.laps_completed}</Badge>
                  </div>

                  <div className="grid grid-cols-3 gap-4 text-sm">
                    <div>
                      <p className="text-muted-foreground mb-1">بهترین زمان</p>
                      <p className="font-mono font-semibold flex items-center gap-1">
                        <Clock className="h-3 w-3" />
                        {formatTime(player.best_lap_time)}
                      </p>
                    </div>
                    <div>
                      <p className="text-muted-foreground mb-1">میانگین زمان</p>
                      <p className="font-mono font-semibold">
                        {formatTime(player.average_lap_time)}
                      </p>
                    </div>
                    <div>
                      <p className="text-muted-foreground mb-1">زمان کل</p>
                      <p className="font-mono font-semibold">{formatTime(player.total_time)}</p>
                    </div>
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>
        ))}

        {(!stats?.player_stats || stats.player_stats.length === 0) && (
          <Card>
            <CardContent className="py-12 text-center">
              <p className="text-muted-foreground">هنوز راننده‌ای ثبت نشده است</p>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  )
}

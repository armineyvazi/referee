'use client'

import { useEffect, useState } from 'react'
import { apiFetch } from '@/lib/api'

const API_URL = "http://localhost:8080"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Play, Trophy, Calendar, Tv } from 'lucide-react'
import { useToast } from '@/hooks/use-toast'

interface Tournament {
  id: number
  name: string
  lap_limit?: number
  lapLimit?: number
  status: 'created' | 'active' | 'finished'
  created_at?: string
  createdAt?: string
  started_at?: string
  startedAt?: string
  finished_at?: string
  finishedAt?: string
}

interface TournamentListProps {
  onSelectTournament?: (id: number) => void
}

export function TournamentList({ onSelectTournament }: TournamentListProps) {
  const [tournaments, setTournaments] = useState<Tournament[]>([])
  const [loading, setLoading] = useState(true)
  const [backendAvailable, setBackendAvailable] = useState(true)
  const [viewingPlayersTournamentId, setViewingPlayersTournamentId] = useState<number | null>(null)
  const [viewingPlayers, setViewingPlayers] = useState<any[]>([])
  const [loadingPlayers, setLoadingPlayers] = useState(false)
  const { toast } = useToast()

  const fetchTournaments = async () => {
    try {
      console.log('[v0] Fetching tournaments from backend...')
      const response = await apiFetch(`${API_URL}/api/tournaments`, {
        signal: AbortSignal.timeout(5000),
      })
      
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}`)
      }
      
      const data = await response.json()
      console.log('[v0] Tournaments received:', data)

      // Support two possible backend shapes:
      // 1) Array response: [{...}, ...]
      // 2) Object response: { tournaments: [{...}, ...] }
      const rawList = Array.isArray(data) ? data : (data && Array.isArray(data.tournaments) ? data.tournaments : [])

      const normalizedData = rawList.map((t: any) => ({
        id: t.id,
        name: t.name,
        lapLimit: t.lap_limit || t.lapLimit,
        status: t.status,
        createdAt: t.created_at || t.createdAt,
        startedAt: t.started_at || t.startedAt,
        finishedAt: t.finished_at || t.finishedAt,
      }))
      
      setTournaments(normalizedData)
      setBackendAvailable(true)
    } catch (error) {
      console.error('[v0] Error fetching tournaments:', error)
      setTournaments([])
      setBackendAvailable(false)
      
      if (loading) {
        toast({
          title: 'خطا در اتصال به سرور',
          description: 'لطفا مطمئن شوید که سرور backend روی پورت 8080 در حال اجرا است',
          variant: 'destructive',
        })
      }
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchTournaments()
    const interval = setInterval(fetchTournaments, 5000)
    return () => clearInterval(interval)
  }, [])

  const startTournament = async (id: number) => {
    try {
      console.log('[v0] Starting tournament:', id)
      const response = await apiFetch(`${API_URL}/api/tournaments/${id}/start`, {
        method: 'POST',
      })
      
      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}))
        throw new Error(errorData.message || 'خطا در شروع مسابقه')
      }
      
      toast({
        title: 'موفق',
        description: 'مسابقه با موفقیت شروع شد',
      })
      
      fetchTournaments()
    } catch (error) {
      console.error('[v0] Error starting tournament:', error)
      toast({
        title: 'خطا',
        description: error instanceof Error ? error.message : 'شروع مسابقه با خطا مواجه شد',
        variant: 'destructive',
      })
    }
  }

  const fetchAndShowPlayers = async (id: number) => {
    try {
      setLoadingPlayers(true)
      setViewingPlayersTournamentId(id)
      const data = await fetchTournamentPlayersRemote(id)
      const players = Array.isArray(data.players) ? data.players : []
      setViewingPlayers(players)
    } catch (error) {
      console.error('[v0] Error fetching tournament players:', error)
      toast({
        title: 'خطا',
        description: 'دریافت لیست شرکت‌کنندگان با خطا مواجه شد',
        variant: 'destructive',
      })
      setViewingPlayers([])
    } finally {
      setLoadingPlayers(false)
    }
  }

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'created':
        return <Badge variant="secondary">ایجاد شده</Badge>
      case 'active':
        return <Badge className="bg-green-500">در حال برگزاری</Badge>
      case 'finished':
        return <Badge variant="outline">پایان یافته</Badge>
      default:
        return null
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center py-12">
        <div className="text-muted-foreground">در حال بارگذاری...</div>
      </div>
    )
  }

  if (!backendAvailable) {
    return (
      <Card className="border-destructive">
        <CardContent className="py-12 text-center">
          <Trophy className="mx-auto h-12 w-12 text-destructive mb-4" />
          <p className="text-lg font-semibold mb-2">سرور در دسترس نیست</p>
          <p className="text-sm text-muted-foreground mb-4">
            لطفا مطمئن شوید که سرور Go backend شما روی http://localhost:8080 در حال اجرا است
          </p>
          <Button onClick={fetchTournaments} variant="outline">
            تلاش مجدد
          </Button>
        </CardContent>
      </Card>
    )
  }

  return (
    <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
      {tournaments.length === 0 ? (
        <Card className="col-span-full">
          <CardContent className="py-12 text-center">
            <Trophy className="mx-auto h-12 w-12 text-muted-foreground mb-4" />
            <p className="text-muted-foreground">هیچ مسابقه‌ای یافت نشد</p>
            <p className="text-sm text-muted-foreground mt-2">
              از تب "ایجاد مسابقه" برای شروع یک مسابقه جدید استفاده کنید
            </p>
          </CardContent>
        </Card>
      ) : (
        tournaments.map((tournament) => (
          <Card key={tournament.id} className="hover:shadow-lg transition-shadow">
            <CardHeader>
              <div className="flex items-start justify-between">
                <CardTitle className="text-xl">{tournament.name}</CardTitle>
                {getStatusBadge(tournament.status)}
              </div>
              <CardDescription>
                <div className="flex items-center gap-2 mt-2">
                  <Calendar className="h-4 w-4" />
                  <span className="text-sm">
                    {new Date(tournament.createdAt).toLocaleDateString('fa-IR')}
                  </span>
                </div>
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className="space-y-4">
                <div className="flex items-center justify-between text-sm">
                  <span className="text-muted-foreground">تعداد دور:</span>
                  <span className="font-semibold">{tournament.lapLimit}</span>
                </div>

                <div className="flex gap-2">
                  {tournament.status === 'created' && (
                    <Button
                      onClick={() => startTournament(tournament.id)}
                      className="w-full gap-2"
                      size="sm"
                    >
                      <Play className="h-4 w-4" />
                      شروع مسابقه
                    </Button>
                  )}
                  {tournament.status === 'active' && (
                    <Button
                      onClick={async () => {
                        if (onSelectTournament) return onSelectTournament(tournament.id)
                        // If no handler provided, fetch and show players for this tournament
                        await fetchAndShowPlayers(tournament.id)
                      }}
                      className="w-full gap-2"
                      variant="secondary"
                      size="sm"
                    >
                      <Tv className="h-4 w-4" />
                      مشاهده زنده
                    </Button>
                  )}
                  {tournament.status === 'finished' && (
                    <Button
                      onClick={async () => {
                        if (onSelectTournament) return onSelectTournament(tournament.id)
                        await fetchAndShowPlayers(tournament.id)
                      }}
                      className="w-full gap-2"
                      variant="outline"
                      size="sm"
                    >
                      <Trophy className="h-4 w-4" />
                      نتایج
                    </Button>
                  )}
                </div>
              </div>
            </CardContent>
            {viewingPlayersTournamentId === tournament.id && (
              <div className="p-4 border-t">
                {loadingPlayers ? (
                  <div className="text-sm text-muted-foreground">در حال بارگذاری شرکت‌کنندگان...</div>
                ) : viewingPlayers.length === 0 ? (
                  <div className="text-sm text-muted-foreground">هیچ شرکت‌کننده‌ای ثبت نام نکرده است</div>
                ) : (
                  <div className="space-y-2">
                    {viewingPlayers.map((p) => (
                      <div key={p.id} className="flex items-center justify-between text-sm">
                        <div>{p.name} {p.last_name}</div>
                        <div className="text-muted-foreground">شماره {p.number}</div>
                      </div>
                    ))}
                    <div className="mt-2">
                      <Button size="sm" variant="ghost" onClick={() => setViewingPlayersTournamentId(null)}>بستن</Button>
                    </div>
                  </div>
                )}
              </div>
            )}
          </Card>
        ))
      )}
    </div>
  )
}

async function fetchTournamentPlayersRemote(id: number) {
  const res = await apiFetch(`${API_URL}/api/tournaments/${id}`)
  if (!res.ok) throw new Error('Failed to fetch tournament details')
  return res.json()
}

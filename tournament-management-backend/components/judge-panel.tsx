"use client"

import { useState, useEffect } from "react"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { toast } from "sonner"
import { X } from 'lucide-react'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog"

const API_URL = "http://localhost:8080"
import { apiFetch } from '@/lib/api'

interface Rider {
  id: number
  number: number
  firstName: string
  lastName: string
}

interface LapRecord {
  riderId: number
  riderNumber: number
  lapNumber: number
  crossingOrder: number
}

interface ParticipantState {
  riderId: number
  number: number
  name: string
  lapsCompleted: number
  crossingOrder: number[]
  hasStarted: boolean
}

export function JudgePanel({ raceId, tournamentId, riders, onExit }: { raceId: number; tournamentId?: number; riders: Rider[]; onExit: () => void }) {
  const [participants, setParticipants] = useState<Map<number, ParticipantState>>(new Map())
  const [passingOrder, setPassingOrder] = useState<LapRecord[]>([])
  const [showFinishDialog, setShowFinishDialog] = useState(false)
  const [tournamentInfo, setTournamentInfo] = useState<{ id?: number; name?: string; status?: string; lapLimit?: number; startTime?: string } | null>(null)

  useEffect(() => {
    // Initialize participants
    const initialParticipants = new Map<number, ParticipantState>()
    riders.forEach((rider) => {
      initialParticipants.set(rider.id, {
        riderId: rider.id,
        number: rider.number,
        name: `${rider.firstName} ${rider.lastName}`,
        lapsCompleted: 0,
        crossingOrder: [],
        hasStarted: false,
      })
    })
    setParticipants(initialParticipants)
  }, [riders])

  // Fetch tournament info (status, lap limit) if we have a tournamentId
  useEffect(() => {
    let mounted = true
    const fetchTournament = async () => {
      const tid = tournamentId ?? raceId
      try {
          const res = await apiFetch(`${API_URL}/api/tournaments/${tid}`)
        if (!res.ok) return
        const data = await res.json()
        if (!mounted) return
        // API returns { tournament: {...}, players: [...] }
        const t = data.tournament || data
        setTournamentInfo({ id: t.id, name: t.name, status: t.status, lapLimit: t.lap_limit ?? t.lapLimit, startTime: t.start_time ?? t.startTime })
      } catch (e) {
        // ignore
      }
    }

    fetchTournament()
    const iv = setInterval(fetchTournament, 5000)
    return () => { mounted = false; clearInterval(iv) }
  }, [raceId, tournamentId])

  const handleRiderTap = async (riderId: number) => {
    try {
      // Use tournamentId (if provided) as the tournament identifier. Fall back to raceId only if no tournamentId.
      const tournamentForApi = tournamentId ?? raceId
      const response = await apiFetch(`${API_URL}/api/laps`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          tournament_id: tournamentForApi,  // Backend uses snake_case
          player_id: riderId       // Backend uses player_id not riderId
        }),
      })

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}))
        throw new Error(errorData.message || "Failed to record lap")
      }

      const data = await response.json()
      console.log('[v0] Lap recorded:', data)

      const lapData = data.lap || data
      const lapNumber = lapData.lap_number || lapData.lapNumber || 1
      const crossingOrder = lapData.crossing_order || lapData.crossingOrder || passingOrder.length + 1

      // Update participant state
      setParticipants((prev) => {
        const newMap = new Map(prev)
        const participant = newMap.get(riderId)
        if (participant) {
          participant.lapsCompleted = lapNumber
          participant.crossingOrder.push(crossingOrder)
          participant.hasStarted = true
          newMap.set(riderId, participant)
        }
        return newMap
      })

      // Add to passing order
      setPassingOrder((prev) => [
        ...prev,
        {
          riderId,
          riderNumber: riders.find((r) => r.id === riderId)?.number || 0,
          lapNumber: lapNumber,
          crossingOrder: crossingOrder,
        },
      ])

      toast.success("دور ثبت شد", {
        description: `شماره ${riders.find((r) => r.id === riderId)?.number} - دور ${lapNumber}`,
      })
    } catch (error) {
      console.error("[v0] Error recording lap:", error)
      toast.error(error instanceof Error ? error.message : "خطا در ثبت دور")
    }
  }

  const handleUndoLap = async (riderId: number) => {
    try {
      const tournamentForApi = tournamentId ?? raceId
      const response = await apiFetch(`${API_URL}/api/laps/rollback`, {
        method: "DELETE",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          tournament_id: tournamentForApi,
          player_id: riderId 
        }),
      })

      if (!response.ok) throw new Error("Failed to undo lap")

      // Update participant state
      setParticipants((prev) => {
        const newMap = new Map(prev)
        const participant = newMap.get(riderId)
        if (participant && participant.lapsCompleted > 0) {
          participant.lapsCompleted -= 1
          participant.crossingOrder.pop()
          participant.hasStarted = participant.lapsCompleted > 0
          newMap.set(riderId, participant)
        }
        return newMap
      })

      // Remove from passing order
      setPassingOrder((prev) => {
        const lastIndex = prev.map((p) => p.riderId).lastIndexOf(riderId)
        if (lastIndex > -1) {
          return [...prev.slice(0, lastIndex), ...prev.slice(lastIndex + 1)]
        }
        return prev
      })

      toast.success("دور حذف شد")
    } catch (error) {
      console.error("[v0] Error undoing lap:", error)
      toast.error("خطا در حذف دور")
    }
  }

  const handleFinishRace = async () => {
    try {
      console.log('[v0] Finishing tournament:', raceId)
      const tournamentForApi = tournamentId ?? raceId
      const response = await apiFetch(`${API_URL}/api/tournaments/${tournamentForApi}/finish`, {
        method: "POST",
      })

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}))
        throw new Error(errorData.message || 'خطا در پایان دادن مسابقه')
      }

      const data = await response.json()
      console.log('[v0] Tournament finished:', data)
      
      toast.success("مسابقه به پایان رسید!")
      setTimeout(() => onExit(), 2000)
    } catch (error) {
      console.error("[v0] Error finishing tournament:", error)
      toast.error(error instanceof Error ? error.message : "خطا در پایان دادن مسابقه")
    }
  }

  const calculateRankings = () => {
    const participantArray = Array.from(participants.values())
    return participantArray
      .filter((p) => p.hasStarted)
      .sort((a, b) => {
        if (b.lapsCompleted !== a.lapsCompleted) {
          return b.lapsCompleted - a.lapsCompleted
        }
        const aLastCrossing = a.crossingOrder[a.crossingOrder.length - 1] || Infinity
        const bLastCrossing = b.crossingOrder[b.crossingOrder.length - 1] || Infinity
        return aLastCrossing - bLastCrossing
      })
  }

  const notStarted = Array.from(participants.values()).filter((p) => !p.hasStarted)
  const started = calculateRankings()

  return (
    <div className="fixed inset-0 bg-background z-50 overflow-hidden" dir="rtl">
      {/* Header */}
      <div className="h-16 border-b flex items-center justify-between px-6 bg-card">
        <div className="flex items-center gap-4">
          <h1 className="text-2xl font-bold font-sans">پنل داوری</h1>
          <Badge variant="outline" className="font-sans">
            مسابقه #{raceId}
          </Badge>
        </div>
          <div className="flex items-center gap-4">
          {tournamentInfo?.name && (
            <div className="text-sm text-muted-foreground font-sans">{tournamentInfo.name} • {tournamentInfo.lapLimit} دور</div>
          )}
          {tournamentInfo?.status !== 'active' && tournamentInfo?.id && (
            <Button variant="outline" onClick={async () => {
              try {
                const res = await apiFetch(`${API_URL}/api/tournaments/${tournamentInfo.id}/start`, { method: 'POST' })
                if (!res.ok) throw new Error('خطا در شروع مسابقه')
                const d = await res.json()
                toast.success('مسابقه شروع شد')
                setTournamentInfo((prev) => prev ? { ...prev, status: 'active' } : prev)
              } catch (e) {
                console.error(e)
                toast.error('شروع مسابقه موفقیت‌آمیز نبود')
              }
            }} className="font-sans">شروع مسابقه</Button>
          )}
          <Button variant="destructive" onClick={() => setShowFinishDialog(true)} className="font-sans">
            پایان مسابقه
          </Button>
          <Button variant="outline" onClick={onExit} className="font-sans">
            خروج
          </Button>
        </div>
      </div>

      {/* 4 Columns */}
      <div className="h-[calc(100vh-4rem)] grid grid-cols-4 gap-4 p-4">
        {/* Column 1: Rider Numbers — preserve original rider order to avoid confusing reordering */}
        <Card className="overflow-y-auto p-4">
          <h2 className="text-lg font-bold mb-4 sticky top-0 bg-card pb-2 font-sans">شماره شرکت‌کنندگان</h2>
          <div className="space-y-2">
            {riders.map((r) => {
              const p = participants.get(r.id)
              const startedFlag = p?.hasStarted
              return (
                <Button
                  key={r.id}
                  onClick={() => handleRiderTap(r.id)}
                  className={`w-full h-16 text-xl font-bold ${startedFlag ? 'bg-green-500 hover:bg-green-600' : 'bg-blue-500 hover:bg-blue-600'} font-sans`} 
                  variant="default"
                >
                  {r.number}
                </Button>
              )
            })}
          </div>
        </Card>

        {/* Column 2: Passing Order */}
        <Card className="overflow-y-auto p-4">
          <h2 className="text-lg font-bold mb-4 sticky top-0 bg-card pb-2 font-sans">ترتیب عبور</h2>
          <div className="space-y-2">
            {passingOrder.map((record, index) => (
              <div
                key={index}
                className="flex items-center justify-between p-3 bg-muted rounded-lg cursor-pointer hover:bg-destructive/20"
                onClick={() => handleUndoLap(record.riderId)}
              >
                <span className="font-bold text-lg font-sans">{record.riderNumber}</span>
                <Badge variant="outline" className="font-sans">
                  عبور #{record.crossingOrder}
                </Badge>
              </div>
            ))}
          </div>
        </Card>

        {/* Column 3: Lap Count */}
        <Card className="overflow-y-auto p-4">
          <h2 className="text-lg font-bold mb-4 sticky top-0 bg-card pb-2 font-sans">تعداد دورها</h2>
          <div className="space-y-2">
            {started.map((participant) => (
              <div
                key={participant.riderId}
                className="flex items-center justify-between p-3 bg-muted rounded-lg cursor-pointer hover:bg-destructive/20"
                onClick={() => handleUndoLap(participant.riderId)}
              >
                <span className="font-bold font-sans">{participant.number}</span>
                <Badge className="font-sans">{participant.lapsCompleted} دور</Badge>
              </div>
            ))}
          </div>
        </Card>

        {/* Column 4: Live Ranking */}
        <Card className="overflow-y-auto p-4">
          <h2 className="text-lg font-bold mb-4 sticky top-0 bg-card pb-2 font-sans">رتبه‌بندی زنده</h2>
          <div className="space-y-2">
            {started.map((participant, index) => (
              <div key={participant.riderId} className="flex items-center gap-3 p-3 bg-muted rounded-lg">
                <Badge variant="default" className="w-8 h-8 flex items-center justify-center font-sans">
                  {index + 1}
                </Badge>
                <div className="flex-1">
                  <div className="font-bold font-sans">{participant.number}</div>
                  <div className="text-sm text-muted-foreground font-sans">
                    {participant.lapsCompleted} دور
                  </div>
                </div>
              </div>
            ))}
          </div>
        </Card>
      </div>

      {/* Finish Race Dialog */}
      <AlertDialog open={showFinishDialog} onOpenChange={setShowFinishDialog}>
        <AlertDialogContent dir="rtl">
          <AlertDialogHeader>
            <AlertDialogTitle className="font-sans">پایان مسابقه؟</AlertDialogTitle>
            <AlertDialogDescription className="font-sans">
              آیا مطمئن هستید که می‌خواهید این مسابقه را به پایان برسانید؟ این عمل قابل برگشت نیست.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel className="font-sans">انصراف</AlertDialogCancel>
            <AlertDialogAction onClick={handleFinishRace} className="font-sans">
              پایان مسابقه
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

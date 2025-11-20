"use client"

import { useState, useEffect } from "react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { toast } from "sonner"
import { apiFetch } from '@/lib/api'
import { JudgePanel } from "@/components/judge-panel"

const API_URL = "http://localhost:8080"

interface Group {
  id: number
  name: string
  riderCount: number
}

interface Tournament {
  id: number
  name: string
}

interface Rider {
  id: number
  number: number
  firstName: string
  lastName: string
  groupId: number
  motorcycle: string
}

export function CreateRace() {
  const [groups, setGroups] = useState<Group[]>([])
  const [tournaments, setTournaments] = useState<Tournament[]>([])
  const [selectedGroupId, setSelectedGroupId] = useState<string>("")
  const [selectedTournamentId, setSelectedTournamentId] = useState<string>("")
  const [isLoading, setIsLoading] = useState(false)
  const [raceActive, setRaceActive] = useState(false)
  const [raceData, setRaceData] = useState<{ raceId: number; tournamentId?: number; riders: Rider[] } | null>(null)

  useEffect(() => {
    fetchGroups()
    fetchTournaments()
  }, [])

  const fetchGroups = async () => {
    try {
      const controller = new AbortController()
      const timeoutId = setTimeout(() => controller.abort(), 5000)

      const response = await apiFetch(`${API_URL}/api/groups`, {
        signal: controller.signal,
      })
      clearTimeout(timeoutId)

      if (!response.ok) throw new Error("Failed to fetch groups")
      const data = await response.json()
      const normalized: Group[] = Array.isArray(data)
        ? data
        : data && Array.isArray(data.groups)
        ? data.groups
        : data && Array.isArray(data.players)
        ? data.players
        : []
      setGroups(normalized)
      if (normalized.length > 0 && !selectedGroupId) setSelectedGroupId(String(normalized[0].id))
    } catch (error) {
      console.error("[v0] Error fetching groups:", error)
      toast.error("خطا در بارگذاری گروه‌ها", {
        description: "لطفاً اطمینان حاصل کنید که سرور در حال اجرا است",
      })
    }
  }

  const fetchTournaments = async () => {
    try {
      const controller = new AbortController()
      const timeoutId = setTimeout(() => controller.abort(), 5000)

      const response = await apiFetch(`${API_URL}/api/tournaments`, {
        signal: controller.signal,
      })
      clearTimeout(timeoutId)

      if (!response.ok) throw new Error("Failed to fetch tournaments")
      const data = await response.json()

      const normalized: Tournament[] = Array.isArray(data)
        ? data
        : data && Array.isArray(data.tournaments)
        ? data.tournaments
        : []

      setTournaments(normalized)
      if (normalized.length > 0) setSelectedTournamentId(String(normalized[0].id))
    } catch (error) {
      console.error("[v0] Error fetching tournaments:", error)
      // Silent: tournaments optional for the UI, but creation must be blocked
    }
  }

  const handleCreateRace = async () => {
    console.log('[v0] handleCreateRace clicked', { selectedGroupId, selectedTournamentId, isLoading })
    if (!selectedGroupId) {
      toast.error("لطفاً یک گروه انتخاب کنید")
      return
    }

    if (!selectedTournamentId) {
      toast.error("لطفاً یک تورنومنت انتخاب کنید یا ابتدا یک تورنومنت ایجاد کنید")
      return
    }

    setIsLoading(true)
    try {
      const controller = new AbortController()
      const timeoutId = setTimeout(() => controller.abort(), 5000)

      const response = await apiFetch(`${API_URL}/api/races`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          tournamentId: parseInt(selectedTournamentId),
          groupId: parseInt(selectedGroupId),
        }),
        signal: controller.signal,
      })
      clearTimeout(timeoutId)

      if (!response.ok) {
        const error = await response.json()
        throw new Error(error.message || "Failed to create race")
      }

      const data = await response.json()
      // data.race should include the tournament id (tournament_id or tournamentId)
      const tournamentId = data.race.tournament_id ?? data.race.tournamentId
      setRaceData({ raceId: data.race.id, tournamentId: tournamentId, riders: data.riders })
      setRaceActive(true)
      toast.success("مسابقه با موفقیت ایجاد شد!")
    } catch (error: any) {
      console.error("[v0] Error creating race:", error)
      toast.error("خطا در ایجاد مسابقه", {
        description: error.message || "لطفاً دوباره تلاش کنید",
      })
    } finally {
      setIsLoading(false)
    }
  }

  // Keyboard shortcut for debugging: press 'S' to trigger the create race handler
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.code === 'KeyS') {
        console.log('[v0] KeyS pressed — triggering handleCreateRace')
        void handleCreateRace()
      }
    }
    if (typeof window !== 'undefined') window.addEventListener('keydown', onKey)
    return () => { if (typeof window !== 'undefined') window.removeEventListener('keydown', onKey) }
  }, [selectedGroupId, selectedTournamentId, isLoading])

  const handleExitRace = () => {
    setRaceActive(false)
    setRaceData(null)
    setSelectedGroupId("")
  }

  if (raceActive && raceData) {
    return (
      // pass both race id and tournament id so judge panel can use correct tournament
      <JudgePanel
        raceId={raceData.raceId}
        tournamentId={raceData.tournamentId}
        riders={raceData.riders}
        onExit={handleExitRace}
      />
    )
  }

  return (
    <Card className="w-full" dir="rtl" style={{ position: 'relative' }}>
      <CardHeader>
        <CardTitle className="font-sans">ایجاد مسابقه جدید</CardTitle>
        <CardDescription className="font-sans">
          یک گروه انتخاب کنید تا مسابقه را شروع کنید
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {/* Debug: floating debug button to test handler regardless of overlays */}
        <div style={{ position: 'absolute', right: 12, top: 12, zIndex: 1000000001, pointerEvents: 'auto' }}>
          <Button size="sm" variant="ghost" onClick={handleCreateRaceDebug}>Debug Start</Button>
        </div>
        <div className="space-y-2">
          <Label htmlFor="group" className="font-sans">
            انتخاب گروه
          </Label>
          <Select value={selectedGroupId} onValueChange={setSelectedGroupId}>
            <SelectTrigger id="group" className="font-sans">
              <SelectValue placeholder="یک گروه را انتخاب کنید" />
            </SelectTrigger>
            <SelectContent>
              {(groups || []).map((group) => (
                <SelectItem key={group.id} value={group.id.toString()} className="font-sans">
                  {group.name} ({group.riderCount} راننده)
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <Button
          onPointerDown={() => console.log('[v0] button onPointerDown')}
          onMouseDown={() => console.log('[v0] button onMouseDown')}
          onClick={handleCreateRace}
          disabled={isLoading}
          className="w-full font-sans"
          style={{ pointerEvents: 'auto', position: 'relative', zIndex: 60 }}
        >
          {isLoading ? "در حال ایجاد..." : "شروع مسابقه"}
        </Button>

        {/* Fixed fallback start button: sits on top of everything to bypass stray overlays during debugging */}
        <div
          style={{
            position: 'fixed',
            left: '50%',
            transform: 'translateX(-50%)',
            bottom: 24,
            zIndex: 1000000002,
            width: 'min(1100px, calc(100% - 96px))',
            pointerEvents: 'auto',
          }}
        >
          <Button
            onClick={() => { console.log('[v0] fixed Start button clicked'); handleCreateRace() }}
            disabled={isLoading}
            className="w-full font-sans"
            size={"lg" as any}
          >
            {isLoading ? "در حال ایجاد..." : "شروع مسابقه (Fixed)"}
          </Button>
        </div>
      </CardContent>
    </Card>
  )
}

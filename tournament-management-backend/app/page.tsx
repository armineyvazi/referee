'use client'

import { useState, useEffect } from 'react'
import { useRouter } from 'next/navigation'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { TournamentList } from '@/components/tournament-list'
import { GroupManager } from '@/components/group-manager'
import { RiderRegistration } from '@/components/rider-registration'
import { RiderList } from '@/components/rider-list'
import { CreateRace } from '@/components/create-race'

export default function Home() {
  const [checkedAuth, setCheckedAuth] = useState(false)
  const [isAdmin, setIsAdmin] = useState(false)
  const router = useRouter()

  useEffect(() => {
    // Check for admin token in localStorage
    try {
      const token = localStorage.getItem('adminToken')
      if (token) {
        setIsAdmin(true)
      } else {
        // Redirect to login if not admin
        router.replace('/login')
      }
    } catch (e) {
      router.replace('/login')
    } finally {
      setCheckedAuth(true)
    }
  }, [])

  if (!checkedAuth) return null

  if (!isAdmin) return null
  return (
    <div className="container mx-auto p-4 max-w-6xl">
      <div className="mb-8 text-center">
        <h1 className="text-4xl font-bold mb-2 font-sans">سیستم مدیریت مسابقات موتورسواری</h1>
        <p className="text-muted-foreground font-sans">Motorcycle Racing Tournament Management</p>
      </div>

      <Tabs defaultValue="tournaments" className="w-full">
        <TabsList className="grid w-full grid-cols-4 font-sans">
          <TabsTrigger value="tournaments" className="font-sans">تورنومنت‌ها</TabsTrigger>
          <TabsTrigger value="groups" className="font-sans">مدیریت گروه‌ها</TabsTrigger>
          <TabsTrigger value="riders" className="font-sans">ثبت‌نام راننده</TabsTrigger>
          <TabsTrigger value="race" className="font-sans">ایجاد مسابقه</TabsTrigger>
        </TabsList>

        <TabsContent value="tournaments" className="mt-6">
          <TournamentList />
        </TabsContent>

        <TabsContent value="groups" className="mt-6">
          <GroupManager />
        </TabsContent>

        <TabsContent value="riders" className="mt-6">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <RiderRegistration />
            <RiderList />
          </div>
        </TabsContent>

        <TabsContent value="race" className="mt-6">
          <CreateRace />
        </TabsContent>
      </Tabs>
    </div>
  )
}

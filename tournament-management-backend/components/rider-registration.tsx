'use client'

import { useState, useEffect } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card } from '@/components/ui/card'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Languages, UserPlus, Calendar, AlertCircle } from 'lucide-react'
import { useToast } from '@/hooks/use-toast'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { apiFetch } from '@/lib/api'

const API_URL = 'http://localhost:8080'

type Language = 'en' | 'fa'

interface RiderFormData {
  firstName: string
  lastName: string
  mobileNumber: string
  riderNumber: string
  motorcycleType: string
  groupId: string
  nationalId: string
  sponsor: string
  teamName: string
  registrationDate: string
}

interface Group {
  id: number
  name: string
  riderCount: number
}

const translations = {
  en: {
    title: 'Rider Registration',
    subtitle: 'Enterprise Motorcycle Racing Management System',
    firstName: 'First Name',
    lastName: 'Last Name',
    mobileNumber: 'Mobile Number',
    riderNumber: 'Rider Number',
    motorcycleType: 'Motorcycle Type',
    group: 'Group',
    nationalId: 'National ID',
    sponsor: 'Sponsor',
    teamName: 'Team Name',
    registrationDate: 'Registration Date',
    submit: 'Register Rider',
    selectGroup: 'Select a group',
    firstNamePlaceholder: 'Enter first name',
    lastNamePlaceholder: 'Enter last name',
    mobileNumberPlaceholder: '+1 (555) 000-0000',
    riderNumberPlaceholder: 'e.g., 42',
    motorcycleTypePlaceholder: 'e.g., Yamaha YZF-R1',
    nationalIdPlaceholder: 'Enter national ID',
    sponsorPlaceholder: 'Enter sponsor name (optional)',
    teamNamePlaceholder: 'Enter team name (optional)',
    success: 'Rider registered successfully!',
    error: 'Please fill in all required fields',
    backendError: 'Backend server unavailable. Using offline mode.',
    motorcycleTypes: {
      sport: 'Sport',
      supersport: 'Supersport',
      superbike: 'Superbike',
      touring: 'Touring',
      cruiser: 'Cruiser',
      other: 'Other',
    },
  },
  fa: {
    title: 'ثبت نام راننده',
    subtitle: 'سیستم مدیریت مسابقات موتورسواری سازمانی',
    firstName: 'نام',
    lastName: 'نام خانوادگی',
    mobileNumber: 'شماره موبایل',
    riderNumber: 'شماره راننده',
    motorcycleType: 'نوع موتورسیکلت',
    group: 'گروه',
    nationalId: 'کد ملی',
    sponsor: 'اسپانسر',
    teamName: 'نام تیم',
    registrationDate: 'تاریخ ثبت نام',
    submit: 'ثبت نام راننده',
    selectGroup: 'یک گروه انتخاب کنید',
    firstNamePlaceholder: 'نام را وارد کنید',
    lastNamePlaceholder: 'نام خانوادگی را وارد کنید',
    mobileNumberPlaceholder: '۰۹۱۲۳۴۵۶۷۸۹',
    riderNumberPlaceholder: 'مثال: ۴۲',
    motorcycleTypePlaceholder: 'مثال: یاماها YZF-R1',
    nationalIdPlaceholder: 'کد ملی را وارد کنید',
    sponsorPlaceholder: 'نام اسپانسر (اختیاری)',
    teamNamePlaceholder: 'نام تیم (اختیاری)',
    success: 'راننده با موفقیت ثبت نام شد!',
    error: 'لطفاً تمام فیلدهای الزامی را پر کنید',
    backendError: 'سرور در دسترس نیست. از حالت آفلاین استفاده می‌شود.',
    motorcycleTypes: {
      sport: 'اسپرت',
      supersport: 'سوپر اسپرت',
      superbike: 'سوپربایک',
      touring: 'تورینگ',
      cruiser: 'کروزر',
      other: 'سایر',
    },
  },
}

const motorcycleTypeOptions = ['sport', 'supersport', 'superbike', 'touring', 'cruiser', 'other']

export function RiderRegistration() {
  const [language, setLanguage] = useState<Language>('fa')
  const [groups, setGroups] = useState<Group[]>([])
  const [isLoadingGroups, setIsLoadingGroups] = useState(true)
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [backendAvailable, setBackendAvailable] = useState(true)
  const { toast } = useToast()

  const [formData, setFormData] = useState<RiderFormData>({
    firstName: '',
    lastName: '',
    mobileNumber: '',
    riderNumber: '',
    motorcycleType: '',
    groupId: '',
    nationalId: '',
    sponsor: '',
    teamName: '',
    registrationDate: new Date().toISOString().split('T')[0],
  })

  const t = translations[language]
  const isRTL = language === 'fa'

  useEffect(() => {
    fetchGroups()
  }, [])

  const fetchGroups = async () => {
    setIsLoadingGroups(true)
    try {
      const controller = new AbortController()
      const timeoutId = setTimeout(() => controller.abort(), 5000)

      const response = await apiFetch(`${API_URL}/api/groups`, {
        signal: controller.signal,
      })
      clearTimeout(timeoutId)

      if (!response.ok) throw new Error('Failed to fetch groups')
      const data = await response.json()
      // Normalize a few possible backend shapes: an array, or an object
      // that contains the groups array under different keys. Fall back
      // to an empty array if nothing usable is found.
      const normalized: Group[] = Array.isArray(data)
        ? data
        : data && Array.isArray(data.groups)
        ? data.groups
        : data && Array.isArray(data.players)
        ? data.players
        : []

      setGroups(normalized)
      setBackendAvailable(true)
      try {
        localStorage.setItem('groups', JSON.stringify(normalized))
      } catch (e) {
        // ignore localStorage errors
      }
    } catch (error) {
      console.error('[v0] Error fetching groups:', error)
      setBackendAvailable(false)
      const storedGroups = localStorage.getItem('groups')
      if (storedGroups) {
        setGroups(JSON.parse(storedGroups))
      }
    } finally {
      setIsLoadingGroups(false)
    }
  }

  const toggleLanguage = () => {
    setLanguage(language === 'en' ? 'fa' : 'en')
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()

    const requiredFields: (keyof RiderFormData)[] = [
      'firstName',
      'lastName',
      'mobileNumber',
      'riderNumber',
      'motorcycleType',
      'groupId',
      'nationalId',
      'registrationDate',
    ]

    const isValid = requiredFields.every((field) => formData[field].trim() !== '')

    if (!isValid) {
      toast({
        title: t.error,
        variant: 'destructive',
      })
      return
    }

    setIsSubmitting(true)
    try {
      const controller = new AbortController()
      const timeoutId = setTimeout(() => controller.abort(), 5000)

      const response = await apiFetch(`${API_URL}/api/riders`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          number: parseInt(formData.riderNumber),
          firstName: formData.firstName,
          lastName: formData.lastName,
          groupId: parseInt(formData.groupId),
          motorcycle: formData.motorcycleType,
          teamName: formData.teamName || null,
          phoneNumber: formData.mobileNumber,
          nationalId: formData.nationalId,
        }),
        signal: controller.signal,
      })
      clearTimeout(timeoutId)

      if (!response.ok) {
        const error = await response.json()
        throw new Error(error.message || 'Failed to register rider')
      }

      toast({
        title: t.success,
      })

      setFormData({
        firstName: '',
        lastName: '',
        mobileNumber: '',
        riderNumber: '',
        motorcycleType: '',
        groupId: '',
        nationalId: '',
        sponsor: '',
        teamName: '',
        registrationDate: new Date().toISOString().split('T')[0],
      })

      fetchGroups()
    } catch (error: any) {
      console.error('[v0] Error registering rider:', error)
      toast({
        title: language === 'en' ? 'Error' : 'خطا',
        description: error.message || (language === 'en' ? 'Failed to register rider' : 'خطا در ثبت نام راننده'),
        variant: 'destructive',
      })
    } finally {
      setIsSubmitting(false)
    }
  }

  const updateField = (field: keyof RiderFormData, value: string) => {
    setFormData((prev) => ({ ...prev, [field]: value }))
  }

  return (
    <div className="min-h-screen bg-background" dir={isRTL ? 'rtl' : 'ltr'}>
      {/* Header */}
      <header className="border-b border-border bg-card">
        <div className="container mx-auto px-6 py-5">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-4">
              <div className="flex h-12 w-12 items-center justify-center rounded-lg bg-primary">
                <UserPlus className="h-6 w-6 text-primary-foreground" />
              </div>
              <div>
                <h1 className="text-2xl font-semibold tracking-tight text-foreground">{t.title}</h1>
                <p className="text-sm text-muted-foreground">{t.subtitle}</p>
              </div>
            </div>
            <Button
              variant="outline"
              size="sm"
              onClick={toggleLanguage}
              className="gap-2 font-medium"
            >
              <Languages className="h-4 w-4" />
              {language === 'en' ? 'FA' : 'EN'}
            </Button>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <main className="container mx-auto px-6 py-12">
        <div className="mx-auto max-w-4xl space-y-4">
          {!backendAvailable && (
            <Alert>
              <AlertCircle className="h-4 w-4" />
              <AlertDescription className="font-sans">{t.backendError}</AlertDescription>
            </Alert>
          )}

          <Card className="border-border bg-card p-8 shadow-sm">
            <form onSubmit={handleSubmit} className="space-y-8">
              {/* Personal Information Section */}
              <div className="space-y-6">
                <div className="flex items-center justify-between border-b border-border pb-4">
                  <h2 className="text-lg font-semibold text-foreground">
                    {language === 'en' ? 'Personal Information' : 'اطلاعات شخصی'}
                  </h2>
                </div>

                <div className="grid gap-6 md:grid-cols-2">
                  {/* First Name */}
                  <div className="space-y-2">
                    <Label htmlFor="firstName" className="text-sm font-medium text-foreground">
                      {t.firstName}
                      <span className="text-destructive">{isRTL ? ' *' : ' *'}</span>
                    </Label>
                    <Input
                      id="firstName"
                      value={formData.firstName}
                      onChange={(e) => updateField('firstName', e.target.value)}
                      placeholder={t.firstNamePlaceholder}
                      className="h-11"
                      required
                    />
                  </div>

                  {/* Last Name */}
                  <div className="space-y-2">
                    <Label htmlFor="lastName" className="text-sm font-medium text-foreground">
                      {t.lastName}
                      <span className="text-destructive">{isRTL ? ' *' : ' *'}</span>
                    </Label>
                    <Input
                      id="lastName"
                      value={formData.lastName}
                      onChange={(e) => updateField('lastName', e.target.value)}
                      placeholder={t.lastNamePlaceholder}
                      className="h-11"
                      required
                    />
                  </div>

                  {/* Mobile Number */}
                  <div className="space-y-2">
                    <Label htmlFor="mobileNumber" className="text-sm font-medium text-foreground">
                      {t.mobileNumber}
                      <span className="text-destructive">{isRTL ? ' *' : ' *'}</span>
                    </Label>
                    <Input
                      id="mobileNumber"
                      type="tel"
                      value={formData.mobileNumber}
                      onChange={(e) => updateField('mobileNumber', e.target.value)}
                      placeholder={t.mobileNumberPlaceholder}
                      className="h-11"
                      required
                    />
                  </div>

                  {/* National ID */}
                  <div className="space-y-2">
                    <Label htmlFor="nationalId" className="text-sm font-medium text-foreground">
                      {t.nationalId}
                      <span className="text-destructive">{isRTL ? ' *' : ' *'}</span>
                    </Label>
                    <Input
                      id="nationalId"
                      value={formData.nationalId}
                      onChange={(e) => updateField('nationalId', e.target.value)}
                      placeholder={t.nationalIdPlaceholder}
                      className="h-11"
                      required
                    />
                  </div>
                </div>
              </div>

              {/* Racing Information Section */}
              <div className="space-y-6">
                <div className="border-b border-border pb-4">
                  <h2 className="text-lg font-semibold text-foreground">
                    {language === 'en' ? 'Racing Information' : 'اطلاعات مسابقه'}
                  </h2>
                </div>

                <div className="grid gap-6 md:grid-cols-2">
                  {/* Rider Number */}
                  <div className="space-y-2">
                    <Label htmlFor="riderNumber" className="text-sm font-medium text-foreground">
                      {t.riderNumber}
                      <span className="text-destructive">{isRTL ? ' *' : ' *'}</span>
                    </Label>
                    <Input
                      id="riderNumber"
                      type="number"
                      value={formData.riderNumber}
                      onChange={(e) => updateField('riderNumber', e.target.value)}
                      placeholder={t.riderNumberPlaceholder}
                      className="h-11"
                      required
                    />
                  </div>

                  {/* Motorcycle Type */}
                  <div className="space-y-2">
                    <Label htmlFor="motorcycleType" className="text-sm font-medium text-foreground">
                      {t.motorcycleType}
                      <span className="text-destructive">{isRTL ? ' *' : ' *'}</span>
                    </Label>
                    <Select
                      value={formData.motorcycleType}
                      onValueChange={(value) => updateField('motorcycleType', value)}
                      required
                    >
                      <SelectTrigger id="motorcycleType" className="h-11">
                        <SelectValue placeholder={t.motorcycleTypePlaceholder} />
                      </SelectTrigger>
                      <SelectContent>
                        {motorcycleTypeOptions.map((type) => (
                          <SelectItem key={type} value={type}>
                            {t.motorcycleTypes[type as keyof typeof t.motorcycleTypes]}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>

                  {/* Group */}
                  <div className="space-y-2">
                    <Label htmlFor="group" className="text-sm font-medium text-foreground">
                      {t.group}
                      <span className="text-destructive">{isRTL ? ' *' : ' *'}</span>
                    </Label>
                    <Select
                      value={formData.groupId}
                      onValueChange={(value) => updateField('groupId', value)}
                      required
                      disabled={isLoadingGroups}
                    >
                      <SelectTrigger id="group" className="h-11">
                        <SelectValue placeholder={isLoadingGroups ? (language === 'en' ? 'Loading...' : 'در حال بارگذاری...') : t.selectGroup} />
                      </SelectTrigger>
                      <SelectContent>
                        {groups.map((group) => (
                          <SelectItem key={group.id} value={group.id.toString()}>
                            {group.name} ({group.riderCount}{' '}
                            {language === 'en' ? 'riders' : 'راننده'})
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>

                  {/* Registration Date */}
                  <div className="space-y-2">
                    <Label
                      htmlFor="registrationDate"
                      className="text-sm font-medium text-foreground"
                    >
                      {t.registrationDate}
                      <span className="text-destructive">{isRTL ? ' *' : ' *'}</span>
                    </Label>
                    <div className="relative">
                      <Input
                        id="registrationDate"
                        type="date"
                        value={formData.registrationDate}
                        onChange={(e) => updateField('registrationDate', e.target.value)}
                        className="h-11"
                        required
                      />
                      <Calendar
                        className={`pointer-events-none absolute top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground ${isRTL ? 'left-3' : 'right-3'}`}
                      />
                    </div>
                  </div>
                </div>
              </div>

              {/* Team & Sponsor Section */}
              <div className="space-y-6">
                <div className="border-b border-border pb-4">
                  <h2 className="text-lg font-semibold text-foreground">
                    {language === 'en' ? 'Team & Sponsor' : 'تیم و اسپانسر'}
                  </h2>
                </div>

                <div className="grid gap-6 md:grid-cols-2">
                  {/* Team Name */}
                  <div className="space-y-2">
                    <Label htmlFor="teamName" className="text-sm font-medium text-foreground">
                      {t.teamName}
                    </Label>
                    <Input
                      id="teamName"
                      value={formData.teamName}
                      onChange={(e) => updateField('teamName', e.target.value)}
                      placeholder={t.teamNamePlaceholder}
                      className="h-11"
                    />
                  </div>

                  {/* Sponsor */}
                  <div className="space-y-2">
                    <Label htmlFor="sponsor" className="text-sm font-medium text-foreground">
                      {t.sponsor}
                    </Label>
                    <Input
                      id="sponsor"
                      value={formData.sponsor}
                      onChange={(e) => updateField('sponsor', e.target.value)}
                      placeholder={t.sponsorPlaceholder}
                      className="h-11"
                    />
                  </div>
                </div>
              </div>

              {/* Submit Button */}
              <div className="flex justify-end pt-6">
                <Button type="submit" size="lg" className="min-w-[200px] gap-2 font-medium" disabled={isSubmitting || isLoadingGroups}>
                  <UserPlus className="h-4 w-4" />
                  {isSubmitting ? (language === 'en' ? 'Submitting...' : 'در حال ثبت...') : t.submit}
                </Button>
              </div>
            </form>
          </Card>
        </div>
      </main>
    </div>
  )
}

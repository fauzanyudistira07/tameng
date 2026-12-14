<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiFetch } from '../services/api'
import { useAuth } from '../composables/useAuth'
import { getFailureExplanation } from '../services/failureExplainer'

const route = useRoute()
const router = useRouter()
const { currentUser, isAdmin, isSuperAdmin, isSecurityAdmin, isSecurityAnalyst } = useAuth()

// Tab Navigation State
const activeTab = ref<'new_scan' | 'my_scans'>('new_scan')
const notesInputRef = ref<HTMLTextAreaElement | null>(null)
const autoFilledBanner = ref<string | null>(null)
const myRepositories = ref<any[]>([])

// Data Types
interface ScanRun {
  id: number
  engine_key: string
  status: 'queued' | 'running' | 'completed' | 'failed' | 'denied' | 'skipped'
  exit_code?: number | null
  started_at?: string | null
  finished_at?: string | null
  failure_reason?: string | null
  runtime_metrics?: Record<string, any> | null
}

interface Finding {
  id?: number
  code?: string
  title: string
  severity: 'critical' | 'high' | 'medium' | 'low' | 'info'
  rule_id?: string
  engine_key?: string
  cwe?: string
  owasp?: string
  cvss?: number
  location?: {
    file_path?: string
    endpoint?: string
    line_start?: number
    line_end?: number
  }
  description?: string
  remediation?: string
}

interface ScanReport {
  id: number
  status: string
  format: string
  metadata?: {
    content?: {
      findings?: Finding[]
      risk_summary?: {
        critical?: number
        high?: number
        medium?: number
        low?: number
        info?: number
        total?: number
      }
    }
  }
}

interface ScanRequest {
  id: number
  code: string
  status: 'pending_approval' | 'queued' | 'running' | 'completed' | 'failed' | 'denied' | 'cancelled'
  progress: number
  created_at: string
  started_at?: string | null
  finished_at?: string | null
  failure_reason?: string | null
  creator_name?: string | null
  creator_email?: string | null
  creator_role?: string | null
  creator_is_admin?: boolean | null
  project?: {
    id: number
    name: string
    code: string
  }
  repository?: {
    id: number
    name: string
    url: string
    default_branch?: string
    metadata?: Record<string, any>
  }
  target?: {
    id: number
    name: string
    type: string
    base_url?: string
    hostname?: string
  }
  scan_profile?: {
    id: number
    key: string
    name: string
  }
  authorization?: {
    id: number
    code: string
    status: string
    valid_until?: string | null
    valid_from?: string | null
  }
  engine_plan?: Array<{ engine_key: string }>
  scan_runs?: ScanRun[]
  reports?: ScanReport[]
}

// State
const scanRequests = ref<ScanRequest[]>([])
const isLoadingRequests = ref(false)
const isSubmitting = ref(false)
const isRerunningId = ref<number | null>(null)
const selectedRequestForDetail = ref<ScanRequest | null>(null)
const activeAiFindingKey = ref<string | null>(null)

// Admin Approval Actions State
const isApprovingId = ref<number | null>(null)
const isRejectingId = ref<number | null>(null)
const rejectModalJob = ref<ScanRequest | null>(null)
const rejectReasonInput = ref('')
const isSubmittingReject = ref(false)

async function approveScanRequest(job: ScanRequest) {
  isApprovingId.value = job.id
  try {
    const res = await apiFetch(`/api/my/scan-requests/${job.id}/approve`, {
      method: 'POST'
    })
    if (res?.scan_request) {
      const idx = scanRequests.value.findIndex(j => j.id === job.id)
      if (idx !== -1) {
        scanRequests.value[idx] = res.scan_request
      }
      showAlert('success', `Pengajuan scan #${job.code} disetujui dan telah masuk ke antrean runner pemindaian.`)
    }
  } catch (err: any) {
    showAlert('danger', err?.message || 'Gagal menyetujui pengajuan scan.')
  } finally {
    isApprovingId.value = null
  }
}

function openRejectModal(job: ScanRequest) {
  rejectModalJob.value = job
  rejectReasonInput.value = ''
}

async function submitRejectScanRequest() {
  if (!rejectModalJob.value) return
  isSubmittingReject.value = true
  const job = rejectModalJob.value
  try {
    const res = await apiFetch(`/api/my/scan-requests/${job.id}/reject`, {
      method: 'POST',
      body: JSON.stringify({
        reason: rejectReasonInput.value.trim() || 'Permintaan tidak disetujui oleh Administrator SOC'
      })
    })
    if (res?.scan_request) {
      const idx = scanRequests.value.findIndex(j => j.id === job.id)
      if (idx !== -1) {
        scanRequests.value[idx] = res.scan_request
      }
      showAlert('warning', `Pengajuan scan #${job.code} telah ditolak.`)
      rejectModalJob.value = null
    }
  } catch (err: any) {
    showAlert('danger', err?.message || 'Gagal menolak pengajuan scan.')
  } finally {
    isSubmittingReject.value = false
  }
}

interface AiRemediationResult {
  summary?: string
  category?: string
  cause?: string
  attack_vector?: string
  business_impact?: string
  code_diff?: string
  vulnerable_code?: string
  secure_code?: string
  mitigation_checklist?: string[]
  verification_command?: string
  ai_model?: string
  ai_badge?: string
  is_live_llm?: boolean
  cwe?: string
  owasp?: string
  cvss_score?: number
  disclaimer?: string
  raw_text?: string
}
const aiRemediationData = ref<AiRemediationResult | null>(null)
const isLoadingAiRemediation = ref(false)
const copiedPatch = ref(false)
function copyCodePatch(code?: string) {
  if (!code) return
  if (navigator.clipboard) {
    navigator.clipboard.writeText(code).then(() => {
      copiedPatch.value = true
      setTimeout(() => { copiedPatch.value = false }, 2000)
    }).catch(() => {})
  }
}
const rerunConfirmRequest = ref<ScanRequest | null>(null)
const expandedJobId = ref<number | null>(null)

// Ticker & Refresh
const nowTimestamp = ref<number>(Date.now())
let secondTickerTimer: any = null
let autoRefreshTimer: any = null
const autoRefreshEnabled = ref(true)
const lastSyncedAt = ref<string>('')

// Filter & Pagination for Tab 2 (My Scans)
const filterStatus = ref<'all' | 'pending' | 'running' | 'queued' | 'completed' | 'failed'>('all')
const searchQuery = ref('')
const currentPage = ref(1)
const pageSize = ref(10)

// Findings Modal Filter
const findingsFilter = ref<'all' | 'critical' | 'high' | 'medium' | 'low'>('all')

// Toast Alert
const alertMessage = ref<{ type: 'success' | 'danger' | 'info' | 'warning'; text: string } | null>(null)

function showAlert(type: 'success' | 'danger' | 'info' | 'warning', text: string) {
  alertMessage.value = { type, text }
  setTimeout(() => {
    if (alertMessage.value?.text === text) {
      alertMessage.value = null
    }
  }, 5000)
}

// -------------------------------------------------------------
// Form State (Tab 1: Buat Pemindaian Baru)
// -------------------------------------------------------------
type ScanType = 'repository' | 'web' | 'api' | 'container' | 'mobile'

const assetTypes: {
  key: ScanType
  title: string
  badge: string
  badgeClass: string
  icon: string
  desc: string
  placeholder: string
  engines: string[]
}[] = [
  {
    key: 'repository',
    title: 'Source Code Repositori',
    badge: 'SAST & Secrets',
    badgeClass: 'bg-azure-lt',
    icon: 'git-branch',
    desc: 'Audit celah logika kode, secret/kunci API bocor, dan paket pustaka dependensi rentan.',
    placeholder: 'https://github.com/organisasi/nama-repositori',
    engines: ['semgrep', 'gitleaks', 'trivy', 'grype', 'syft']
  },
  {
    key: 'web',
    title: 'Website / Web Application',
    badge: 'DAST Web',
    badgeClass: 'bg-blue-lt',
    icon: 'world',
    desc: 'Pemindaian dinamis aktif celah OWASP Top 10, XSS, CSRF, dan konfigurasi sertifikat TLS/SSL.',
    placeholder: 'https://app.instansi.go.id',
    engines: ['zap', 'nuclei', 'testssl']
  },
  {
    key: 'api',
    title: 'REST API Endpoint',
    badge: 'DAST API',
    badgeClass: 'bg-cyan-lt',
    icon: 'api',
    desc: 'Pengujian endpoint REST API, miskonfigurasi CORS, kebocoran header, dan enkripsi payload.',
    placeholder: 'https://api.instansi.go.id/v1',
    engines: ['nuclei', 'zap', 'testssl']
  },
  {
    key: 'container',
    title: 'Container Image',
    badge: 'Docker & OCI',
    badgeClass: 'bg-purple-lt',
    icon: 'box',
    desc: 'Inspeksi CVE paket OS container, konfigurasi Dockerfile, dan katalog SBOM aplikasi.',
    placeholder: 'docker.io/library/nginx:alpine atau ghcr.io/org/app:latest',
    engines: ['trivy', 'grype', 'hadolint']
  },
  {
    key: 'mobile',
    title: 'Aplikasi Mobile',
    badge: 'APK & IPA Binary',
    badgeClass: 'bg-pink-lt',
    icon: 'device-mobile',
    desc: 'Analisis statis binary Android (.apk, .aab) atau iOS (.ipa, .zip) menggunakan MobSF.',
    placeholder: 'Unggah file binary aplikasi mobile (.apk, .ipa, .aab)',
    engines: ['mobsf', 'semgrep', 'gitleaks', 'trivy']
  }
]

const form = reactive({
  scan_type: 'repository' as ScanType,
  project_name: '',
  asset_url: '',
  default_branch: 'main',
  is_private: false,
  access_token: '',
  auth_type: 'none' as 'none' | 'header' | 'cookie' | 'basic' | 'form_login',
  login_url_path: '/login',
  auth_header_name: 'Authorization',
  auth_header_value: '',
  auth_username: '',
  auth_password: '',
  notes: ''
})

// Mobile File Upload
const mobileFile = ref<File | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const isDragging = ref(false)
const showAuthOptions = ref(false)

const currentAssetConfig = computed(() => {
  return assetTypes.find(a => a.key === form.scan_type) || assetTypes[0]
})

function selectAssetType(type: ScanType) {
  form.scan_type = type
  if (type !== 'mobile') {
    removeMobileFile()
  }
}

function handleFileDrop(e: DragEvent) {
  isDragging.value = false
  if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) {
    processMobileFile(e.dataTransfer.files[0])
  }
}

function handleFileInput(e: Event) {
  const target = e.target as HTMLInputElement
  if (target.files && target.files.length > 0) {
    processMobileFile(target.files[0])
  }
}

function processMobileFile(file: File) {
  const ext = file.name.split('.').pop()?.toLowerCase() || ''
  if (!['apk', 'ipa', 'aab', 'zip'].includes(ext)) {
    showAlert('danger', 'Format file tidak didukung. Mohon unggah file aplikasi mobile (.apk, .ipa, .aab, atau .zip).')
    return
  }
  if (file.size > 200 * 1024 * 1024) {
    showAlert('danger', 'Ukuran file melebihi batas maksimum 200MB.')
    return
  }
  mobileFile.value = file
  if (!form.project_name) {
    form.project_name = file.name.replace(/\.[^/.]+$/, '').replace(/[-_]/g, ' ')
  }
}

function removeMobileFile() {
  mobileFile.value = null
  if (fileInputRef.value) {
    fileInputRef.value.value = ''
  }
}

function autoFillProjectName() {
  if (form.project_name) return
  if (form.scan_type === 'repository' && form.asset_url) {
    const parts = form.asset_url.replace(/\/+$/, '').split('/')
    if (parts.length >= 2) {
      form.project_name = parts[parts.length - 1].replace(/\.git$/, '')
    }
  } else if (form.scan_type === 'web' && form.asset_url) {
    try {
      const u = new URL(form.asset_url)
      form.project_name = u.hostname
    } catch {}
  } else if (form.scan_type === 'container' && form.asset_url) {
    form.project_name = form.asset_url.split(':')[0]
  }
}

// Reset Form
function resetForm() {
  form.scan_type = 'repository'
  form.project_name = ''
  form.asset_url = ''
  form.default_branch = 'main'
  form.is_private = false
  form.access_token = ''
  form.auth_type = 'none'
  form.login_url_path = '/login'
  form.auth_header_name = 'Authorization'
  form.auth_header_value = ''
  form.auth_username = ''
  form.auth_password = ''
  form.notes = ''
  removeMobileFile()
  showAuthOptions.value = false
  autoFilledBanner.value = null
}

async function loadMyRepositories() {
  try {
    const res = await apiFetch('/api/repositories')
    if (res && Array.isArray(res.repositories)) {
      myRepositories.value = res.repositories
    }
  } catch (err) {
    console.warn('[MyScanRequests] Gagal memuat repositori terdaftar:', err)
  }
}

function selectPredefinedRepo(repo: any) {
  form.scan_type = 'repository'
  form.project_name = repo.project?.name || repo.name
  form.asset_url = repo.url && (repo.url.startsWith('http://') || repo.url.startsWith('https://'))
    ? repo.url
    : (repo.name.includes('/') ? `https://github.com/${repo.name}.git` : repo.name)
  form.default_branch = repo.default_branch || 'main'

  const btnLabel = (isAdmin.value || isSecurityAnalyst.value) ? 'Jalankan Pemindaian Langsung' : 'Ajukan Pemindaian ke Admin SOC'
  autoFilledBanner.value = `Target pemindaian untuk [${form.project_name}] berhasil dimuat otomatis. Silakan lengkapi deskripsi di bawah ini, lalu klik '${btnLabel}'.`

  nextTick(() => {
    if (notesInputRef.value) {
      notesInputRef.value.focus()
      notesInputRef.value.scrollIntoView({ behavior: 'smooth', block: 'center' })
    }
  })
}

function applyQueryParams() {
  const q = route.query
  if (q.scan_type || q.project_name || q.asset_url || q.action === 'new') {
    activeTab.value = 'new_scan'

    if (q.scan_type && ['repository', 'web', 'api', 'container', 'mobile'].includes(q.scan_type as string)) {
      form.scan_type = q.scan_type as ScanType
    }
    if (q.project_name) {
      form.project_name = String(q.project_name)
    }
    if (q.asset_url) {
      form.asset_url = String(q.asset_url)
    }
    if (q.branch) {
      form.default_branch = String(q.branch)
    }

    const btnLabel = (isAdmin.value || isSecurityAnalyst.value) ? 'Jalankan Pemindaian Langsung' : 'Ajukan Pemindaian ke Admin SOC'
    autoFilledBanner.value = `Target pemindaian untuk [${form.project_name || form.asset_url}] berhasil dimuat otomatis. Silakan lengkapi deskripsi di bawah ini, lalu klik '${btnLabel}'.`

    nextTick(() => {
      if (notesInputRef.value) {
        notesInputRef.value.focus()
        notesInputRef.value.scrollIntoView({ behavior: 'smooth', block: 'center' })
      }
    })
  }
}

// Submit Scan Request
async function submitScanRequest() {
  if (!form.project_name.trim()) {
    showAlert('danger', 'Nama proyek wajib diisi.')
    return
  }

  if (form.scan_type === 'mobile') {
    if (!mobileFile.value && !form.asset_url.trim()) {
      showAlert('danger', 'Silakan unggah file binary aplikasi mobile (.apk, .ipa) atau masukkan URL aset.')
      return
    }
  } else {
    if (!form.asset_url.trim()) {
      showAlert('danger', `URL/identitas target untuk ${currentAssetConfig.value.title} wajib diisi.`)
      return
    }
  }

  isSubmitting.value = true
  try {
    let bodyPayload: any
    if (mobileFile.value) {
      const formData = new FormData()
      formData.append('scan_type', form.scan_type)
      formData.append('project_name', form.project_name.trim())
      formData.append('file', mobileFile.value)
      if (form.notes) formData.append('notes', form.notes)
      bodyPayload = formData
    } else {
      bodyPayload = {
        scan_type: form.scan_type,
        project_name: form.project_name.trim(),
        asset_url: form.asset_url.trim(),
        default_branch: form.default_branch || 'main',
        is_private: form.is_private,
        access_token: form.access_token || undefined,
        auth_type: form.auth_type,
        login_url_path: form.auth_type === 'form_login' ? form.login_url_path : undefined,
        auth_header_name: form.auth_type === 'header' ? form.auth_header_name : undefined,
        auth_header_value: form.auth_type === 'header' ? form.auth_header_value : undefined,
        auth_username: form.auth_type === 'basic' || form.auth_type === 'form_login' ? form.auth_username : undefined,
        auth_password: form.auth_type === 'basic' || form.auth_type === 'form_login' ? form.auth_password : undefined,
        notes: form.notes || undefined
      }
    }

    const res = await apiFetch('/api/my/scan-requests', {
      method: 'POST',
      body: mobileFile.value ? bodyPayload : JSON.stringify(bodyPayload)
    })

    const newScan = res?.scan_request || res?.scan_job
    const defaultMsg = 'Pengajuan pemindaian berhasil dikirimkan! Status saat ini: Menunggu Persetujuan Admin.'
    showAlert('success', res?.message || defaultMsg)
    resetForm()
    activeTab.value = 'my_scans'
    await loadMyScanRequests(false)
  } catch (err: any) {
    showAlert('danger', err?.message || 'Gagal mengajukan pemindaian.')
  } finally {
    isSubmitting.value = false
  }
}

// -------------------------------------------------------------
// Load Requests & Ticker (Tab 2)
// -------------------------------------------------------------
async function loadMyScanRequests(showLoading = false) {
  if (showLoading) isLoadingRequests.value = true
  try {
    const res = await apiFetch('/api/my/scan-requests')
    if (res && Array.isArray(res.scan_requests)) {
      scanRequests.value = res.scan_requests
    }
    const d = new Date()
    lastSyncedAt.value = d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
  } catch (err: any) {
    console.warn('[MyScanRequests] Gagal memuat riwayat:', err)
  } finally {
    if (showLoading) isLoadingRequests.value = false
  }
}

// KPIs
const kpiCounts = computed(() => {
  const total = scanRequests.value.length
  const pending = scanRequests.value.filter(j => j.status === 'pending_approval').length
  const running = scanRequests.value.filter(j => j.status === 'running').length
  const queued = scanRequests.value.filter(j => j.status === 'queued').length
  const completed = scanRequests.value.filter(j => j.status === 'completed').length
  const failed = scanRequests.value.filter(j => ['failed', 'denied', 'cancelled'].includes(j.status)).length
  return { total, pending, running, queued, completed, failed }
})

// Filtered & Paginated Requests (Murni Identik dengan Pekerjaan Scan)
const filteredRequests = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const list = scanRequests.value.filter(job => {
    // Status Filter
    if (filterStatus.value === 'pending' && job.status !== 'pending_approval') return false
    if (filterStatus.value === 'running' && job.status !== 'running') return false
    if (filterStatus.value === 'queued' && job.status !== 'queued') return false
    if (filterStatus.value === 'completed' && job.status !== 'completed') return false
    if (filterStatus.value === 'failed' && !['failed', 'denied', 'cancelled'].includes(job.status)) return false

    // Search Query: MURNI HANYA NAMA PROYEK (Sama persis dengan Pekerjaan Scan)
    if (!q) return true
    const projName = (job.project?.name || '').toLowerCase()
    return projName.includes(q)
  })

  return list.sort((a, b) => {
    const timeA = a.queued_at || a.created_at ? new Date(a.queued_at || a.created_at).getTime() : a.id
    const timeB = b.queued_at || b.created_at ? new Date(b.queued_at || b.created_at).getTime() : b.id
    return timeB - timeA
  })
})

const totalPages = computed(() => Math.max(1, Math.ceil(filteredRequests.value.length / pageSize.value)))

const paginatedRequests = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredRequests.value.slice(start, start + pageSize.value)
})

watch([filterStatus, searchQuery], () => {
  currentPage.value = 1
})

// Duration Formatter
function calculateDuration(job: ScanRequest): string {
  if (job.started_at && job.finished_at) {
    const diffMs = new Date(job.finished_at).getTime() - new Date(job.started_at).getTime()
    if (diffMs > 0) {
      const totalSec = Math.round(diffMs / 1000)
      const mins = Math.floor(totalSec / 60)
      const secs = totalSec % 60
      return mins > 0 ? `${mins}m ${secs}s` : `${secs}s`
    }
  }

  if (job.status === 'running') {
    if (job.started_at) {
      const diffSec = Math.max(0, Math.round((nowTimestamp.value - new Date(job.started_at).getTime()) / 1000))
      const m = Math.floor(diffSec / 60)
      const s = diffSec % 60
      return `Berjalan: ${m > 0 ? `${m}m ${s}s` : `${s}s`}`
    }
    return 'Sedang berjalan...'
  }

  if (job.status === 'queued') {
    return 'Menunggu antrean...'
  }

  return '-'
}

function formatTime(isoStr?: string | null): string {
  if (!isoStr) return '-'
  const d = new Date(isoStr)
  return d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' }) +
    ' (' + d.toLocaleDateString('id-ID', { day: 'numeric', month: 'short' }) + ')'
}

function isJobPartialSuccess(job: ScanRequest): boolean {
  if (job.status !== 'completed') return false
  if (job.failure_reason) return true
  if (job.scan_runs && job.scan_runs.some(r => ['failed', 'denied'].includes(r.status))) {
    return true
  }
  return false
}

function getJobStatusBadgeClass(job: ScanRequest): string {
  if (isJobPartialSuccess(job)) {
    return 'bg-warning text-warning-fg'
  }
  switch (job.status) {
    case 'pending_approval': return 'bg-warning text-dark fw-bold'
    case 'completed': return 'bg-success text-success-fg'
    case 'running': return 'bg-primary text-primary-fg'
    case 'queued': return 'bg-azure text-azure-fg'
    case 'failed':
    case 'denied':
    case 'cancelled': return 'bg-danger text-danger-fg'
    default: return 'bg-secondary text-secondary-fg'
  }
}

function getValidityBadgeInfo(job: ScanRequest): { text: string; badgeClass: string; tooltip: string } {
  if (job.creator_is_admin || !job.authorization?.valid_until) {
    return {
      text: 'Tanpa Batas (Admin)',
      badgeClass: 'bg-success-lt text-success',
      tooltip: 'Otorisasi pemindaian ini permanen tanpa batas masa berlaku (Akses Administrator SOC)'
    }
  }

  const validUntilStr = job.authorization.valid_until
  const validUntilDate = new Date(validUntilStr)
  const isExpired = validUntilDate.getTime() < Date.now()
  const formattedDate = validUntilDate.toLocaleDateString('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  })

  if (isExpired) {
    return {
      text: `Kedaluwarsa (${formattedDate})`,
      badgeClass: 'bg-danger-lt text-danger',
      tooltip: `Masa berlaku otorisasi 7 hari telah habis pada ${formattedDate}. Pemindaian ulang memerlukan permohonan baru atau persetujuan Admin.`
    }
  }

  return {
    text: `Berlaku s/d ${formattedDate}`,
    badgeClass: 'bg-info-lt text-info',
    tooltip: `Masa berlaku otorisasi pengguna aktif hingga ${formattedDate} (Sesuai batas 7 hari kepatuhan RoE)`
  }
}

function getJobStatusLabel(job: ScanRequest): string {
  if (isJobPartialSuccess(job)) return 'Selesai Parsial'
  switch (job.status) {
    case 'pending_approval': return 'Menunggu Persetujuan Admin'
    case 'completed': return 'Selesai'
    case 'running': return 'Berjalan'
    case 'queued': return 'Antrean'
    case 'failed': return 'Gagal'
    case 'denied': return 'Ditolak'
    case 'cancelled': return 'Dibatalkan / Ditolak'
    default: return job.status
  }
}

function assetBadgeInfo(job: ScanRequest) {
  if (job.repository) {
    const isMobile = job.repository.metadata?.scan_type === 'mobile' || job.repository.metadata?.is_direct_file
    return {
      type: isMobile ? 'Mobile App' : 'Repository',
      label: job.repository.name,
      badgeClass: isMobile ? 'bg-purple-lt' : 'bg-azure-lt',
      icon: isMobile ? 'device-mobile' : 'git-branch'
    }
  }

  if (job.target) {
    const isContainer = job.target.type === 'container'
    const isApi = job.target.type === 'api'
    let badgeClass = 'bg-indigo-lt'
    let typeName = 'Web Target'
    let iconName = 'world'

    if (isContainer) {
      badgeClass = 'bg-teal-lt'
      typeName = 'Container Image'
      iconName = 'box'
    } else if (isApi) {
      badgeClass = 'bg-cyan-lt'
      typeName = 'REST API'
      iconName = 'api'
    }

    return {
      type: typeName,
      label: job.target.name || job.target.base_url || job.target.hostname || 'Target',
      badgeClass,
      icon: iconName
    }
  }

  return {
    type: 'Asset',
    label: '-',
    badgeClass: 'bg-secondary-lt',
    icon: 'cube'
  }
}

function shouldShowRequester(job: ScanRequest): boolean {
  if (!job.creator_name) return false
  if (job.creator_is_admin === true) return false
  if (job.creator_role && ['super_admin', 'security_admin'].includes(job.creator_role)) return false
  const name = (job.creator_name || '').toLowerCase()
  if (name.includes('admin') || name.includes('administrator')) {
    return false
  }
  return true
}

function getEngineRunStatusClass(status: string): string {
  switch (status) {
    case 'completed': return 'bg-success-lt text-success'
    case 'running': return 'bg-primary text-white animate-pulse'
    case 'failed': return 'bg-danger-lt text-danger'
    case 'denied': return 'bg-danger-lt text-danger'
    case 'skipped': return 'bg-secondary-lt text-secondary'
    case 'cancelled': return 'bg-secondary-lt text-secondary'
    case 'queued': return 'bg-secondary-lt text-secondary'
    default: return 'bg-secondary-lt text-secondary'
  }
}

function parsePlannedEngines(job: ScanRequest): Array<{ engine_key: string, status: string }> {
  const list: Array<{ engine_key: string, status: string }> = []
  const added = new Set<string>()

  const addEngine = (key: string, status: string = 'queued') => {
    const cleanKey = (key || '').trim().toLowerCase()
    if (cleanKey === 'tameng_ai' || cleanKey === 'tamengai') return
    if (cleanKey && !added.has(cleanKey)) {
      added.add(cleanKey)
      list.push({ engine_key: cleanKey, status })
    }
  }

  // 1. Parse engine_plan (can be JSON array or JSON string)
  let plan: any = job.engine_plan
  if (typeof plan === 'string' && plan.trim()) {
    try { plan = JSON.parse(plan) } catch (e) {}
  }
  if (Array.isArray(plan) && plan.length > 0) {
    plan.forEach((item: any) => {
      const k = item?.engine_key || item?.key || (typeof item === 'string' ? item : '')
      const s = item?.status || 'queued'
      addEngine(k, s)
    })
  }

  // 2. Merge all engines defined in scan_profile.engine_keys
  const profileObj = job.scan_profile || (job as any).scanProfile
  if (profileObj) {
    let profKeys: any = profileObj.engine_keys || profileObj.engines
    if (typeof profKeys === 'string' && profKeys.trim()) {
      try { profKeys = JSON.parse(profKeys) } catch (e) {}
    }
    if (Array.isArray(profKeys) && profKeys.length > 0) {
      profKeys.forEach((k: any) => addEngine(String(k), 'queued'))
    }
  }

  // 3. Fallback based on profile name or target type
  if (list.length === 0) {
    const profName = (profileObj?.name || '').toLowerCase()
    if (job.repository_id || profName.includes('source') || profName.includes('code')) {
      ['semgrep', 'gitleaks', 'trivy', 'osv', 'syft', 'hadolint', 'checkov', 'grype'].forEach(k => addEngine(k, 'queued'))
    } else if (job.target?.type === 'container' || profName.includes('container') || profName.includes('docker')) {
      ['trivy', 'grype', 'hadolint', 'syft'].forEach(k => addEngine(k, 'queued'))
    } else {
      ['zap', 'nuclei', 'testssl', 'nikto'].forEach(k => addEngine(k, 'queued'))
    }
  }

  // 4. Merge any engine that already appeared in scan_runs
  if (job.scan_runs && Array.isArray(job.scan_runs)) {
    job.scan_runs.forEach((r: any) => {
      if (r.engine_key) {
        addEngine(r.engine_key, r.status || 'queued')
      }
    })
  }

  return list
}

function getEngineStatus(job: ScanRequest, engineKey: string, plannedStatus: string = 'queued'): string {
  // Ground truth 1: ScanRun in DB
  if (job.scan_runs && job.scan_runs.length > 0) {
    const run = job.scan_runs.find((r: any) => (r.engine_key || '').toLowerCase() === engineKey)
    if (run && run.status) {
      return run.status
    }
  }

  // Ground truth 2: Whole job status
  if (job.status === 'completed') {
    return 'completed'
  }
  if (job.status === 'cancelled') {
    return 'cancelled'
  }
  if (job.status === 'failed') {
    return 'failed'
  }

  // Ground truth 3: Planned status (e.g. running in plan)
  if (plannedStatus && plannedStatus !== 'queued') {
    return plannedStatus
  }

  // If whole job is queued or running and this engine hasn't started yet:
  return 'queued'
}

function getEngineBadgeClass(status: string): string {
  switch (status) {
    case 'completed':
      return 'bg-success-lt text-success border border-success-subtle font-weight-bold'
    case 'running':
      return 'bg-primary text-white shadow-sm border border-primary animate-pulse'
    case 'failed':
      return 'bg-danger-lt text-danger border border-danger-subtle'
    case 'cancelled':
      return 'bg-secondary-lt text-secondary text-decoration-line-through'
    case 'queued':
    default:
      return 'bg-dark-lt text-light border border-secondary shadow-sm'
  }
}

function getEngineTooltip(engineKey: string, status: string): string {
  switch (status) {
    case 'completed':
      return `Mesin ${engineKey}: Pemindaian Selesai (100%)`
    case 'running':
      return `Mesin ${engineKey}: Sedang Mengeksekusi (Scanning...)`
    case 'failed':
      return `Mesin ${engineKey}: Gagal / Timeout`
    case 'cancelled':
      return `Mesin ${engineKey}: Dibatalkan`
    case 'queued':
    default:
      return `Mesin ${engineKey}: Menunggu Giliran Eksekusi (Antrean)`
  }
}

function getJobEngines(job: ScanRequest): Array<{ engine_key: string, statusClass: string, tooltip: string }> {
  const planned = parsePlannedEngines(job)
  return planned.map(item => {
    const status = getEngineStatus(job, item.engine_key, item.status)
    return {
      engine_key: item.engine_key,
      statusClass: getEngineBadgeClass(status),
      tooltip: getEngineTooltip(item.engine_key, status)
    }
  })
}

function getExpandedEngineRuns(job: ScanRequest): Array<any> {
  const planned = parsePlannedEngines(job)
  return planned.map(item => {
    const run = (job.scan_runs || []).find((r: any) => (r.engine_key || '').toLowerCase() === item.engine_key)
    const status = getEngineStatus(job, item.engine_key, item.status)
    let parsedMetrics: any = {}
    if (run && run.runtime_metrics) {
      if (typeof run.runtime_metrics === 'string') {
        try { parsedMetrics = JSON.parse(run.runtime_metrics) } catch (e) {}
      } else {
        parsedMetrics = run.runtime_metrics
      }
    }
    let parsedSpec: any = {}
    if (run && run.command_spec) {
      if (typeof run.command_spec === 'string') {
        try { parsedSpec = JSON.parse(run.command_spec) } catch (e) {}
      } else {
        parsedSpec = run.command_spec
      }
    }
    return {
      id: run?.id || `planned-${item.engine_key}`,
      engine_key: item.engine_key,
      status: status,
      exit_code: run?.exit_code ?? null,
      runtime_metrics: parsedMetrics,
      failure_reason: run?.failure_reason || null,
      command_spec: parsedSpec,
      container_image: parsedSpec?.container_image || `tameng-engine-${item.engine_key}:latest`
    }
  })
}

function toggleExpandRow(jobId: number) {
  if (expandedJobId.value === jobId) {
    expandedJobId.value = null
  } else {
    expandedJobId.value = jobId
  }
}

function handleRowClick(event: MouseEvent, jobId: number) {
  const target = event.target as HTMLElement
  if (target.closest('button') || target.closest('a') || target.closest('.btn')) {
    return
  }
  const selection = window.getSelection()
  if (selection && selection.toString().trim().length > 0) {
    return
  }
  toggleExpandRow(jobId)
}


// -------------------------------------------------------------
// Rerun Confirmation
// -------------------------------------------------------------
function promptRerun(req: ScanRequest) {
  rerunConfirmRequest.value = req
}

function closeRerunModal(force: boolean = false) {
  if (!force && isRerunningId.value !== null) return
  rerunConfirmRequest.value = null
}

async function confirmAndExecuteRerun() {
  const req = rerunConfirmRequest.value
  if (!req) return

  isRerunningId.value = req.id
  try {
    const res = await apiFetch(`/api/my/scan-requests/${req.id}/rerun`, {
      method: 'POST'
    })
    const newJob = res?.scan_request || res?.scan_job
    showAlert('success', `Pekerjaan #${req.code} berhasil di-rerun menjadi #${newJob?.code || 'baru'}.`)
    rerunConfirmRequest.value = null
    filterStatus.value = 'all'
    await loadMyScanRequests(false)
  } catch (err: any) {
    showAlert('danger', err?.message || 'Gagal menjalankan ulang pemindaian.')
  } finally {
    isRerunningId.value = null
    rerunConfirmRequest.value = null
  }
}

// -------------------------------------------------------------
// Cancel Scan Confirmation & Action
// -------------------------------------------------------------
const isCancellingId = ref<number | null>(null)
const cancelConfirmRequest = ref<ScanRequest | null>(null)

function promptCancel(req: ScanRequest) {
  cancelConfirmRequest.value = req
}

function closeCancelModal(force: boolean = false) {
  if (!force && isCancellingId.value !== null) return
  cancelConfirmRequest.value = null
}

async function confirmAndExecuteCancel() {
  const req = cancelConfirmRequest.value
  if (!req) return

  isCancellingId.value = req.id
  try {
    const res = await apiFetch(`/api/my/scan-requests/${req.id}/cancel`, {
      method: 'POST'
    })
    showAlert('success', `Pemindaian #${req.code} berhasil dihentikan dan dibatalkan.`)
    cancelConfirmRequest.value = null
    await loadMyScanRequests(false)
  } catch (err: any) {
    showAlert('danger', err?.message || 'Gagal membatalkan pemindaian.')
  } finally {
    isCancellingId.value = null
    cancelConfirmRequest.value = null
  }
}

// -------------------------------------------------------------
// Detail & Findings Modal
// -------------------------------------------------------------
const isLoadingFindings = ref(false)
const directScanFindings = ref<Finding[]>([])

async function openDetailModal(req: ScanRequest) {
  selectedRequestForDetail.value = req
  findingsFilter.value = 'all'
  activeAiFindingKey.value = null
  aiRemediationData.value = null
  directScanFindings.value = []

  let report = req.reports?.[0]
  const reportId = report?.id

  // Check if report metadata needs to be parsed or fetched
  let meta: any = report?.metadata
  if (typeof meta === 'string') {
    try {
      meta = JSON.parse(meta)
      if (report) report.metadata = meta
    } catch (e) {}
  }

  if (reportId && (!meta || !meta.content || !meta.content.findings)) {
    isLoadingFindings.value = true
    try {
      const res = await apiFetch(`/api/reports/${reportId}`)
      if (res?.report) {
        let rMeta = res.report.metadata
        if (typeof rMeta === 'string') {
          try { rMeta = JSON.parse(rMeta) } catch (e) {}
          res.report.metadata = rMeta
        }
        if (!req.reports) req.reports = []
        req.reports[0] = res.report
        selectedRequestForDetail.value = { ...req }
      }
    } catch (err) {
      console.error('Gagal memuat detail temuan dari laporan:', err)
    } finally {
      isLoadingFindings.value = false
    }
  }

  // Resilient Fallback: If still no findings or no report, fetch directly from /api/findings?scan_job_id=...
  const findingsInReport = (selectedRequestForDetail.value?.reports?.[0]?.metadata as any)?.content?.findings
  if (!findingsInReport || findingsInReport.length === 0) {
    isLoadingFindings.value = true
    try {
      const fRes = await apiFetch(`/api/findings?scan_job_id=${req.id}`)
      if (fRes?.findings && Array.isArray(fRes.findings) && fRes.findings.length > 0) {
        directScanFindings.value = fRes.findings
      }
    } catch (err) {
      console.error('Gagal memuat temuan langsung dari API:', err)
    } finally {
      isLoadingFindings.value = false
    }
  }
}

function closeDetailModal() {
  selectedRequestForDetail.value = null
  activeAiFindingKey.value = null
  aiRemediationData.value = null
  directScanFindings.value = []
  isLoadingFindings.value = false
}

const currentReport = computed(() => {
  return selectedRequestForDetail.value?.reports?.[0] || null
})

const allFindings = computed<Finding[]>(() => {
  if (directScanFindings.value && directScanFindings.value.length > 0) {
    return directScanFindings.value
  }
  let meta: any = currentReport.value?.metadata
  if (typeof meta === 'string') {
    try { meta = JSON.parse(meta) } catch (e) {}
  }
  return meta?.content?.findings || []
})

const riskSummary = computed(() => {
  if (directScanFindings.value && directScanFindings.value.length > 0) {
    const list = directScanFindings.value
    return {
      critical: list.filter(f => (f.severity || '').toLowerCase() === 'critical').length,
      high: list.filter(f => (f.severity || '').toLowerCase() === 'high').length,
      medium: list.filter(f => (f.severity || '').toLowerCase() === 'medium').length,
      low: list.filter(f => (f.severity || '').toLowerCase() === 'low').length,
      info: list.filter(f => ['informational', 'info'].includes((f.severity || '').toLowerCase())).length,
      total: list.length
    }
  }
  let meta: any = currentReport.value?.metadata
  if (typeof meta === 'string') {
    try { meta = JSON.parse(meta) } catch (e) {}
  }
  return meta?.content?.risk_summary || meta?.risk_summary || {
    critical: 0,
    high: 0,
    medium: 0,
    low: 0,
    info: 0,
    total: 0
  }
})

const filteredFindings = computed(() => {
  if (findingsFilter.value === 'all') return allFindings.value
  return allFindings.value.filter(f => f.severity === findingsFilter.value)
})

function getFindingKey(finding: Finding, index: number): string {
  return finding.code || (finding.id ? `fnd-id-${finding.id}` : '') || `${finding.rule_id || 'fnd'}-${finding.location?.file_path || ''}-${finding.location?.line_start || index}`
}

function getFindingSeverityBadgeClass(severity?: string): string {
  switch (severity?.toLowerCase()) {
    case 'critical': return 'bg-danger text-danger-fg'
    case 'high': return 'bg-orange text-orange-fg'
    case 'medium': return 'bg-warning text-warning-fg'
    case 'low': return 'bg-azure text-azure-fg'
    case 'info': return 'bg-secondary text-secondary-fg'
    default: return 'bg-secondary text-secondary-fg'
  }
}

function getFindingBorderClass(severity?: string): string {
  switch (severity?.toLowerCase()) {
    case 'critical': return 'border-danger'
    case 'high': return 'border-warning'
    case 'medium': return 'border-warning'
    case 'low': return 'border-azure'
    default: return 'border-secondary'
  }
}

function getFindingVerificationStatus(finding: any): string {
  if (finding?.verification_status) {
    return String(finding.verification_status).toLowerCase()
  }
  if (finding?.metadata?.verification_status) {
    return String(finding.metadata.verification_status).toLowerCase()
  }
  if (typeof finding?.normalization_metadata === 'string') {
    try {
      const parsed = JSON.parse(finding.normalization_metadata)
      if (parsed.verification_status) return String(parsed.verification_status).toLowerCase()
    } catch (e) {}
  }
  return 'confirmed'
}

function generateSmartAiRemediation(finding: Finding): AiRemediationResult {
  const rule = (finding.rule_id || '').toLowerCase()
  const title = (finding.title || '').toLowerCase()

  if (rule.includes('integrity') || title.includes('integrity')) {
    return {
      category: 'Subresource Integrity (SRI)',
      summary: 'Tag skrip atau stylesheet memuat pustaka dari server CDN pihak ketiga tanpa atribut "integrity". Tanpa atribut ini, browser tidak dapat memverifikasi integritas file jika server CDN disusupi atau data diubah saat transmisi, berpotensi membuka celah Cross-Site Scripting (XSS).',
      attack_vector: 'Penyusupan skrip berbahaya via CDN yang terkompromi atau serangan Man-in-the-Middle (MitM).',
      business_impact: 'Eksekusi JavaScript tanpa izin pada browser pengunjung, pencurian cookie/token sesi, dan defacement.',
      mitigation_checklist: [
        'Hitung cryptographic digest hash (sha384 atau sha512) dari berkas yang diunduh dari CDN.',
        'Tambahkan atribut integrity="sha384-..." dan crossorigin="anonymous" pada tag <script> atau <link>.',
        'Alternatif terbaik: Unduh pustaka ke repositori lokal (self-hosted) untuk menghilangkan ketergantungan eksternal.'
      ],
      code_diff: '<!-- SEBELUM: -->\n<script src="https://cdn.example.com/library.js"><' + '/script>\n\n<!-- SESUDAH (Aman dengan SRI): -->\n<script src="https://cdn.example.com/library.js"\n        integrity="sha384-oqVuAfXRKap7fdgcCY5uykM6+R9GqQ8K/uxy9rx7HNQlGYl1kPzQho1wx4JwY8wC"\n        crossorigin="anonymous"><' + '/script>'
    }
  }

  if (rule.includes('xss') || title.includes('xss') || title.includes('cross-site')) {
    return {
      category: 'Cross-Site Scripting (XSS)',
      summary: 'Ditemukan input pengguna atau variabel dinamis yang dimasukkan ke dalam DOM/HTML tanpa sanitasi atau contextual encoding.',
      attack_vector: 'Penyisipan payload JavaScript berbahaya via parameter URL, formulir input, atau payload API.',
      business_impact: 'Pembajakan sesi pengguna (session hijacking), pencurian token autentikasi, pengalihan ke situs phishing.',
      mitigation_checklist: [
        'Gunakan context-aware output encoding (HTML, JavaScript, CSS, URL encoding).',
        'Terapkan Content Security Policy (CSP) ketat pada HTTP header server.',
        'Gunakan pustaka sanitasi HTML terpercaya seperti DOMPurify sebelum merender HTML dinamis.'
      ],
      code_diff: `// Gunakan sanitasi sebelum memasukkan konten ke DOM:\nimport DOMPurify from 'dompurify';\nelement.innerHTML = DOMPurify.sanitize(userInput);\n\n// Atau gunakan textContent secara langsung (aman dari injeksi):\nelement.textContent = userInput;`
    }
  }

  if (rule.includes('secret') || rule.includes('token') || rule.includes('key') || rule.includes('password') || rule.includes('credential')) {
    return {
      category: 'Hardcoded Secrets & Credentials',
      summary: 'Kunci rahasia (API key, private token, atau kredensial) terdeteksi tersimpan secara eksplisit dalam kode sumber repositori.',
      attack_vector: 'Ekstraksi kunci rahasia dari repositori publik atau commit history git oleh pihak tak berwenang.',
      business_impact: 'Akses tanpa izin ke infrastruktur backend, basis data produksi, atau layanan cloud pihak ketiga.',
      mitigation_checklist: [
        'Segera cabut (revoke) dan rotasikan kunci API atau kredensial yang bocor.',
        'Pindahkan kredensial ke berkas environment (.env) atau secret manager.',
        'Pastikan file konfigurasi lokal terdaftar dalam berkas .gitignore.'
      ],
      code_diff: `// SEBELUM (Hardcoded):\nconst API_KEY = "sk_live_9384729487293847";\n\n// SESUDAH (Environment Variable):\nconst API_KEY = process.env.API_SECRET_KEY;`
    }
  }

  return {
    category: finding.rule_id || 'Security Finding Guidance',
    summary: finding.title || 'Kerentanan terdeteksi pada baris kode terkait.',
    attack_vector: 'Manipulasi parameter input atau eksploitasi konfigurasi komponen target.',
    business_impact: 'Potensi gangguan integritas data, ketersediaan layanan, atau akses tidak sah.',
    mitigation_checklist: [
      'Terapkan validasi input ketat dan sanitasi pada parameter terkait.',
      'Perbarui dependensi dan library terkait ke versi stabil terbaru.',
      'Terapkan prinsip least privilege pada kontrol akses sistem.'
    ],
    code_diff: finding.location?.file_path
      ? `// Tinjau berkas: ${finding.location.file_path}${finding.location.line_start ? ` (Baris ${finding.location.line_start})` : ''}\n// Terapkan penanganan kesalahan yang aman dan validasi parameter masukan.`
      : undefined
  }
}

async function toggleAiRemediation(finding: Finding, index: number) {
  const key = getFindingKey(finding, index)
  if (activeAiFindingKey.value === key) {
    activeAiFindingKey.value = null
    aiRemediationData.value = null
    return
  }

  activeAiFindingKey.value = key
  aiRemediationData.value = null
  isLoadingAiRemediation.value = true

  try {
    const findingIdOrCode = finding.id || finding.code
    let fetchedData: any = null

    if (findingIdOrCode) {
      try {
        const res = await apiFetch(`/api/findings/${findingIdOrCode}/ai-remediation`)
        if (res?.remediation) {
          fetchedData = res.remediation
        }
      } catch (e) {
        console.warn('Backend AI remediation endpoint unavailable, using smart generator:', e)
      }
    }

    if (fetchedData && typeof fetchedData === 'object') {
      aiRemediationData.value = {
        summary: fetchedData.summary,
        category: fetchedData.category,
        cause: fetchedData.cause,
        attack_vector: fetchedData.attack_vector,
        business_impact: fetchedData.business_impact,
        code_diff: typeof fetchedData.code_diff === 'string' ? fetchedData.code_diff : (fetchedData.code_diff?.secure_code ? `--- KONDISI RENTAN:\n${fetchedData.code_diff.vulnerable_code || ''}\n\n+++ SOLUSI PERBAIKAN:\n${fetchedData.code_diff.secure_code}` : ''),
        vulnerable_code: fetchedData.vulnerable_code || fetchedData.code_diff?.vulnerable_code,
        secure_code: fetchedData.secure_code || fetchedData.code_diff?.secure_code,
        mitigation_checklist: Array.isArray(fetchedData.mitigation_checklist) ? fetchedData.mitigation_checklist : [],
        verification_command: fetchedData.verification_command,
        ai_model: fetchedData.ai_model || 'TAMENG Cyber AI Copilot',
        ai_badge: fetchedData.ai_badge || 'tameng-ai',
        is_live_llm: !!fetchedData.is_live_llm,
        cwe: fetchedData.compliance?.cwe || finding.cwe,
        owasp: fetchedData.compliance?.owasp || finding.owasp,
        cvss_score: fetchedData.compliance?.cvss_score ?? finding.cvss,
        disclaimer: fetchedData.disclaimer,
        verification_status: fetchedData.verification_status || (finding as any).verification_status || 'confirmed',
        verifier_rationale: fetchedData.verifier_rationale || (finding as any).verifier_rationale || '',
        dual_agent_consensus: !!fetchedData.dual_agent_consensus,
        raw_text: typeof fetchedData === 'string' ? fetchedData : undefined
      }
    } else if (typeof fetchedData === 'string') {
      aiRemediationData.value = {
        summary: fetchedData,
        raw_text: fetchedData,
        ai_model: 'TAMENG Cyber Advisory Engine'
      }
    } else {
      aiRemediationData.value = generateSmartAiRemediation(finding)
    }
  } catch {
    aiRemediationData.value = generateSmartAiRemediation(finding)
  } finally {
    isLoadingAiRemediation.value = false
  }
}

// -------------------------------------------------------------
// TAMENG NeuroLink Continuous Learning State & Feedback
// -------------------------------------------------------------
const neurolinkFeedbackState = ref<{
  submittedFindingKey: string | null;
  rating: string | null;
  showCustomPatch: boolean;
  customPatchInput: string;
  isSubmitting: boolean;
  message: string | null;
}>({
  submittedFindingKey: null,
  rating: null,
  showCustomPatch: false,
  customPatchInput: '',
  isSubmitting: false,
  message: null
})

async function submitNeurolinkFeedback(finding: Finding, rating: 'helpful' | 'needs_improvement' | 'false_positive', customPatch?: string) {
  neurolinkFeedbackState.value.isSubmitting = true
  const findingId = finding.id
  if (!findingId) return

  try {
    const res = await apiFetch('/api/neurolink/feedback', {
      method: 'POST',
      body: JSON.stringify({
        finding_id: findingId,
        rating,
        notes: rating === 'helpful' ? 'Diverifikasi akurat oleh developer' : (rating === 'false_positive' ? 'Ditandai false positive oleh tim' : 'Perlu penyesuaian'),
        custom_patch: customPatch || ''
      })
    })

    neurolinkFeedbackState.value.submittedFindingKey = getFindingKey(finding, 0)
    neurolinkFeedbackState.value.rating = rating
    neurolinkFeedbackState.value.showCustomPatch = false
    neurolinkFeedbackState.value.message = res?.message || 'NeuroLink telah menyerap feedback Anda ke dalam memori sinaptik!'
    setTimeout(() => {
      if (neurolinkFeedbackState.value.message) {
        neurolinkFeedbackState.value.message = null
      }
    }, 4500)
  } catch (err: any) {
    console.error('Gagal mengirim feedback NeuroLink:', err)
  } finally {
    neurolinkFeedbackState.value.isSubmitting = false
  }
}

function exportFindingsCsv() {
  const findings = allFindings.value
  if (!findings || findings.length === 0) {
    showAlert('info', 'Tidak ada temuan celah keamanan untuk diekspor.')
    return
  }

  const headers = ['Kode Temuan', 'Tingkat Keparahan', 'Judul Kerentanan', 'Mesin Pemindai', 'Lokasi File / Endpoint', 'CWE', 'OWASP']
  const rows = findings.map(f => [
    `"${f.code || '-'}"`,
    `"${(f.severity || 'low').toUpperCase()}"`,
    `"${(f.title || '').replace(/"/g, '""')}"`,
    `"${(f.engine_key === 'tameng_ai' || f.engine_key === 'tamengai') ? 'trivy' : (f.engine_key || '-')}"`,
    `"${(f.location?.file_path || f.location?.endpoint || '-').replace(/"/g, '""')}"`,
    `"${f.cwe || '-'}"`,
    `"${f.owasp || '-'}"`
  ])

  const csvContent = [headers.join(','), ...rows.map(r => r.join(','))].join('\r\n')
  const blob = new Blob(['\uFEFF' + csvContent], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.setAttribute('href', url)
  link.setAttribute('download', `tameng-scan-${selectedRequestForDetail.value?.code || 'report'}.csv`)
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
  showAlert('success', 'Laporan temuan berhasil diunduh dalam format CSV.')
}

// Download PDF Report
const isDownloadingPdf = ref(false)

async function downloadReportPdfFile() {
  if (isDownloadingPdf.value) return
  const reportId = currentReport.value?.id
  if (!reportId) {
    showAlert('info', 'Laporan PDF belum tersedia untuk pekerjaan pemindaian ini.')
    return
  }

  isDownloadingPdf.value = true
  showAlert('info', 'Sedang mengompilasi dan mengunduh file PDF laporan...')

  try {
    const res = await fetch(`/api/reports/${reportId}/download-pdf`, {
      headers: { Accept: 'application/pdf' },
      credentials: 'include'
    })
    if (!res.ok) {
      let errMsg = 'Gagal mengunduh file PDF laporan.'
      try {
        const errJson = await res.json()
        if (errJson?.message) errMsg = errJson.message
      } catch {}
      throw new Error(errMsg)
    }
    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `tameng-laporan-keamanan-${selectedRequestForDetail.value?.code || reportId}.pdf`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)
    showAlert('success', 'Laporan PDF berhasil diunduh.')
  } catch (err: any) {
    showAlert('danger', err?.message || 'Gagal mengunduh laporan PDF.')
  } finally {
    isDownloadingPdf.value = false
  }
}

// -------------------------------------------------------------
// Lifecycle Hooks
// -------------------------------------------------------------
onMounted(async () => {
  await Promise.all([
    loadMyScanRequests(true),
    loadMyRepositories()
  ])

  applyQueryParams()

  // 1-second ticker for running durations
  secondTickerTimer = setInterval(() => {
    nowTimestamp.value = Date.now()
  }, 1000)

  // Auto-refresh every 6 seconds
  autoRefreshTimer = setInterval(() => {
    if (autoRefreshEnabled.value && activeTab.value === 'my_scans') {
      loadMyScanRequests(false)
    }
  }, 6000)
})

watch(() => route.query, () => {
  applyQueryParams()
})

onUnmounted(() => {
  if (secondTickerTimer) clearInterval(secondTickerTimer)
  if (autoRefreshTimer) clearInterval(autoRefreshTimer)
})
</script>

<template>
  <div class="page-body mt-0">
    <div class="container-fluid">
      <!-- Floating Toast Notification -->
      <transition name="toast-slide">
        <div
          v-if="alertMessage"
          class="toast-container position-fixed end-0 p-3"
          style="top: 72px; z-index: 1070; max-width: 480px;"
        >
          <div
            class="alert alert-dismissible shadow-lg border-0 d-flex align-items-start gap-2 mb-0 py-3"
            :class="`alert-${alertMessage.type}`"
            role="alert"
            style="backdrop-filter: blur(8px); box-shadow: 0 10px 25px rgba(0, 0, 0, 0.4) !important;"
          >
            <div class="alert-icon pt-0">
              <svg
                v-if="alertMessage.type === 'success'"
                xmlns="http://www.w3.org/2000/svg"
                class="icon text-success"
                width="24"
                height="24"
                viewBox="0 0 24 24"
                stroke-width="2"
                stroke="currentColor"
                fill="none"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                <path d="M5 12l5 5l10 -10" />
              </svg>
              <svg
                v-else-if="alertMessage.type === 'danger'"
                xmlns="http://www.w3.org/2000/svg"
                class="icon text-danger"
                width="24"
                height="24"
                viewBox="0 0 24 24"
                stroke-width="2"
                stroke="currentColor"
                fill="none"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                <path d="M12 9v4" />
                <path d="M10.363 3.591l-8.106 13.534a1.914 1.914 0 0 0 1.636 2.871h16.214a1.914 1.914 0 0 0 1.636 -2.87l-8.106 -13.536a1.914 1.914 0 0 0 -3.274 0" />
                <path d="M12 16h.01" />
              </svg>
              <svg
                v-else
                xmlns="http://www.w3.org/2000/svg"
                class="icon text-info"
                width="24"
                height="24"
                viewBox="0 0 24 24"
                stroke-width="2"
                stroke="currentColor"
                fill="none"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                <path d="M12 9h.01" />
                <path d="M11 12h1v4h1" />
                <path d="M12 3c7.2 0 9 1.8 9 9s-1.8 9 -9 9s-9 -1.8 -9 -9s1.8 -9 9 -9z" />
              </svg>
            </div>
            <div class="flex-fill">
              <div class="text-secondary small">{{ alertMessage.text }}</div>
            </div>
            <button
              type="button"
              class="btn-close ms-auto"
              aria-label="Close"
              @click="alertMessage = null"
            ></button>
          </div>
        </div>
      </transition>

      <!-- Page Header -->
      <div class="page-header d-print-none mb-3">
        <div class="row g-2 align-items-center">
          <div class="col">
            <div class="page-pretitle text-secondary">
              Layanan Keamanan &middot; Pengajuan Audit &amp; Assessment
            </div>
            <h2 class="page-title d-flex align-items-center gap-2">
              <svg xmlns="http://www.w3.org/2000/svg" class="icon text-primary" width="28" height="28" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round">
                <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                <path d="M4 7v-1a2 2 0 0 1 2 -2h2" />
                <path d="M4 17v1a2 2 0 0 0 2 2h2" />
                <path d="M16 4h2a2 2 0 0 1 2 2v1" />
                <path d="M16 20h2a2 2 0 0 0 2 -2v-1" />
                <path d="M5 12l14 0" />
              </svg>
              <span>{{ (isAdmin || isSecurityAnalyst) ? 'Pemindaian Keamanan Mandiri' : 'Pengajuan Pemindaian Keamanan' }}</span>
            </h2>
            <div class="text-secondary small mt-1">
              <template v-if="isAdmin || isSecurityAnalyst">
                Pusat pengujian dan manajemen pemindaian keamanan aset digital. Sebagai Administrator SOC, pemindaian Anda dieksekusi langsung dan Anda dapat menyetujui permohonan dari developer.
              </template>
              <template v-else>
                Pengajuan pemindaian keamanan memerlukan persetujuan Administrator Keamanan (SOC) sebelum antrean pemindaian dijalankan.
              </template>
            </div>
          </div>

          
        </div>
      </div>

      <!-- Tabler Interactive Navigation Tabs (Pills) -->
      <div class="card mb-3 border-0 shadow-sm">
        <div class="card-body p-2">
          <ul class="nav nav-pills nav-fill gap-2" role="tablist">
            <li class="nav-item" role="presentation">
              <button
                type="button"
                class="nav-link py-2 px-3 fw-medium d-flex align-items-center justify-content-center gap-2"
                :class="{ active: activeTab === 'new_scan' }"
                @click="activeTab = 'new_scan'"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="icon" width="20" height="20" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round">
                  <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                  <path d="M12 5l0 14" />
                  <path d="M5 12l14 0" />
                </svg>
                <span>Form Pengajuan Scan</span>
              </button>
            </li>
            <li class="nav-item" role="presentation">
              <button
                type="button"
                class="nav-link py-2 px-3 fw-medium d-flex align-items-center justify-content-center gap-2"
                :class="{ active: activeTab === 'my_scans' }"
                @click="activeTab = 'my_scans'"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="icon" width="20" height="20" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round">
                  <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                  <path d="M9 5h-2a2 2 0 0 0 -2 2v12a2 2 0 0 0 2 2h10a2 2 0 0 0 2 -2v-12a2 2 0 0 0 -2 -2h-2" />
                  <path d="M9 3m0 2a2 2 0 0 1 2 -2h2a2 2 0 0 1 2 2v0a2 2 0 0 1 -2 2h-2a2 2 0 0 1 -2 -2z" />
                  <path d="M9 14l2 2l4 -4" />
                </svg>
                <span>Riwayat Pengajuan Scan</span>
                <span class="badge ms-1" :class="activeTab === 'my_scans' ? 'bg-primary-lt' : 'bg-secondary-lt'">
                  <span v-if="isLoadingRequests && scanRequests.length === 0" class="spinner-border spinner-border-sm" style="width: 0.65rem; height: 0.65rem;" role="status"></span>
                  <span v-else>{{ scanRequests.length }}</span>
                </span>
              </button>
            </li>
          </ul>
        </div>
      </div>

      <!-- ========================================================= -->
      <!-- TAB 1: FORM BUAT PEMINDAIAN BARU                          -->
      <!-- ========================================================= -->
      <div v-if="activeTab === 'new_scan'" class="animate-fade-in">
        <!-- Banner Kebijakan Masa Berlaku: Admin vs Pengguna Biasa -->
        <div v-if="isAdmin || isSecurityAnalyst" class="alert alert-success d-flex align-items-start gap-3 py-3 px-3 mb-4 border-0 bg-success-lt rounded-3 shadow-sm">
          <svg xmlns="http://www.w3.org/2000/svg" class="icon text-success mt-1 flex-shrink-0" width="24" height="24" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 3a12 12 0 0 0 8.5 3a12 12 0 0 1 -8.5 15a12 12 0 0 1 -8.5 -15a12 12 0 0 0 8.5 -3" /><path d="M12 11m-1 0a1 1 0 1 0 2 0a1 1 0 1 0 -2 0" /><path d="M12 12l0 2.5" /></svg>
          <div>
            <div class="fw-bold fs-3 text-success">Mode Administrator SOC: Otorisasi Permanen (Tanpa Masa Berlaku)</div>
            <div class="small text-secondary mt-1">
              Sebagai Administrator SOC, pemindaian Anda dieksekusi langsung dan otorisasi pemindaian bersifat <strong>permanen tanpa batas masa berlaku (unlimited)</strong>. Anda bebas dari siklus kedaluwarsa 7 hari dan dapat melakukan pemindaian atau pengulangan (rerun) kapan saja tanpa kendala penolakan window.
            </div>
          </div>
        </div>
        <div v-else class="alert alert-info d-flex align-items-start gap-3 py-3 px-3 mb-4 border-0 bg-info-lt rounded-3 shadow-sm">
          <svg xmlns="http://www.w3.org/2000/svg" class="icon text-info mt-1 flex-shrink-0" width="24" height="24" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 9h.01" /><path d="M11 12h1v4h1" /><path d="M12 3c7.2 0 9 1.8 9 9s-1.8 9 -9 9s-9 -1.8 -9 -9s1.8 -9 9 -9z" /></svg>
          <div>
            <div class="fw-bold fs-3 text-info">Ketentuan Masa Berlaku Otorisasi (7 Hari) untuk Pengguna:</div>
            <div class="small text-secondary mt-1">
              Setiap permohonan scan yang diajukan oleh pengguna biasa wajib diverifikasi terlebih dahulu oleh Administrator SOC. Setelah disetujui, izin otorisasi memiliki <strong>masa berlaku selama 7 hari kalender</strong> sesuai regulasi kepatuhan Rules of Engagement (RoE). Jika masa berlaku 7 hari habis, pemindaian ulang (rerun) memerlukan pengajuan baru atau persetujuan ulang dari Admin.
            </div>
          </div>
        </div>

        <!-- 1. Asset Type Selector Cards -->
        <div class="row row-deck row-cards mb-4">
          <div class="col-12">
            <label class="form-label fw-bold text-secondary text-uppercase fs-6 mb-2">
              Langkah 1: Pilih Kategori Aset Target
            </label>
          </div>
          <div
            v-for="asset in assetTypes"
            :key="asset.key"
            class="col-12 col-sm-6 col-lg"
          >
            <div
              class="card cursor-pointer asset-select-card h-100 transition-all border"
              :class="{
                'border-primary shadow-sm bg-primary-subtle': form.scan_type === asset.key,
                'border-dashed': form.scan_type !== asset.key
              }"
              @click="selectAssetType(asset.key)"
            >
              <div class="card-body p-3 d-flex flex-column">
                <div class="d-flex align-items-center justify-content-between mb-2">
                  <span class="avatar avatar-md rounded" :class="form.scan_type === asset.key ? 'bg-primary text-white' : 'bg-body text-secondary border'">
                    <!-- Dynamic Icons -->
                    <svg v-if="asset.icon === 'git-branch'" xmlns="http://www.w3.org/2000/svg" class="icon" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none" /><path d="M5 18a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /><path d="M5 6a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /><path d="M15 6a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /><path d="M7 8l0 8" /><path d="M9 18h6a2 2 0 0 0 2 -2v-5" /><path d="M14 14l3 -3l3 3" /></svg>
                    <svg v-else-if="asset.icon === 'world'" xmlns="http://www.w3.org/2000/svg" class="icon" width="24" height="24" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M3 12a9 9 0 1 0 18 0a9 9 0 0 0 -18 0" /><path d="M3.6 9h16.8" /><path d="M3.6 15h16.8" /><path d="M11.5 3a17 17 0 0 0 0 18" /><path d="M12.5 3a17 17 0 0 1 0 18" /></svg>
                    <svg v-else-if="asset.icon === 'api'" xmlns="http://www.w3.org/2000/svg" class="icon" width="24" height="24" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 15h-6.5a2.5 2.5 0 1 1 0 -5h.5" /><path d="M15 12v6.5a2.5 2.5 0 1 1 -5 0v-.5" /><path d="M12 9h6.5a2.5 2.5 0 1 1 0 5h-.5" /><path d="M9 12v-6.5a2.5 2.5 0 0 1 5 0v.5" /></svg>
                    <svg v-else-if="asset.icon === 'box'" xmlns="http://www.w3.org/2000/svg" class="icon" width="24" height="24" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 3l8 4.5l0 9l-8 4.5l-8 -4.5l0 -9l8 -4.5" /><path d="M12 12l8 -4.5" /><path d="M12 12l0 9" /><path d="M12 12l-8 -4.5" /></svg>
                    <svg v-else xmlns="http://www.w3.org/2000/svg" class="icon" width="24" height="24" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M6 5a2 2 0 0 1 2 -2h8a2 2 0 0 1 2 2v14a2 2 0 0 1 -2 2h-8a2 2 0 0 1 -2 -2v-14z" /><path d="M11 4h2" /><path d="M12 17v.01" /></svg>
                  </span>
                  <span class="badge" :class="asset.badgeClass">
                    {{ asset.badge }}
                  </span>
                </div>
                <h4 class="card-title mb-1 fs-4 fw-bold">
                  {{ asset.title }}
                </h4>
                <div class="text-secondary small mb-3 flex-fill lh-sm">
                  {{ asset.desc }}
                </div>
                <div class="d-flex flex-wrap gap-1 mt-auto">
                  <span
                    v-for="eng in asset.engines"
                    :key="eng"
                    class="badge bg-secondary-lt font-monospace px-1 py-0 text-uppercase fs-6"
                  >
                    {{ eng }}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 2. Target Configuration Form -->
        <div class="card shadow-sm border mb-4">
          <div class="card-header bg-transparent py-3">
            <h3 class="card-title d-flex align-items-center gap-2 mb-0">
              <span class="badge bg-primary text-white rounded-circle p-2">2</span>
              <span>Konfigurasi &amp; Parameter {{ currentAssetConfig.title }}</span>
            </h3>
          </div>
          <div class="card-body">
            <form @submit.prevent="submitScanRequest">
              <!-- Auto-Filled Banner Alert -->
              <div
                v-if="autoFilledBanner"
                class="alert alert-success d-flex align-items-center justify-content-between py-2 px-3 mb-3 border-0 bg-success-lt rounded-2 shadow-sm"
              >
                <div class="d-flex align-items-center gap-2">
                  <svg xmlns="http://www.w3.org/2000/svg" class="icon text-success" width="20" height="20" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M5 12l5 5l10 -10" /></svg>
                  <span class="small fw-semibold">{{ autoFilledBanner }}</span>
                </div>
                <button type="button" class="btn-close" @click="autoFilledBanner = null" aria-label="Close"></button>
              </div>

              <!-- Quick Predefined Repositories Selection -->
              <div
                v-if="form.scan_type === 'repository' && myRepositories.length > 0"
                class="mb-3 p-3 bg-body rounded border"
              >
                <div class="d-flex align-items-center justify-content-between mb-2">
                  <span class="small fw-bold text-secondary text-uppercase ls-1">
                    Pilih Cepat dari Repositori Saya:
                  </span>
                  <span class="text-muted small">{{ myRepositories.length }} repositori terdaftar</span>
                </div>
                <div class="d-flex flex-wrap gap-2">
                  <button
                    v-for="repo in myRepositories"
                    :key="repo.id"
                    type="button"
                    class="btn btn-sm d-inline-flex align-items-center gap-1 transition-all"
                    :class="form.asset_url === repo.url ? 'btn-primary shadow-sm' : 'btn-outline-secondary'"
                    @click="selectPredefinedRepo(repo)"
                  >
                    <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M5 18a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /><path d="M5 6a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /><path d="M15 6a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /><path d="M7 8l0 8" /><path d="M9 18h6a2 2 0 0 0 2 -2v-5" /><path d="M14 14l3 -3l3 3" /></svg>
                    <span>{{ repo.name }}</span>
                    <span class="badge bg-secondary-lt ms-1">{{ repo.project?.name || 'Proyek' }}</span>
                  </button>
                </div>
              </div>
              <!-- Mobile Binary Dropzone -->
              <div v-if="form.scan_type === 'mobile'" class="mb-3">
                <label class="form-label required fw-medium">
                  Berkas Binary Aplikasi Mobile (.apk, .ipa, .aab, .zip)
                </label>
                <div
                  class="dropzone-box text-center p-4 rounded border-2 border-dashed transition-all"
                  :class="{
                    'border-primary bg-primary-subtle': isDragging,
                    'border-secondary bg-body': !isDragging && !mobileFile,
                    'border-success bg-success-subtle': mobileFile
                  }"
                  @dragover.prevent="isDragging = true"
                  @dragleave.prevent="isDragging = false"
                  @drop.prevent="handleFileDrop"
                >
                  <input
                    ref="fileInputRef"
                    type="file"
                    class="d-none"
                    accept=".apk,.ipa,.aab,.zip"
                    @change="handleFileInput"
                  />

                  <div v-if="!mobileFile">
                    <div class="avatar avatar-lg bg-primary-lt rounded-circle mx-auto mb-2">
                      <svg xmlns="http://www.w3.org/2000/svg" class="icon" width="28" height="28" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2 -2v-2" /><path d="M7 9l5 -5l5 5" /><path d="M12 4l0 12" /></svg>
                    </div>
                    <div class="fw-bold mb-1">Tarik &amp; letakkan berkas binary mobile di sini</div>
                    <div class="text-secondary small mb-3">Mendukung format .apk, .ipa, .aab, dan .zip (Maksimal 200MB)</div>
                    <button
                      type="button"
                      class="btn btn-primary btn-sm"
                      @click="fileInputRef?.click()"
                    >
                      Pilih Berkas dari Komputer
                    </button>
                  </div>

                  <div v-else class="d-flex align-items-center justify-content-between p-2">
                    <div class="d-flex align-items-center gap-3 text-start">
                      <div class="avatar bg-success text-white rounded">
                        <svg xmlns="http://www.w3.org/2000/svg" class="icon" width="24" height="24" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M6 5a2 2 0 0 1 2 -2h8a2 2 0 0 1 2 2v14a2 2 0 0 1 -2 2h-8a2 2 0 0 1 -2 -2v-14z" /><path d="M11 4h2" /><path d="M12 17v.01" /></svg>
                      </div>
                      <div>
                        <div class="fw-bold font-monospace">{{ mobileFile.name }}</div>
                        <div class="text-secondary small">
                          Ukuran: {{ (mobileFile.size / (1024 * 1024)).toFixed(2) }} MB
                        </div>
                      </div>
                    </div>
                    <button
                      type="button"
                      class="btn btn-sm btn-danger"
                      @click="removeMobileFile"
                    >
                      Ganti Berkas
                    </button>
                  </div>
                </div>
              </div>

              <!-- URL / Identifier Input for other types -->
              <div v-if="form.scan_type !== 'mobile' || !mobileFile" class="mb-3">
                <label class="form-label required fw-medium">
                  URL / Identitas Target {{ currentAssetConfig.title }}
                </label>
                <div class="input-group">
                  <span class="input-group-text bg-body">
                    <svg v-if="form.scan_type === 'repository'" xmlns="http://www.w3.org/2000/svg" class="icon" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none" /><path d="M5 18a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /><path d="M5 6a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /><path d="M15 6a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" /><path d="M7 8l0 8" /><path d="M9 18h6a2 2 0 0 0 2 -2v-5" /><path d="M14 14l3 -3l3 3" /></svg>
                    <svg v-else-if="form.scan_type === 'api'" xmlns="http://www.w3.org/2000/svg" class="icon" width="20" height="20" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 15h-6.5a2.5 2.5 0 1 1 0 -5h.5" /><path d="M15 12v6.5a2.5 2.5 0 1 1 -5 0v-.5" /><path d="M12 9h6.5a2.5 2.5 0 1 1 0 5h-.5" /><path d="M9 12v-6.5a2.5 2.5 0 0 1 5 0v.5" /></svg>
                    <svg v-else-if="form.scan_type === 'container'" xmlns="http://www.w3.org/2000/svg" class="icon" width="20" height="20" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 3l8 4.5l0 9l-8 4.5l-8 -4.5l0 -9l8 -4.5" /></svg>
                    <svg v-else-if="form.scan_type === 'mobile'" xmlns="http://www.w3.org/2000/svg" class="icon" width="20" height="20" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M6 5a2 2 0 0 1 2 -2h8a2 2 0 0 1 2 2v14a2 2 0 0 1 -2 2h-8a2 2 0 0 1 -2 -2v-14z" /><path d="M11 4h2" /><path d="M12 17v.01" /></svg>
                    <svg v-else xmlns="http://www.w3.org/2000/svg" class="icon" width="20" height="20" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M3 12a9 9 0 1 0 18 0a9 9 0 0 0 -18 0" /><path d="M3.6 9h16.8" /><path d="M3.6 15h16.8" /></svg>
                  </span>
                  <input
                    v-model="form.asset_url"
                    type="text"
                    class="form-control"
                    :placeholder="currentAssetConfig.placeholder"
                    @blur="autoFillProjectName"
                    required
                  />
                </div>
                <div class="form-text text-secondary small">
                  Contoh: <code>{{ currentAssetConfig.placeholder }}</code>
                </div>
              </div>

              <!-- Project Name & Branch -->
              <div class="row g-3 mb-3">
                <div class="col-md-8">
                  <label class="form-label required fw-medium">Nama Proyek / Aplikasi</label>
                  <input
                    v-model="form.project_name"
                    type="text"
                    class="form-control"
                    placeholder="Masukkan nama proyek pemindaian..."
                    required
                  />
                </div>
                <div v-if="form.scan_type === 'repository'" class="col-md-4">
                  <label class="form-label fw-medium">Default Branch</label>
                  <input
                    v-model="form.default_branch"
                    type="text"
                    class="form-control font-monospace"
                    placeholder="main"
                  />
                </div>
              </div>

              <!-- Optional Auth Toggle (Accordion) -->
              <div class="card card-sm border bg-body mb-3">
                <div
                  class="card-header cursor-pointer py-2 d-flex justify-content-between align-items-center"
                  @click="showAuthOptions = !showAuthOptions"
                >
                  <div class="d-flex align-items-center gap-2">
                    <svg xmlns="http://www.w3.org/2000/svg" class="icon text-secondary" width="18" height="18" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M5 13a2 2 0 0 1 2 -2h10a2 2 0 0 1 2 2v6a2 2 0 0 1 -2 2h-10a2 2 0 0 1 -2 -2v-6z" /><path d="M11 16a1 1 0 1 0 2 0a1 1 0 0 0 -2 0" /><path d="M8 11v-4a4 4 0 1 1 8 0v4" /></svg>
                    <span class="fw-medium small">Opsi Autentikasi / Token Kredensial (Opsional)</span>
                  </div>
                  <span class="text-secondary small">
                    {{ showAuthOptions ? 'Sembunyikan' : 'Tampilkan' }}
                  </span>
                </div>
                <div v-if="showAuthOptions" class="card-body p-3">
                  <div class="row g-3">
                    <div class="col-md-4">
                      <label class="form-label small">Tipe Autentikasi Target</label>
                      <select v-model="form.auth_type" class="form-select form-select-sm">
                        <option value="none">Tanpa Autentikasi</option>
                        <option value="header">Bearer Token / Custom Header</option>
                        <option value="cookie">Session Cookie</option>
                        <option value="basic">HTTP Basic Auth</option>
                        <option value="form_login">Form Login Endpoint</option>
                      </select>
                    </div>

                    <!-- Header Inputs -->
                    <template v-if="form.auth_type === 'header'">
                      <div class="col-md-4">
                        <label class="form-label small">Header Name</label>
                        <input v-model="form.auth_header_name" type="text" class="form-control form-control-sm font-monospace" placeholder="Authorization" />
                      </div>
                      <div class="col-md-4">
                        <label class="form-label small">Header Value / Token</label>
                        <input v-model="form.auth_header_value" type="text" class="form-control form-control-sm font-monospace" placeholder="Bearer eyJhbGciOi..." />
                      </div>
                    </template>

                    <!-- Cookie Inputs -->
                    <template v-if="form.auth_type === 'cookie'">
                      <div class="col-md-8">
                        <label class="form-label small">Cookie String</label>
                        <input v-model="form.auth_header_value" type="text" class="form-control form-control-sm font-monospace" placeholder="session_id=abc123xyz; remember_token=..." />
                      </div>
                    </template>

                    <!-- Basic / Form Inputs -->
                    <template v-if="form.auth_type === 'basic' || form.auth_type === 'form_login'">
                      <div class="col-md-4">
                        <label class="form-label small">Username / Email</label>
                        <input v-model="form.auth_username" type="text" class="form-control form-control-sm" placeholder="user@domain.com" />
                      </div>
                      <div class="col-md-4">
                        <label class="form-label small">Password</label>
                        <input v-model="form.auth_password" type="password" class="form-control form-control-sm" placeholder="••••••••" />
                      </div>
                    </template>
                  </div>
                </div>
              </div>

              <!-- Notes / Description -->
              <div class="mb-4">
                <div class="d-flex align-items-center justify-content-between mb-1">
                  <label class="form-label fw-bold mb-0">
                    Deskripsi / Alasan Permohonan Pemindaian
                  </label>
                  <span v-if="form.asset_url" class="badge bg-primary-lt">
                    Target Siap Diajukan
                  </span>
                </div>
                <textarea
                  ref="notesInputRef"
                  v-model="form.notes"
                  class="form-control"
                  rows="3"
                  :placeholder="(isAdmin || isSecurityAnalyst) ? 'Tuliskan deskripsi ringkas tujuan pemindaian atau konteks teknis pengujian...' : 'Tuliskan deskripsi ringkas tujuan pemindaian, perubahan kode/fitur yang baru dilakukan, atau konteks pengujian untuk Admin SOC...'"
                ></textarea>
                <div class="form-text text-secondary small">
                  {{ (isAdmin || isSecurityAnalyst) ? 'Catatan teknis untuk riwayat pemindaian aset ini.' : 'Deskripsi ini akan ditinjau oleh Administrator Keamanan (SOC) saat memverifikasi pengajuan pemindaian Anda.' }}
                </div>
              </div>

              <!-- Persetujuan Admin & Masa Berlaku Notice Banner -->
              <div v-if="!isAdmin && !isSecurityAnalyst" class="alert alert-info d-flex align-items-start gap-3 py-3 px-3 mb-4 border-0 bg-info-lt rounded-3 shadow-sm">
                <svg xmlns="http://www.w3.org/2000/svg" class="icon text-info mt-1 flex-shrink-0" width="22" height="22" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 9h.01" /><path d="M11 12h1v4h1" /><path d="M12 3c7.2 0 9 1.8 9 9s-1.8 9 -9 9s-9 -1.8 -9 -9s1.8 -9 9 -9z" /></svg>
                <div>
                  <div class="fw-bold">Persetujuan Administrator SOC &amp; Masa Berlaku 7 Hari:</div>
                  <div class="small text-secondary">
                    Setiap permohonan pemindaian keamanan akan diverifikasi terlebih dahulu oleh tim Administrator Keamanan (SOC). Setelah disetujui, otorisasi pemindaian aktif selama <strong>7 hari kalender</strong> sesuai regulasi Rules of Engagement (RoE). Jika masa berlaku habis, pemindaian ulang memerlukan permohonan baru.
                  </div>
                </div>
              </div>
              <div v-else class="alert alert-success d-flex align-items-start gap-3 py-3 px-3 mb-4 border-0 bg-success-lt rounded-3 shadow-sm">
                <svg xmlns="http://www.w3.org/2000/svg" class="icon text-success mt-1 flex-shrink-0" width="22" height="22" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M5 12l5 5l10 -10" /></svg>
                <div>
                  <div class="fw-bold">Akses Administrator SOC: Otorisasi Permanen (Tanpa Masa Berlaku)</div>
                  <div class="small text-secondary">
                    Pemindaian Anda dieksekusi secara instan dan otorisasi pemindaian bersifat permanen tanpa batas masa berlaku (unlimited).
                  </div>
                </div>
              </div>

              <!-- Submit Buttons -->
              <div class="d-flex flex-column-reverse flex-sm-row align-items-stretch align-items-sm-center justify-content-sm-between gap-2 pt-3 border-top">
                <button
                  type="button"
                  class="btn btn-secondary w-100 w-sm-auto justify-content-center"
                  @click="resetForm"
                  :disabled="isSubmitting"
                >
                  Atur Ulang Form
                </button>

                <button
                  type="submit"
                  class="btn btn-primary d-flex align-items-center justify-content-center gap-2 w-100 w-sm-auto py-2 shadow-sm"
                  :disabled="isSubmitting"
                >
                  <svg
                    v-if="isSubmitting"
                    xmlns="http://www.w3.org/2000/svg"
                    class="icon animate-spin"
                    width="20"
                    height="20"
                    viewBox="0 0 24 24"
                    stroke-width="2"
                    stroke="currentColor"
                    fill="none"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                  >
                    <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                    <path d="M20 11a8.1 8.1 0 0 0 -15.5 -2m-.5 -4v4h4" />
                    <path d="M4 13a8.1 8.1 0 0 0 15.5 2m.5 4v-4h-4" />
                  </svg>
                  <svg
                    v-else
                    xmlns="http://www.w3.org/2000/svg"
                    class="icon"
                    width="20"
                    height="20"
                    viewBox="0 0 24 24"
                    stroke-width="2"
                    stroke="currentColor"
                    fill="none"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                  >
                    <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                    <path d="M7 4v16l13 -8z" />
                  </svg>
                  <span>{{ isSubmitting ? ((isAdmin || isSecurityAnalyst) ? 'Memulai Pemindaian...' : 'Mengirim Pengajuan...') : ((isAdmin || isSecurityAnalyst) ? 'Jalankan Pemindaian Langsung' : 'Ajukan Pemindaian ke Admin SOC') }}</span>
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>

      <!-- ========================================================= -->
      <!-- TAB 2: RIWAYAT PEMINDAIAN SAYA                            -->
      <!-- ========================================================= -->
      <div v-else class="animate-fade-in">
        <!-- ROW 1: Telemetry KPI Cards (Persis ScanJobsView) -->
        <div class="row row-deck row-cards mb-3">
          <!-- 1. Total Scan -->
          <div class="col-sm-6 col-lg-3">
            <div class="card card-sm">
              <div class="card-body">
                <div class="row align-items-center">
                  <div class="col-auto">
                    <span class="bg-primary text-white avatar">
                      <svg xmlns="http://www.w3.org/2000/svg" class="icon" width="24" height="24" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M3 12h4l3 8l4 -16l3 8h4" /></svg>
                    </span>
                  </div>
                  <div class="col">
                    <div class="font-weight-medium">Total Pemindaian</div>
                    <div class="text-secondary fs-3 fw-bold">
                      <span v-if="isLoadingRequests && scanRequests.length === 0" class="spinner-border spinner-border-sm text-secondary" role="status"></span>
                      <span v-else>{{ kpiCounts.total }}</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- 2. Sedang Berjalan / Antrean -->
          <div class="col-sm-6 col-lg-3">
            <div class="card card-sm">
              <div class="card-body">
                <div class="row align-items-center">
                  <div class="col-auto">
                    <span class="bg-azure text-white avatar">
                      <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="icon icon-tabler icons-tabler-outline icon-tabler-clock"><path stroke="none" d="M0 0h24v24H0z" fill="none" /><path d="M3 12a9 9 0 1 0 18 0a9 9 0 0 0 -18 0" /><path d="M12 7v5l3 3" /></svg>
                    </span>
                  </div>
                  <div class="col">
                    <div class="font-weight-medium">Berjalan / Antrean</div>
                    <div class="text-secondary fs-3 fw-bold d-flex align-items-center gap-2">
                      <span v-if="isLoadingRequests && scanRequests.length === 0" class="spinner-border spinner-border-sm text-secondary" role="status"></span>
                      <span v-else>{{ kpiCounts.running + kpiCounts.queued }}</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- 3. Selesai Sukses -->
          <div class="col-sm-6 col-lg-3">
            <div class="card card-sm">
              <div class="card-body">
                <div class="row align-items-center">
                  <div class="col-auto">
                    <span class="bg-success text-white avatar">
                      <svg xmlns="http://www.w3.org/2000/svg" class="icon" width="24" height="24" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M5 12l5 5l10 -10" /></svg>
                    </span>
                  </div>
                  <div class="col">
                    <div class="font-weight-medium">Selesai Sukses</div>
                    <div class="text-secondary fs-3 fw-bold">
                      <span v-if="isLoadingRequests && scanRequests.length === 0" class="spinner-border spinner-border-sm text-secondary" role="status"></span>
                      <span v-else>{{ kpiCounts.completed }}</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- 4. Gagal / Ditolak -->
          <div class="col-sm-6 col-lg-3">
            <div class="card card-sm">
              <div class="card-body">
                <div class="row align-items-center">
                  <div class="col-auto">
                    <span class="bg-danger text-white avatar">
                      <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="icon icon-tabler icons-tabler-outline icon-tabler-alert-triangle"><path stroke="none" d="M0 0h24v24H0z" fill="none" /><path d="M12 9v4" /><path d="M10.363 3.591l-8.106 13.534a1.914 1.914 0 0 0 1.636 2.871h16.214a1.914 1.914 0 0 0 1.636 -2.87l-8.106 -13.536a1.914 1.914 0 0 0 -3.274 0" /><path d="M12 16h.01" /></svg>
                    </span>
                  </div>
                  <div class="col">
                    <div class="font-weight-medium">Gagal / Ditolak</div>
                    <div class="text-secondary fs-3 fw-bold">
                      <span v-if="isLoadingRequests && scanRequests.length === 0" class="spinner-border spinner-border-sm text-secondary" role="status"></span>
                      <span v-else>{{ kpiCounts.failed }}</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- ROW 2: Master Card Pekerjaan Scan Mandiri (Identik ScanJobsView) -->
        <div class="card">
          <div class="card-header border-bottom py-2 d-flex flex-column flex-md-row align-items-stretch align-items-md-center justify-content-between gap-2">
            <!-- Status Filter Tabs -->
            <ul class="nav nav-pills card-header-pills flex-wrap gap-1 me-auto">
              <li class="nav-item">
                <button
                  class="nav-link"
                  :class="{ active: filterStatus === 'all' }"
                  @click="filterStatus = 'all'"
                >
                  Semua ({{ kpiCounts.total }})
                </button>
              </li>
              <li class="nav-item">
                <button
                  class="nav-link"
                  :class="{ active: filterStatus === 'pending' }"
                  @click="filterStatus = 'pending'"
                >
                  <span class="status-dot status-warning me-1"></span>
                  Menunggu Approval ({{ kpiCounts.pending }})
                </button>
              </li>
              <li class="nav-item">
                <button
                  class="nav-link"
                  :class="{ active: filterStatus === 'running' }"
                  @click="filterStatus = 'running'"
                >
                  <span class="status-dot status-blue me-1"></span>
                  Berjalan ({{ kpiCounts.running }})
                </button>
              </li>
              <li class="nav-item">
                <button
                  class="nav-link"
                  :class="{ active: filterStatus === 'queued' }"
                  @click="filterStatus = 'queued'"
                >
                  <span class="status-dot status-azure me-1"></span>
                  Antrean ({{ kpiCounts.queued }})
                </button>
              </li>
              <li class="nav-item">
                <button
                  class="nav-link"
                  :class="{ active: filterStatus === 'completed' }"
                  @click="filterStatus = 'completed'"
                >
                  <span class="status-dot status-green me-1"></span>
                  Selesai ({{ kpiCounts.completed }})
                </button>
              </li>
              <li class="nav-item">
                <button
                  class="nav-link"
                  :class="{ active: filterStatus === 'failed' }"
                  @click="filterStatus = 'failed'"
                >
                  <span class="status-dot status-red me-1"></span>
                  Gagal / Ditolak ({{ kpiCounts.failed }})
                </button>
              </li>
            </ul>

            <!-- Restyled Modern Search Input & Actions -->
            <div class="card-actions my-1 d-flex align-items-center gap-2">
              <div class="search-box-wrapper position-relative">
                <div class="input-icon">
                  <span class="input-icon-addon text-primary">
                    <svg xmlns="http://www.w3.org/2000/svg" class="icon" width="20" height="20" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M10 10m-7 0a7 7 0 1 0 14 0a7 7 0 1 0 -14 0" /><path d="M21 21l-6 -6" /></svg>
                  </span>
                  <input
                    type="text"
                    v-model="searchQuery"
                    class="form-control form-control-sm modern-search-input"
                    :class="{ 'has-query': searchQuery }"
                    placeholder="Cari nama proyek..."
                    @keydown.esc="searchQuery = ''"
                  />
                  <!-- Tombol Hapus Cepat (X) -->
                  <button
                    v-if="searchQuery"
                    type="button"
                    class="btn btn-sm btn-link p-0 text-muted search-clear-btn"
                    @click="searchQuery = ''"
                    title="Hapus pencarian (Esc)"
                  >
                    <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M18 6l-12 12" /><path d="M6 6l12 12" /></svg>
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Master Table (Desktop >= 768px) -->
          <div class="table-responsive d-none d-md-block">
            <table class="table table-vcenter table-hover card-table">
              <thead>
                <tr>
                  <th style="width: 40px;"></th>
                  <th>Kode & Waktu Scan</th>
                  <th>Proyek & Target Aset</th>
                  <th>Profil & Mesin</th>
                  <th style="min-width: 140px;">Progress</th>
                  <th>Status</th>
                  <th class="text-end">Aksi</th>
                </tr>
              </thead>
              <tbody>
                <!-- Loading State -->
                <tr v-if="isLoadingRequests && scanRequests.length === 0">
                  <td colspan="7" class="text-center py-5">
                    <div class="spinner-border text-primary mb-2" role="status"></div>
                    <div class="text-secondary small">Memuat riwayat pemindaian mandiri...</div>
                  </td>
                </tr>

                <!-- Empty State (Identik dengan ScanJobsView) -->
                <tr v-else-if="filteredRequests.length === 0">
                  <td colspan="7" class="text-center py-5">
                    <div class="empty">
                      <div class="empty-icon">
                        <svg xmlns="http://www.w3.org/2000/svg" class="icon" width="24" height="24" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 12m-9 0a9 9 0 1 0 18 0a9 9 0 1 0 -18 0" /><path d="M12 8l.01 0" /><path d="M12 12l0 4" /></svg>
                      </div>
                      <p class="empty-title">Tidak ada pekerjaan scan ditemukan</p>
                      <p class="empty-subtitle text-secondary">
                        Tidak ada hasil yang cocok dengan filter atau kata kunci pencarian saat ini.
                      </p>
                      <div class="empty-action">
                        <button class="btn btn-primary" @click="activeTab = 'new_scan'">
                          Mulai Pemindaian Pertama
                        </button>
                      </div>
                    </div>
                  </td>
                </tr>

                <!-- Rows -->
                <template v-for="job in paginatedRequests" :key="job.id">
                  <tr
                    class="scan-job-row"
                    :class="{ 'table-active': expandedJobId === job.id }"
                    @click="handleRowClick($event, job.id)"
                  >
                    <!-- Expand Trigger -->
                    <td>
                      <button
                        class="btn btn-icon btn-ghost-secondary btn-sm text-white"
                        @click.stop="toggleExpandRow(job.id)"
                        :title="expandedJobId === job.id ? 'Tutup rincian' : 'Buka log rincian mesin'"
                        style="color: #ffffff !important;"
                      >
                        <svg
                          xmlns="http://www.w3.org/2000/svg"
                          class="icon icon-tabler text-white"
                          :style="{ transform: expandedJobId === job.id ? 'rotate(90deg)' : 'rotate(0deg)', transition: 'transform 0.2s', stroke: '#ffffff', color: '#ffffff' }"
                          width="24"
                          height="24"
                          viewBox="0 0 24 24"
                          stroke-width="2"
                          stroke="currentColor"
                          fill="none"
                          stroke-linecap="round"
                          stroke-linejoin="round"
                        >
                          <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                          <path d="M9 6l6 6l-6 6" />
                        </svg>
                      </button>
                    </td>

                    <!-- 1. Kode & Waktu -->
                    <td>
                      <div class="d-flex flex-column">
                        <span class="fw-bold font-monospace text-primary">
                          #{{ job.code }}
                        </span>
                        <div class="text-secondary small font-monospace mt-1">
                          {{ formatTime(job.started_at || job.created_at) }}
                        </div>
                        <div class="small text-muted mt-1">
                          <span class="badge badge-outline text-secondary font-monospace">
                            {{ calculateDuration(job) }}
                          </span>
                        </div>
                      </div>
                    </td>

                    <!-- 2. Proyek & Target Aset -->
                    <td>
                      <div class="d-flex flex-column">
                        <div class="fw-medium text-truncate" style="max-width: 220px;" :title="job.project?.name">
                          {{ job.project?.name || 'Proyek Mandiri' }}
                        </div>
                        <div class="mt-1 d-flex align-items-center gap-1">
                          <span class="badge" :class="assetBadgeInfo(job).badgeClass">
                            {{ assetBadgeInfo(job).type }}
                          </span>
                          <span
                            class="text-secondary small font-monospace text-truncate"
                            style="max-width: 180px;"
                            :title="assetBadgeInfo(job).label"
                          >
                            {{ assetBadgeInfo(job).label }}
                          </span>
                        </div>
                        <div v-if="shouldShowRequester(job)" class="text-muted small mt-1 d-flex align-items-center gap-1" style="font-size: 0.72rem;">
                          <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs text-secondary" width="12" height="12" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><circle cx="12" cy="7" r="4" /><path d="M6 21v-2a4 4 0 0 1 4 -4h4a4 4 0 0 1 4 4v2" /></svg>
                          <span>Pemohon: <strong class="text-body">{{ job.creator_name }}</strong></span>
                        </div>
                        <!-- Masa Berlaku Otorisasi Badge -->
                        <div v-if="job.authorization || job.creator_is_admin" class="mt-1 d-flex align-items-center gap-1">
                          <span
                            class="badge"
                            :class="getValidityBadgeInfo(job).badgeClass"
                            :title="getValidityBadgeInfo(job).tooltip"
                            style="font-size: 0.72rem; cursor: help;"
                          >
                            <svg v-if="getValidityBadgeInfo(job).badgeClass.includes('success')" xmlns="http://www.w3.org/2000/svg" class="icon icon-xs me-1" width="12" height="12" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M5 12l5 5l10 -10" /></svg>
                            <svg v-else-if="getValidityBadgeInfo(job).badgeClass.includes('danger')" xmlns="http://www.w3.org/2000/svg" class="icon icon-xs me-1" width="12" height="12" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 9v4" /><path d="M12 16h.01" /></svg>
                            <svg v-else xmlns="http://www.w3.org/2000/svg" class="icon icon-xs me-1" width="12" height="12" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><circle cx="12" cy="12" r="9" /><polyline points="12 7 12 12 15 15" /></svg>
                            {{ getValidityBadgeInfo(job).text }}
                          </span>
                        </div>
                      </div>
                    </td>

                    <!-- 3. Profil & Mesin Scanner (Indikator dinamis seperti pada gambar) -->
                    <td>
                      <div class="d-flex flex-column gap-1">
                        <span class="badge bg-blue-lt text-truncate" style="max-width: 220px;" :title="job.scan_profile?.name">
                          {{ job.scan_profile?.name || 'Scan Mandiri' }}
                        </span>
                        <!-- Engine Badges List with dynamic execution status colors -->
                        <div class="d-flex flex-wrap gap-1 mt-1">
                          <template v-if="getJobEngines(job).length > 0">
                            <span
                              v-for="eng in getJobEngines(job)"
                              :key="eng.engine_key"
                              class="badge font-monospace px-1 py-0 fs-6"
                              :class="eng.statusClass"
                              :title="eng.tooltip"
                            >
                              {{ eng.engine_key }}
                            </span>
                          </template>
                          <span v-else class="text-secondary small font-monospace">-</span>
                        </div>
                      </div>
                    </td>

                    <!-- 4. Progress -->
                    <td>
                      <div class="d-flex flex-column gap-1">
                        <div class="d-flex justify-content-between text-secondary small font-monospace">
                          <span>{{ job.progress }}%</span>
                          <span v-if="job.status === 'running'" class="text-primary fw-medium">Scanning</span>
                        </div>
                        <div class="progress progress-sm">
                          <div
                            class="progress-bar"
                            :class="{
                              'bg-warning': isJobPartialSuccess(job),
                              'bg-success': job.status === 'completed' && !isJobPartialSuccess(job),
                              'bg-primary progress-bar-striped progress-bar-animated': job.status === 'running',
                              'bg-azure': job.status === 'queued',
                              'bg-danger': ['failed', 'denied'].includes(job.status)
                            }"
                            :style="{ width: `${job.progress}%` }"
                          ></div>
                        </div>
                      </div>
                    </td>

                    <!-- 5. Status -->
                    <td>
                      <div>
                        <span class="badge d-inline-flex align-items-center gap-1" :class="getJobStatusBadgeClass(job)">
                          <svg
                            v-if="isJobPartialSuccess(job)"
                            xmlns="http://www.w3.org/2000/svg"
                            class="icon icon-xs"
                            width="14"
                            height="14"
                            viewBox="0 0 24 24"
                            stroke-width="2"
                            stroke="currentColor"
                            fill="none"
                            stroke-linecap="round"
                            stroke-linejoin="round"
                          >
                            <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                            <path d="M12 9v4" />
                            <path d="M10.363 3.591l-8.106 13.534a1.914 1.914 0 0 0 1.636 2.871h16.214a1.914 1.914 0 0 0 1.636 -2.87l-8.106 -13.536a1.914 1.914 0 0 0 -3.274 0" />
                            <path d="M12 16h.01" />
                          </svg>
                          {{ getJobStatusLabel(job) }}
                        </span>
                        <div
                          v-if="job.failure_reason"
                          class="small text-danger text-truncate mt-1"
                          style="max-width: 140px; cursor: help;"
                          :title="getFailureExplanation(job.failure_reason).title + ' - ' + getFailureExplanation(job.failure_reason).cause"
                        >
                          {{ getFailureExplanation(job.failure_reason).title }}
                        </div>
                      </div>
                    </td>

                    <!-- 6. Aksi -->
                    <td class="text-end" @click.stop>
                      <div class="btn-list flex-nowrap justify-content-end align-items-center">
                        <!-- Admin Approval Controls for pending_approval -->
                        <template v-if="job.status === 'pending_approval'">
                          <div v-if="isAdmin || isSecurityAnalyst" class="d-flex align-items-center gap-1">
                            <button
                              class="btn btn-sm btn-success d-inline-flex align-items-center gap-1 shadow-sm"
                              :disabled="isApprovingId === job.id"
                              @click="approveScanRequest(job)"
                              title="Setujui permohonan scan ini dan masukkan ke antrean runner"
                            >
                              <span v-if="isApprovingId === job.id" class="spinner-border spinner-border-sm"></span>
                              <template v-else>
                                <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M5 12l5 5l10 -10" /></svg>
                                <span>Setujui</span>
                              </template>
                            </button>
                            <button
                              class="btn btn-sm btn-outline-danger d-inline-flex align-items-center gap-1"
                              :disabled="isRejectingId === job.id"
                              @click="openRejectModal(job)"
                              title="Tolak permohonan scan ini"
                            >
                              <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M18 6l-12 12" /><path d="M6 6l12 12" /></svg>
                              <span>Tolak</span>
                            </button>
                          </div>
                          <span v-else class="badge bg-warning-lt text-warning d-inline-flex align-items-center gap-1">
                            <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="14" height="14" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 12m-9 0a9 9 0 1 0 18 0a9 9 0 1 0 -18 0" /><path d="M12 7v5l3 3" /></svg>
                            <span>Menunggu Review Admin</span>
                          </span>
                        </template>

                        <!-- Standard Action Buttons -->
                        <template v-else>
                          <!-- Cancel Button if running or queued -->
                          <button
                            v-if="job.status === 'running' || job.status === 'queued'"
                            class="btn btn-sm btn-outline-danger"
                            :disabled="isCancellingId === job.id"
                            @click.stop="promptCancel(job)"
                            title="Batalkan proses pemindaian ini"
                          >
                            <svg xmlns="http://www.w3.org/2000/svg" class="icon" width="18" height="18" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M18 6l-12 12" /><path d="M6 6l12 12" /></svg>
                            <span class="d-none d-lg-inline ms-1">Batalkan</span>
                          </button>

                          <!-- Rerun Button -->
                          <button
                            class="btn btn-sm btn-secondary"
                            :disabled="isRerunningId === job.id || job.status === 'running'"
                            @click="promptRerun(job)"
                            title="Jalankan ulang pemindaian ini"
                          >
                            <svg
                              xmlns="http://www.w3.org/2000/svg"
                              class="icon"
                              :class="{ 'animate-spin': isRerunningId === job.id }"
                              width="18"
                              height="18"
                              viewBox="0 0 24 24"
                              stroke-width="2"
                              stroke="currentColor"
                              fill="none"
                              stroke-linecap="round"
                              stroke-linejoin="round"
                            >
                              <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                              <path d="M20 11a8.1 8.1 0 0 0 -15.5 -2m-.5 -4v4h4" />
                              <path d="M4 13a8.1 8.1 0 0 0 15.5 2m.5 4v-4h-4" />
                            </svg>
                            <span class="d-none d-lg-inline ms-1">Rerun</span>
                          </button>

                          <!-- Detail Temuan Modal Button -->
                          <button
                            class="btn btn-sm btn-primary"
                            @click="openDetailModal(job)"
                            title="Buka rincian kerentanan temuan"
                          >
                            Temuan
                          </button>

                          <!-- Detail Inspector Toggle -->
                          <button
                            class="btn btn-sm"
                            :class="expandedJobId === job.id ? 'btn-secondary' : 'btn-azure'"
                            @click="toggleExpandRow(job.id)"
                            title="Buka log rincian mesin"
                          >
                            Log Mesin
                          </button>
                        </template>
                      </div>
                    </td>
                  </tr>

                  <!-- EXPANDED ACCORDION: Mesin Execution Inspector (Persis ScanJobsView) -->
                  <tr v-if="expandedJobId === job.id" class="bg-light-subtle">
                    <td colspan="7" class="p-3">
                      <div class="card card-sm">
                        <div class="card-status-top bg-azure"></div>
                        <div class="card-header bg-transparent py-2">
                          <h4 class="card-title text-azure d-flex align-items-center gap-2">
                            <svg xmlns="http://www.w3.org/2000/svg" class="icon" width="24" height="24" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M3 4m0 2a2 2 0 0 1 2 -2h14a2 2 0 0 1 2 2v12a2 2 0 0 1 -2 2h-14a2 2 0 0 1 -2 -2z" /><path d="M7 8h10" /><path d="M7 12h10" /><path d="M7 16h10" /></svg>
                            Rincian Eksekusi Mesin Pemindai Sandbox (#{{ job.code }})
                          </h4>
                          <div class="card-actions">
                            <span class="badge bg-secondary text-secondary-fg">
                              {{ getExpandedEngineRuns(job).length }} Mesin Terjadwal
                            </span>
                          </div>
                        </div>

                        <div class="card-body p-0">
                          <div class="table-responsive">
                            <table class="table table-vcenter table-striped table-sm mb-0">
                              <thead>
                                <tr>
                                  <th>Mesin Pemindai</th>
                                  <th>Status Eksekusi</th>
                                  <th>Exit Code</th>
                                  <th>Durasi Eksekusi</th>
                                  <th>Temuan (Findings)</th>
                                  <th>Image Sandbox</th>
                                </tr>
                              </thead>
                              <tbody>
                                <tr v-for="run in getExpandedEngineRuns(job)" :key="run.id">
                                  <td>
                                    <span class="fw-bold font-monospace">{{ run.engine_key }}</span>
                                  </td>
                                  <td>
                                    <span class="badge" :class="getEngineRunStatusClass(run.status)">
                                      {{ run.status === 'running' ? 'SCANNING...' : run.status.toUpperCase() }}
                                    </span>
                                    <span
                                      v-if="run.failure_reason"
                                      class="badge font-monospace ms-2"
                                      :class="run.status === 'skipped' ? 'bg-secondary-lt text-secondary' : 'bg-danger-lt text-danger'"
                                      :title="getFailureExplanation(run.failure_reason, run.engine_key).cause"
                                    >
                                      {{ getFailureExplanation(run.failure_reason, run.engine_key).title }}
                                    </span>
                                  </td>
                                  <td>
                                    <span class="badge badge-outline font-monospace">
                                      {{ run.exit_code !== null ? run.exit_code : '-' }}
                                    </span>
                                  </td>
                                  <td>
                                    <span class="text-secondary font-monospace small">
                                      {{ run.runtime_metrics?.duration_ms ? `${(run.runtime_metrics.duration_ms / 1000).toFixed(2)} detik` : (run.status === 'running' ? 'Sedang berjalan...' : '-') }}
                                    </span>
                                  </td>
                                  <td>
                                    <span
                                      v-if="run.status === 'completed'"
                                      class="badge"
                                      :class="(run.runtime_metrics?.finding_count ?? 0) > 0 ? 'bg-danger text-danger-fg' : 'bg-success-lt text-success'"
                                    >
                                      {{ run.runtime_metrics?.finding_count ?? 0 }} Temuan
                                    </span>
                                    <span v-else-if="run.status === 'running'" class="badge bg-primary-lt text-primary">
                                      Menganalisis...
                                    </span>
                                    <span v-else class="text-secondary font-monospace small">
                                      -
                                    </span>
                                  </td>
                                  <td>
                                    <span class="text-muted font-monospace small">
                                      {{ run.container_image }}
                                    </span>
                                  </td>
                                </tr>
                              </tbody>
                            </table>
                          </div>
                        </div>

                        <!-- Footer Log Failure Warning if any -->
                        <div v-if="job.failure_reason" class="card-footer bg-danger-lt py-3 text-secondary small border-top border-danger-subtle">
                          <div class="d-flex align-items-center justify-content-between flex-wrap gap-2 mb-1">
                            <strong class="text-danger-emphasis d-flex align-items-center gap-1">
                              <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs text-danger" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 9v4" /><path d="M12 17h.01" /></svg>
                              {{ getFailureExplanation(job.failure_reason).title }}
                            </strong>
                            <code class="text-danger small bg-surface px-2 py-0 rounded border border-danger-subtle">{{ job.failure_reason }}</code>
                          </div>
                          <div class="mb-2" style="line-height: 1.5;">
                            <strong class="text-danger-emphasis">Penyebab:</strong> {{ getFailureExplanation(job.failure_reason).cause }}
                          </div>
                          <div class="bg-surface p-2 rounded small text-secondary border border-danger-subtle d-flex align-items-start gap-2">
                            <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs text-primary mt-1 flex-shrink-0" width="14" height="14" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M9 11l3 3l8 -8" /><path d="M20 12v6a2 2 0 0 1 -2 2h-12a2 2 0 0 1 -2 -2v-12a2 2 0 0 1 2 -2h9" /></svg>
                            <div>
                              <strong class="text-primary-emphasis">Rekomendasi Solusi:</strong> {{ getFailureExplanation(job.failure_reason).remediation }}
                            </div>
                          </div>
                        </div>
                      </div>
                    </td>
                  </tr>
                </template>
              </tbody>
            </table>
          </div>

          <!-- Mobile Card List (< 768px) -->
          <div class="d-md-none list-group list-group-flush">
            <div v-if="filteredRequests.length === 0" class="p-4 text-center text-secondary">
              Tidak ada pekerjaan scan mandiri ditemukan.
            </div>
            <div
              v-for="job in paginatedRequests"
              :key="job.id"
              class="list-group-item p-3"
              :class="{ 'bg-primary-subtle bg-opacity-10': expandedJobId === job.id }"
            >
              <!-- Header: Code & Status -->
              <div class="d-flex align-items-center justify-content-between mb-2">
                <span class="fw-bold font-monospace text-primary">
                  #{{ job.code }}
                </span>
                <span class="badge" :class="getJobStatusBadgeClass(job.status)">
                  {{ job.status.toUpperCase() }}
                </span>
              </div>

              <!-- Target & Project -->
              <div class="fw-semibold text-body mb-1">
                {{ job.repository?.name || job.target?.name || '-' }}
              </div>
              <div class="d-flex align-items-center gap-1 text-secondary small mb-2">
                <span class="badge bg-blue-lt font-monospace">{{ job.project?.code || 'PRJ' }}</span>
                <span class="text-truncate">{{ job.project?.name || '-' }}</span>
              </div>
              <div v-if="shouldShowRequester(job)" class="text-muted small mb-2 d-flex align-items-center gap-1" style="font-size: 0.72rem;">
                <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs text-secondary" width="12" height="12" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><circle cx="12" cy="7" r="4" /><path d="M6 21v-2a4 4 0 0 1 4 -4h4a4 4 0 0 1 4 4v2" /></svg>
                <span>Pemohon: <strong class="text-body">{{ job.creator_name }}</strong></span>
              </div>

              <!-- Masa Berlaku Otorisasi Badge Mobile -->
              <div v-if="job.authorization || job.creator_is_admin" class="mb-2">
                <span
                  class="badge"
                  :class="getValidityBadgeInfo(job).badgeClass"
                  :title="getValidityBadgeInfo(job).tooltip"
                  style="font-size: 0.72rem;"
                >
                  {{ getValidityBadgeInfo(job).text }}
                </span>
              </div>

              <!-- Profile, Engine, and Execution Time -->
              <div class="d-flex flex-column gap-1 text-secondary small mb-2">
                <div class="d-flex align-items-center justify-content-between">
                  <span class="badge bg-secondary-lt font-monospace">
                    {{ job.scan_profile?.name || job.scanProfile?.name || 'Standard Scan' }}
                  </span>
                  <span class="font-monospace" style="font-size: 0.75rem;">
                    {{ formatTime(job.started_at || job.created_at) }}
                  </span>
                </div>
                <!-- Mobile Engine Badges List -->
                <div class="d-flex flex-wrap gap-1 mt-1">
                  <span
                    v-for="eng in getJobEngines(job)"
                    :key="eng.engine_key"
                    class="badge font-monospace px-1 py-0"
                    :class="eng.statusClass"
                    :title="eng.tooltip"
                    style="font-size: 0.7rem;"
                  >
                    {{ eng.engine_key }}
                  </span>
                </div>
              </div>

              <!-- Progress Bar -->
              <div class="mb-3">
                <div class="d-flex justify-content-between text-secondary small font-monospace mb-1" style="font-size: 0.72rem;">
                  <span>{{ job.progress_stage || 'Menunggu mesin...' }}</span>
                  <span class="fw-bold">{{ job.progress || 0 }}%</span>
                </div>
                <div class="progress progress-sm">
                  <div
                    class="progress-bar"
                    :class="{
                      'bg-primary progress-bar-striped progress-bar-animated': job.status === 'running',
                      'bg-success': job.status === 'completed',
                      'bg-danger': job.status === 'failed',
                      'bg-secondary': job.status === 'queued'
                    }"
                    :style="{ width: `${job.progress || 0}%` }"
                    role="progressbar"
                  ></div>
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="d-flex align-items-center gap-2 pt-2 border-top">
                <!-- Mobile Admin Approval Buttons on pending_approval -->
                <template v-if="job.status === 'pending_approval' && (isAdmin || isSecurityAnalyst)">
                  <button
                    type="button"
                    class="btn btn-sm btn-success flex-fill d-inline-flex align-items-center justify-content-center gap-1 shadow-sm"
                    :disabled="isApprovingId === job.id"
                    @click.stop="approveScanRequest(job)"
                  >
                    <span v-if="isApprovingId === job.id" class="spinner-border spinner-border-sm"></span>
                    <template v-else>
                      <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M5 12l5 5l10 -10" /></svg>
                      <span>Setujui</span>
                    </template>
                  </button>
                  <button
                    type="button"
                    class="btn btn-sm btn-outline-danger flex-fill d-inline-flex align-items-center justify-content-center gap-1"
                    :disabled="isRejectingId === job.id"
                    @click.stop="openRejectModal(job)"
                  >
                    <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M18 6l-12 12" /><path d="M6 6l12 12" /></svg>
                    <span>Tolak</span>
                  </button>
                </template>

                <div v-else-if="job.status === 'pending_approval'" class="w-100 text-center py-1">
                  <span class="badge bg-warning-lt text-warning d-inline-flex align-items-center gap-1">
                    <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="14" height="14" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 12m-9 0a9 9 0 1 0 18 0a9 9 0 1 0 -18 0" /><path d="M12 7v5l3 3" /></svg>
                    <span>Menunggu Review Admin</span>
                  </span>
                </div>

                <template v-else>
                  <button
                    v-if="job.status === 'running' || job.status === 'queued'"
                    type="button"
                    class="btn btn-sm btn-outline-danger flex-fill d-flex align-items-center justify-content-center gap-1"
                    :disabled="isCancellingId === job.id"
                    @click.stop="promptCancel(job)"
                    title="Batalkan proses pemindaian"
                  >
                    <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M18 6l-12 12" /><path d="M6 6l12 12" /></svg>
                    <span>Batal</span>
                  </button>

                  <button
                    type="button"
                    class="btn btn-sm flex-fill"
                    :class="expandedJobId === job.id ? 'btn-secondary' : 'btn-primary'"
                    @click.stop="toggleExpandRow(job.id)"
                  >
                    {{ expandedJobId === job.id ? 'Tutup Rincian' : 'Log Mesin' }}
                  </button>

                  <button
                    type="button"
                    class="btn btn-sm btn-info flex-fill"
                    @click.stop="openDetailModal(job)"
                    title="Buka rincian kerentanan temuan"
                  >
                    Temuan
                  </button>

                  <button
                    type="button"
                    class="btn btn-sm btn-secondary flex-fill d-flex align-items-center justify-content-center gap-1"
                    @click.stop="openRerunModal(job)"
                    title="Jalankan ulang scan"
                  >
                    <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M20 11a8.1 8.1 0 0 0 -15.5 -2m-.5 -4v4h4" /><path d="M4 13a8.1 8.1 0 0 0 15.5 2m.5 4v-4h-4" /></svg>
                    <span>Rerun</span>
                  </button>
                </template>
              </div>

              <!-- Mobile Expanded Log Section -->
              <div v-if="expandedJobId === job.id" class="mt-3 pt-2 border-top">
                <div class="card card-sm bg-dark-subtle border-0">
                  <div class="card-header bg-transparent py-2">
                    <h5 class="card-title mb-0 small text-azure">Log Eksekusi Mesin</h5>
                  </div>
                  <div class="card-body p-2">
                    <div class="small font-monospace text-secondary mb-1">
                      Mesin: <span class="text-body fw-semibold">{{ job.engine?.name || 'Engine Default' }}</span>
                    </div>
                    <div class="bg-black text-green font-monospace p-2 rounded small" style="font-size: 0.72rem; max-height: 160px; overflow-y: auto;">
                      {{ job.execution_log || 'Belum ada log eksekusi mesin yang tersedia.' }}
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Card Footer: Pagination (Persis ScanJobsView) -->
          <div class="card-footer d-flex flex-column flex-sm-row align-items-center justify-content-between gap-2 py-2">
            <div class="text-secondary small text-center text-sm-start">
              Menampilkan
              <span class="fw-bold">{{ filteredRequests.length === 0 ? 0 : (currentPage - 1) * pageSize + 1 }}</span>
              -
              <span class="fw-bold">{{ Math.min(currentPage * pageSize, filteredRequests.length) }}</span>
              dari <span class="fw-bold">{{ filteredRequests.length }}</span> pekerjaan scan
            </div>

            <ul class="pagination pagination-sm m-0 flex-wrap justify-content-center">
              <li class="page-item" :class="{ disabled: currentPage === 1 }">
                <button class="page-link" @click="currentPage--" :disabled="currentPage === 1">
                  Sebelumnya
                </button>
              </li>
              <li
                v-for="p in totalPages"
                :key="p"
                class="page-item"
                :class="{ active: p === currentPage }"
              >
                <button class="page-link" @click="currentPage = p">{{ p }}</button>
              </li>
              <li class="page-item" :class="{ disabled: currentPage === totalPages || totalPages === 0 }">
                <button class="page-link" @click="currentPage++" :disabled="currentPage === totalPages || totalPages === 0">
                  Berikutnya
                </button>
              </li>
            </ul>
          </div>
        </div>
      </div>
    </div>

    <!-- ========================================================= -->
    <!-- MODAL RINCIAN TEMUAN & AI REMEDIATION                      -->
    <!-- ========================================================= -->
    <div
      v-if="selectedRequestForDetail"
      class="modal modal-blur fade show d-block"
      tabindex="-1"
      style="background-color: rgba(0, 0, 0, 0.7); z-index: 1060;"
      @click.self="closeDetailModal"
    >
      <div class="modal-dialog modal-xl modal-dialog-centered modal-dialog-scrollable" role="document">
        <div class="modal-content shadow-lg border-0">
          <div class="modal-header border-bottom">
            <div class="d-flex align-items-center gap-3">
              <div class="avatar avatar-md bg-primary-lt text-primary rounded">
                <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-lg" width="28" height="28" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 3a12 12 0 0 0 8.5 3a12 12 0 0 1 -8.5 15a12 12 0 0 1 -8.5 -15a12 12 0 0 0 8.5 -3" /></svg>
              </div>
              <div>
                <div class="d-flex align-items-center gap-2">
                  <h3 class="modal-title mb-0 fw-bold">Rincian Temuan Celah Keamanan</h3>
                  <span class="badge bg-primary-lt font-monospace fw-bold">#{{ selectedRequestForDetail.code }}</span>
                </div>
                <div class="text-secondary small mt-1 d-flex flex-wrap align-items-center gap-2">
                  <span>Proyek: <strong class="text-body">{{ selectedRequestForDetail.project?.name || 'Proyek Mandiri' }}</strong></span>
                  <span class="text-muted">&bull;</span>
                  <span>Target: <code class="text-primary font-monospace">{{ selectedRequestForDetail.repository?.url || selectedRequestForDetail.target?.base_url || selectedRequestForDetail.repository?.name || '-' }}</code></span>
                </div>
              </div>
            </div>
            <button type="button" class="btn-close" aria-label="Close" @click="closeDetailModal"></button>
          </div>

          <div class="modal-body p-3">
            <!-- Loading Indicator for Findings -->
            <div v-if="isLoadingFindings" class="text-center py-5 my-4">
              <div class="spinner-border text-primary mb-2" role="status"></div>
              <div class="text-secondary small">Memuat rincian temuan celah keamanan...</div>
            </div>

            <!-- Findings Content -->
            <template v-else>
            <!-- Risk Metrics & Export Toolbar -->
            <div class="card card-sm bg-body-tertiary border mb-3">
              <div class="card-body p-2 d-flex flex-column flex-md-row align-items-md-center justify-content-between gap-2">
                <!-- Risk Metrics Badges with status dots -->
                <div class="d-flex flex-wrap align-items-center gap-2">
                  <span class="badge bg-red-lt text-red border border-danger-subtle px-2 py-1 fs-6 d-inline-flex align-items-center gap-1">
                    <span class="status-dot status-red"></span>
                    Critical: <strong>{{ riskSummary.critical || 0 }}</strong>
                  </span>
                  <span class="badge bg-orange-lt text-orange border border-warning-subtle px-2 py-1 fs-6 d-inline-flex align-items-center gap-1">
                    <span class="status-dot status-orange"></span>
                    High: <strong>{{ riskSummary.high || 0 }}</strong>
                  </span>
                  <span class="badge bg-yellow-lt text-yellow border border-yellow-subtle px-2 py-1 fs-6 d-inline-flex align-items-center gap-1">
                    <span class="status-dot status-yellow"></span>
                    Medium: <strong>{{ riskSummary.medium || 0 }}</strong>
                  </span>
                  <span class="badge bg-azure-lt text-azure border border-azure-subtle px-2 py-1 fs-6 d-inline-flex align-items-center gap-1">
                    <span class="status-dot status-azure"></span>
                    Low: <strong>{{ riskSummary.low || 0 }}</strong>
                  </span>
                </div>

                <!-- Export Actions -->
                <div class="d-flex align-items-center gap-2 ms-auto">
                  <button
                    type="button"
                    class="btn btn-sm btn-secondary d-flex align-items-center gap-1"
                    @click="exportFindingsCsv"
                    title="Ekspor temuan ke file CSV"
                  >
                    <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2 -2v-2" /><path d="M7 11l5 5l5 -5" /><path d="M12 4l0 12" /></svg>
                    <span>Export CSV</span>
                  </button>
                  <button
                    type="button"
                    class="btn btn-sm btn-primary d-flex align-items-center gap-1"
                    :disabled="isDownloadingPdf"
                    @click="downloadReportPdfFile"
                    title="Unduh laporan resmi PDF"
                  >
                    <span v-if="isDownloadingPdf" class="spinner-border spinner-border-sm me-1" role="status"></span>
                    <svg v-else xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M14 3v4a1 1 0 0 0 1 1h4" /><path d="M17 21h-10a2 2 0 0 1 -2 -2v-14a2 2 0 0 1 2 -2h7l5 5v11a2 2 0 0 1 -2 2z" /><path d="M12 17v-6" /><path d="M9.5 14.5l2.5 2.5l2.5 -2.5" /></svg>
                    <span>{{ isDownloadingPdf ? 'Menyiapkan PDF...' : 'Unduh PDF' }}</span>
                  </button>
                </div>
              </div>
            </div>

            <!-- Severity Filter Tabs (nav-pills style matching Tabler) -->
            <ul class="nav nav-pills mb-3 gap-1" role="tablist">
              <li class="nav-item">
                <button
                  class="nav-link py-1 px-3"
                  :class="{ active: findingsFilter === 'all' }"
                  @click="findingsFilter = 'all'"
                >
                  Semua ({{ allFindings.length }})
                </button>
              </li>
              <li class="nav-item">
                <button
                  class="nav-link py-1 px-3"
                  :class="{ active: findingsFilter === 'critical' }"
                  @click="findingsFilter = 'critical'"
                >
                  <span class="status-dot status-red me-1"></span>
                  Critical ({{ riskSummary.critical || 0 }})
                </button>
              </li>
              <li class="nav-item">
                <button
                  class="nav-link py-1 px-3"
                  :class="{ active: findingsFilter === 'high' }"
                  @click="findingsFilter = 'high'"
                >
                  <span class="status-dot status-orange me-1"></span>
                  High ({{ riskSummary.high || 0 }})
                </button>
              </li>
              <li class="nav-item">
                <button
                  class="nav-link py-1 px-3"
                  :class="{ active: findingsFilter === 'medium' }"
                  @click="findingsFilter = 'medium'"
                >
                  <span class="status-dot status-yellow me-1"></span>
                  Medium ({{ riskSummary.medium || 0 }})
                </button>
              </li>
              <li class="nav-item">
                <button
                  class="nav-link py-1 px-3"
                  :class="{ active: findingsFilter === 'low' }"
                  @click="findingsFilter = 'low'"
                >
                  <span class="status-dot status-azure me-1"></span>
                  Low ({{ riskSummary.low || 0 }})
                </button>
              </li>
            </ul>

            <!-- Findings List -->
            <div v-if="filteredFindings.length === 0" class="card card-sm border border-dashed py-5 text-center">
              <div class="avatar avatar-md bg-success-lt rounded-circle mx-auto mb-2">
                <svg xmlns="http://www.w3.org/2000/svg" class="icon" width="24" height="24" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M5 12l5 5l10 -10" /></svg>
              </div>
              <div class="fw-bold">Tidak Ada Temuan Celah Keamanan</div>
              <div class="text-secondary small">Kategori ini tidak memiliki laporan kerentanan aktif.</div>
            </div>

            <div v-else class="d-flex flex-column gap-2">
              <div
                v-for="(finding, fIndex) in filteredFindings"
                :key="getFindingKey(finding, fIndex)"
                class="card card-sm border shadow-none mb-1"
                :class="getFindingBorderClass(finding.severity)"
                style="border-left-width: 4px !important;"
              >
                <div class="card-body p-3">
                  <!-- Header: Severity, Rule, Engine, CWE, OWASP -->
                  <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-2">
                    <div class="d-flex flex-wrap align-items-center gap-2">
                      <span
                        class="badge flex-shrink-0 font-monospace fw-bold"
                        :class="getFindingSeverityBadgeClass(finding.severity)"
                      >
                        {{ (finding.severity || 'low').toUpperCase() }}
                      </span>
                      <span v-if="finding.rule_id" class="badge bg-secondary-lt font-monospace small">
                        {{ finding.rule_id }}
                      </span>
                      <span class="badge bg-blue-lt font-monospace small">
                        {{ (finding.engine_key === 'tameng_ai' || finding.engine_key === 'tamengai') ? 'trivy' : (finding.engine_key || 'Scanner') }}
                      </span>
                      <span
                        v-if="getFindingVerificationStatus(finding) === 'confirmed'"
                        class="badge bg-green-lt text-success font-monospace small d-inline-flex align-items-center gap-1"
                        title="Divalidasi oleh AI Verifier Dual-Agent (Resisten terhadap sanggahan)"
                      >
                        <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="12" height="12" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M5 12l5 5l10 -10" /></svg>
                        Confirmed
                      </span>
                      <span
                        v-else-if="getFindingVerificationStatus(finding) === 'needs_validation'"
                        class="badge bg-warning-lt text-warning font-monospace small d-inline-flex align-items-center gap-1"
                        title="Memerlukan validasi konfigurasi lingkungan/arsitektur oleh developer"
                      >
                        <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="12" height="12" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 9v4" /><path d="M10.363 3.591l-8.106 13.534a1.914 1.914 0 0 0 1.636 2.871h16.214a1.914 1.914 0 0 0 1.636 -2.871l-8.106 -13.534a1.914 1.914 0 0 0 -3.274 0z" /><path d="M12 16h.01" /></svg>
                        Needs Validation
                      </span>
                    </div>

                    <div class="d-flex flex-wrap gap-1 ms-auto flex-shrink-0">
                      <span v-if="finding.cwe" class="badge bg-secondary-lt text-secondary font-monospace small">
                        {{ finding.cwe }}
                      </span>
                      <span v-if="finding.owasp" class="badge bg-secondary-lt text-secondary font-monospace small">
                        {{ finding.owasp }}
                      </span>
                    </div>
                  </div>

                  <!-- Title / Issue Description -->
                  <h4 class="card-title mb-2 text-reset lh-base fw-bold">
                    {{ finding.title }}
                  </h4>

                  <!-- Location Box -->
                  <div
                    v-if="finding.location?.file_path || finding.location?.endpoint"
                    class="p-2 rounded bg-body-tertiary border font-monospace small mb-2 d-flex align-items-center gap-2"
                  >
                    <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs text-secondary flex-shrink-0" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M14 3v4a1 1 0 0 0 1 1h4" /><path d="M17 21h-10a2 2 0 0 1 -2 -2v-14a2 2 0 0 1 2 -2h7l5 5v11a2 2 0 0 1 -2 2z" /></svg>
                    <span class="text-truncate text-secondary">
                      Lokasi: <strong class="text-body">{{ finding.location?.file_path || finding.location?.endpoint }}</strong>
                    </span>
                    <span v-if="finding.location?.line_start" class="badge bg-secondary-lt font-monospace ms-auto flex-shrink-0">
                      Baris {{ finding.location.line_start }}<span v-if="finding.location.line_end && finding.location.line_end !== finding.location.line_start">-{{ finding.location.line_end }}</span>
                    </span>
                  </div>

                  <!-- Description (if any additional) -->
                  <p v-if="finding.description && finding.description !== finding.title" class="text-secondary small mb-2 lh-sm">
                    {{ finding.description }}
                  </p>

                  <!-- Action Row: AI Remediation Trigger -->
                  <div class="d-flex justify-content-between align-items-center pt-2 mt-2 border-top">
                    <div class="text-muted small">
                      <span v-if="finding.cvss" class="me-2">CVSS: <strong class="text-danger">{{ finding.cvss }}</strong></span>
                    </div>

                    <button
                      type="button"
                      class="btn btn-sm d-flex align-items-center gap-1"
                      :class="activeAiFindingKey === getFindingKey(finding, fIndex) ? 'btn-primary' : 'btn-secondary'"
                      @click="toggleAiRemediation(finding, fIndex)"
                    >
                      <!-- Close Icon when open -->
                      <svg v-if="activeAiFindingKey === getFindingKey(finding, fIndex)" xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M18 6l-12 12" /><path d="M6 6l12 12" /></svg>
                      <!-- Sparkle Icon when closed -->
                      <svg v-else xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 3l1.5 5.5l5.5 1.5l-5.5 1.5l-1.5 5.5l-1.5 -5.5l-5.5 -1.5l5.5 -1.5z" /></svg>
                      <span>{{ activeAiFindingKey === getFindingKey(finding, fIndex) ? 'Tutup Rekomendasi' : 'Rekomendasi AI' }}</span>
                    </button>
                  </div>

                  <!-- AI Remediation Panel -->
                  <div
                    v-if="activeAiFindingKey === getFindingKey(finding, fIndex)"
                    class="mt-3 card border-primary shadow-sm"
                  >
                    <div class="card-header bg-primary-lt py-2 d-flex align-items-center justify-content-between gap-2 flex-nowrap">
                      <div class="fw-bold text-primary small d-flex align-items-center gap-2 flex-wrap flex-grow-1" style="min-width: 0;">
                        <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs text-primary flex-shrink-0" width="18" height="18" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 3l1.5 5.5l5.5 1.5l-5.5 1.5l-1.5 5.5l-1.5 -5.5l-5.5 -1.5l5.5 -1.5z" /></svg>
                        <span class="flex-shrink-0">Panduan Remediasi AI Siber</span>
                        <span v-if="aiRemediationData?.ai_model" class="badge bg-purple-lt text-purple font-monospace text-truncate" style="max-width: 280px;">
                          <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs me-1 flex-shrink-0" width="14" height="14" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 3c1.918 0 3.52 1.35 3.91 3.151a4 4 0 0 1 2.09 7.723l0 7.126h-12v-7.126a4 4 0 0 1 2.09 -7.723a4.01 4.01 0 0 1 3.91 -3.151z" /><path d="M6.16 13.84a4 4 0 0 0 5.84 0" /></svg>
                          {{ aiRemediationData.ai_model }}
                        </span>
                        <span v-if="aiRemediationData?.category" class="badge bg-primary text-primary-fg font-monospace text-truncate" style="max-width: 300px;">{{ aiRemediationData.category }}</span>
                      </div>
                      <button
                        type="button"
                        class="btn btn-icon btn-sm btn-ghost-secondary border-0 p-0 text-reset flex-shrink-0 ms-2 d-inline-flex align-items-center justify-content-center"
                        style="width: 24px; height: 24px; min-width: 24px;"
                        aria-label="Tutup Panduan Remediasi AI"
                        title="Tutup Panduan"
                        @click="activeAiFindingKey = null"
                      >
                        <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round">
                          <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                          <path d="M18 6l-12 12" />
                          <path d="M6 6l12 12" />
                        </svg>
                      </button>
                    </div>

                    <div class="card-body p-3">
                      <!-- Loading State -->
                      <div v-if="isLoadingAiRemediation" class="text-secondary small py-4 d-flex flex-column align-items-center justify-content-center gap-2">
                        <div class="spinner-border spinner-border-sm text-primary" role="status"></div>
                        <span class="fw-medium">Menganalisis kode sumber dan menyusun panduan mitigasi AI...</span>
                        <span class="text-muted" style="font-size: 0.75rem;">TAMENG Cyber Advisory Intelligence Engine</span>
                      </div>

                      <!-- Content State -->
                      <div v-else-if="aiRemediationData" class="d-flex flex-column gap-3">
                        <!-- Dual-Agent Hunter-Verifier Consensus Banner -->
                        <div
                          v-if="aiRemediationData.verification_status"
                          class="alert py-2 px-3 mb-0 small border-start border-3 d-flex align-items-center justify-content-between flex-wrap gap-2"
                          :class="aiRemediationData.verification_status === 'confirmed' ? 'alert-success border-success' : 'alert-warning border-warning'"
                        >
                          <div class="d-flex align-items-center gap-2">
                            <span
                              class="badge d-inline-flex align-items-center gap-1"
                              :class="aiRemediationData.verification_status === 'confirmed' ? 'bg-success text-success-fg' : 'bg-warning text-warning-fg'"
                            >
                              <svg v-if="aiRemediationData.verification_status === 'confirmed'" xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="14" height="14" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M11.46 20.846a12 12 0 0 1 -7.96 -14.846a12 12 0 0 0 8.5 -3a12 12 0 0 0 8.5 3a12 12 0 0 1 -.09 7.06" /><path d="M15 19l2 2l4 -4" /></svg>
                              <svg v-else xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="14" height="14" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 9v4" /><path d="M10.363 3.591l-8.106 13.534a1.914 1.914 0 0 0 1.636 2.871h16.214a1.914 1.914 0 0 0 1.636 -2.87l-8.106 -13.536a1.914 1.914 0 0 0 -3.274 0z" /><path d="M12 16h.01" /></svg>
                              <span>{{ aiRemediationData.verification_status === 'confirmed' ? 'DUAL-AGENT CONFIRMED' : 'NEEDS VALIDATION' }}</span>
                            </span>
                            <span class="text-body fw-medium">
                              {{ aiRemediationData.verifier_rationale || (aiRemediationData.verification_status === 'confirmed' ? 'Celah keamanan terverifikasi nyata dan lolos uji sanggah Verifier Blue Team.' : 'Memerlukan validasi konfigurasi lingkungan atau arsitektur sistem.') }}
                            </span>
                          </div>
                          <span class="badge bg-secondary-lt font-monospace text-secondary" style="font-size: 0.72rem;">
                            Hunter vs Verifier Consensus
                          </span>
                        </div>

                        <!-- NeuroLink Synaptic Cognitive Banner -->
                        <div v-if="aiRemediationData.neurolink_memory_applied" class="alert alert-purple py-2 px-3 mb-0 small border-start border-3 border-purple d-flex align-items-center justify-content-between flex-wrap gap-2">
                          <div class="d-flex align-items-center gap-2">
                            <span class="badge bg-purple text-purple-fg d-inline-flex align-items-center gap-1">
                              <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="14" height="14" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 3c1.918 0 3.52 1.35 3.91 3.151a4 4 0 0 1 2.09 7.723l0 7.126h-12v-7.126a4 4 0 0 1 2.09 -7.723a4.01 4.01 0 0 1 3.91 -3.151z" /><path d="M6.16 13.84a4 4 0 0 0 5.84 0" /></svg>
                              NeuroLink Memory
                            </span>
                            <span class="text-body fw-medium">
                              Rekomendasi ini diperkuat oleh memori sinaptik terverifikasi (<strong>#{{ aiRemediationData.neurolink_synapses?.[0]?.synapse_code }}</strong>).
                            </span>
                          </div>
                          <span class="badge bg-success-lt text-success fw-bold font-monospace">
                            Bobot Akurasi {{ ((aiRemediationData.neurolink_synapses?.[0]?.accuracy_weight || 1) * 20).toFixed(0) }}% ({{ aiRemediationData.neurolink_synapses?.[0]?.usage_count || 1 }}x Digunakan)
                          </span>
                        </div>

                        <!-- Summary & Cause -->
                        <div v-if="aiRemediationData.summary" class="text-body small lh-base">
                          <div class="fw-bold text-reset mb-1 d-flex align-items-center gap-1">
                            <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs text-primary" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M3 12a9 9 0 1 0 18 0a9 9 0 0 0 -18 0" /><path d="M12 9h.01" /><path d="M11 12h1v4h1" /></svg>
                            <span>Analisis & Diagnosa Celah Keamanan:</span>
                          </div>
                          <p class="mb-2 text-secondary" style="line-height: 1.6;">{{ aiRemediationData.summary }}</p>
                          <div v-if="aiRemediationData.cause" class="text-muted fst-italic ps-2 border-start border-2 border-primary-subtle">
                            <strong>Akar Masalah:</strong> {{ aiRemediationData.cause }}
                          </div>
                        </div>

                        <!-- Attack Vector / Skenario Eksploitasi -->
                        <div v-if="aiRemediationData.attack_vector" class="alert alert-warning py-2 px-3 mb-0 small">
                          <div class="fw-bold text-warning-emphasis d-flex align-items-center gap-1 mb-1">
                            <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 9v4" /><path d="M10.363 3.591l-8.106 13.534a1.914 1.914 0 0 0 1.636 2.871h16.214a1.914 1.914 0 0 0 1.636 -2.871l-8.106 -13.534a1.914 1.914 0 0 0 -3.274 0z" /><path d="M12 16h.01" /></svg>
                            <span>Vektor Serangan & Skenario Eksploitasi:</span>
                          </div>
                          <div class="text-secondary" style="white-space: pre-line; line-height: 1.5;">{{ aiRemediationData.attack_vector }}</div>
                        </div>

                        <!-- Business Impact -->
                        <div v-if="aiRemediationData.business_impact" class="text-secondary small">
                          <strong class="text-danger-emphasis">Dampak Bisnis & Kepatuhan:</strong> {{ aiRemediationData.business_impact }}
                        </div>

                        <!-- Code Patch with Copy Button -->
                        <div v-if="aiRemediationData.code_diff || aiRemediationData.secure_code">
                          <div class="d-flex align-items-center justify-content-between mb-1">
                            <div class="text-secondary fw-bold small d-flex align-items-center gap-1">
                              <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs text-success" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M7 8l-4 4l4 4" /><path d="M17 8l4 4l-4 4" /><path d="M14 4l-4 16" /></svg>
                              <span>Rekomendasi Perbaikan Kode (Remediation Patch):</span>
                            </div>
                            <button
                              type="button"
                              class="btn btn-sm btn-secondary py-0 px-2"
                              style="font-size: 0.75rem;"
                              @click="copyCodePatch(aiRemediationData.secure_code || aiRemediationData.code_diff)"
                            >
                              <svg v-if="!copiedPatch" xmlns="http://www.w3.org/2000/svg" class="icon icon-xs me-1" width="14" height="14" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M8 8m0 2a2 2 0 0 1 2 -2h8a2 2 0 0 1 2 2v8a2 2 0 0 1 -2 2h-8a2 2 0 0 1 -2 -2z" /><path d="M16 8v-2a2 2 0 0 0 -2 -2h-8a2 2 0 0 0 -2 2v8a2 2 0 0 0 2 2h2" /></svg>
                              <svg v-else xmlns="http://www.w3.org/2000/svg" class="icon icon-xs text-success me-1" width="14" height="14" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M5 12l5 5l10 -10" /></svg>
                              <span>{{ copiedPatch ? 'Tersalin!' : 'Salin Patch' }}</span>
                            </button>
                          </div>
                          <pre class="bg-dark text-light p-3 rounded font-monospace small mb-0 overflow-auto border border-secondary" style="max-height: 280px; line-height: 1.45;"><code>{{ aiRemediationData.code_diff || aiRemediationData.secure_code }}</code></pre>
                        </div>

                        <!-- Mitigation Checklist -->
                        <div v-if="aiRemediationData.mitigation_checklist?.length" class="border rounded p-3 bg-body-tertiary">
                          <div class="text-primary fw-bold small mb-2 d-flex align-items-center gap-1">
                            <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-xs text-success" width="16" height="16" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M9 11l3 3l8 -8" /><path d="M20 12v6a2 2 0 0 1 -2 2h-12a2 2 0 0 1 -2 -2v-12a2 2 0 0 1 2 -2h9" /></svg>
                            <span>Checklist Langkah Mitigasi Terstruktur:</span>
                          </div>
                          <ul class="list-unstyled mb-0 small text-secondary d-flex flex-column gap-2">
                            <li v-for="(step, sIdx) in aiRemediationData.mitigation_checklist" :key="sIdx" class="d-flex align-items-start gap-2">
                              <span class="badge bg-success text-success-fg px-1 py-0 flex-shrink-0 mt-1" style="font-size: 0.65rem;">{{ sIdx + 1 }}</span>
                              <span style="line-height: 1.4;">{{ step }}</span>
                            </li>
                          </ul>
                        </div>

                        <!-- Verification Command -->
                        <div v-if="aiRemediationData.verification_command" class="border rounded p-2 bg-dark text-light small font-monospace d-flex align-items-center justify-content-between gap-2">
                          <div class="d-flex align-items-center gap-2 overflow-auto">
                            <span class="text-success fw-bold">$</span>
                            <span class="text-warning-emphasis text-nowrap">{{ aiRemediationData.verification_command }}</span>
                          </div>
                          <button
                            type="button"
                            class="btn btn-sm btn-dark py-0 px-2 flex-shrink-0 text-white-50"
                            style="font-size: 0.7rem;"
                            @click="copyCodePatch(aiRemediationData.verification_command)"
                          >
                            Salin Perintah
                          </button>
                        </div>

                        <!-- Compliance & Standards -->
                        <div class="d-flex align-items-center justify-content-between flex-wrap gap-2 pt-1 border-top border-secondary-subtle">
                          <div class="d-flex align-items-center gap-2 flex-wrap small">
                            <span v-if="aiRemediationData.cwe" class="badge bg-secondary-lt font-monospace">{{ aiRemediationData.cwe }}</span>
                            <span v-if="aiRemediationData.owasp" class="badge bg-secondary-lt font-monospace">{{ aiRemediationData.owasp }}</span>
                            <span v-if="aiRemediationData.cvss_score" class="badge bg-danger-lt font-monospace">CVSS {{ aiRemediationData.cvss_score }}</span>
                          </div>
                          <div v-if="aiRemediationData.disclaimer" class="text-muted" style="font-size: 0.7rem;">
                            {{ aiRemediationData.disclaimer }}
                          </div>
                        </div>
                      </div>

                      <!-- Fallback empty state -->
                      <div v-else class="text-secondary small py-2">
                        Panduan mitigasi belum tersedia untuk jenis temuan ini.
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
            </template>
          </div>

          <div class="modal-footer d-flex justify-content-between align-items-center py-2">
            <div class="text-secondary small">
              Menampilkan <strong>{{ filteredFindings.length }}</strong> temuan celah keamanan
            </div>
            <button type="button" class="btn btn-secondary px-4" @click="closeDetailModal">
              Tutup
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- ========================================================= -->
    <!-- MODAL KONFIRMASI RERUN                                    -->
    <!-- ========================================================= -->
    <div
      v-if="rerunConfirmRequest"
      class="modal modal-blur fade show d-block"
      tabindex="-1"
      style="background-color: rgba(0, 0, 0, 0.65); z-index: 1060;"
      @click.self="closeRerunModal"
    >
      <div class="modal-dialog modal-sm modal-dialog-centered" role="document">
        <div class="modal-content shadow-lg border-0">
          <button type="button" class="btn-close" aria-label="Close" @click="closeRerunModal"></button>
          <div class="modal-status bg-primary"></div>
          <div class="modal-body text-center py-4">
            <div class="avatar avatar-lg bg-primary-lt rounded-circle mx-auto mb-3 shadow-sm">
              <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-lg text-primary" width="28" height="28" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M20 11a8.1 8.1 0 0 0 -15.5 -2m-.5 -4v4h4" /><path d="M4 13a8.1 8.1 0 0 0 15.5 2m.5 4v-4h-4" /></svg>
            </div>
            <h3 class="modal-title mb-1">Rerun Pemindaian Mandiri?</h3>
            <div class="text-secondary small mb-3">
              Pekerjaan akan didaftarkan kembali ke sandbox antrean dengan profil dan target aset yang sama.
            </div>

            <div class="card card-sm bg-body text-start border mb-0">
              <div class="card-body p-3">
                <div class="d-flex justify-content-between align-items-center mb-2 pb-1 border-bottom">
                  <span class="text-secondary small">Kode Scan:</span>
                  <span class="font-monospace fw-bold small text-primary">#{{ rerunConfirmRequest.code }}</span>
                </div>
                <div class="d-flex justify-content-between align-items-center mb-2 pb-1 border-bottom">
                  <span class="text-secondary small">Proyek:</span>
                  <span class="fw-medium small text-truncate" style="max-width: 170px;">{{ rerunConfirmRequest.project?.name || '-' }}</span>
                </div>
                <div class="d-flex justify-content-between align-items-center">
                  <span class="text-secondary small">Target:</span>
                  <span class="fw-medium small font-monospace text-truncate" style="max-width: 170px;">{{ rerunConfirmRequest.repository?.name || rerunConfirmRequest.target?.name || '-' }}</span>
                </div>
              </div>
            </div>
          </div>
          <div class="modal-footer bg-transparent border-top-0 pt-0">
            <div class="w-100">
              <div class="row g-2">
                <div class="col-6">
                  <button
                    type="button"
                    class="btn btn-secondary w-100"
                    :disabled="isRerunningId !== null"
                    @click="closeRerunModal"
                  >
                    Batal
                  </button>
                </div>
                <div class="col-6">
                  <button
                    type="button"
                    class="btn btn-primary w-100"
                    :disabled="isRerunningId !== null"
                    @click="confirmAndExecuteRerun"
                  >
                    <svg
                      v-if="isRerunningId !== null"
                      xmlns="http://www.w3.org/2000/svg"
                      class="icon animate-spin me-1"
                      width="18"
                      height="18"
                      viewBox="0 0 24 24"
                      stroke-width="2"
                      stroke="currentColor"
                      fill="none"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                    >
                      <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                      <path d="M20 11a8.1 8.1 0 0 0 -15.5 -2m-.5 -4v4h4" />
                      <path d="M4 13a8.1 8.1 0 0 0 15.5 2m.5 4v-4h-4" />
                    </svg>
                    <span>{{ isRerunningId !== null ? 'Memproses...' : 'Ya, Rerun' }}</span>
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- ========================================================= -->
    <!-- MODAL KONFIRMASI PEMBATALAN SCAN                          -->
    <!-- ========================================================= -->
    <div
      v-if="cancelConfirmRequest"
      class="modal modal-blur fade show d-block"
      tabindex="-1"
      style="background-color: rgba(0, 0, 0, 0.65); z-index: 1060;"
      @click.self="closeCancelModal"
    >
      <div class="modal-dialog modal-sm modal-dialog-centered" role="document">
        <div class="modal-content shadow-lg border-0">
          <button type="button" class="btn-close" aria-label="Close" @click="closeCancelModal"></button>
          <div class="modal-status bg-danger"></div>
          <div class="modal-body text-center py-4">
            <div class="avatar avatar-lg bg-danger-lt rounded-circle mx-auto mb-3 shadow-sm">
              <svg xmlns="http://www.w3.org/2000/svg" class="icon icon-lg text-danger" width="28" height="28" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" fill="none" stroke-linecap="round" stroke-linejoin="round"><path stroke="none" d="M0 0h24v24H0z" fill="none"/><path d="M12 9v4" /><path d="M10.363 3.591l-8.106 13.534a1.914 1.914 0 0 0 1.636 2.871h16.214a1.914 1.914 0 0 0 1.636 -2.87l-8.106 -13.536a1.914 1.914 0 0 0 -3.274 0z" /><path d="M12 16h.01" /></svg>
            </div>
            <h3 class="modal-title mb-1 text-danger">Batalkan Pemindaian?</h3>
            <div class="text-secondary small mb-3">
              Proses pemindaian yang sedang berjalan akan dihentikan dan seluruh eksekutor mesin akan dibatalkan.
            </div>

            <div class="card card-sm bg-body text-start border mb-0">
              <div class="card-body p-3">
                <div class="d-flex justify-content-between align-items-center mb-2 pb-1 border-bottom">
                  <span class="text-secondary small">Kode Scan:</span>
                  <span class="font-monospace fw-bold small text-danger">#{{ cancelConfirmRequest.code }}</span>
                </div>
                <div class="d-flex justify-content-between align-items-center mb-2 pb-1 border-bottom">
                  <span class="text-secondary small">Proyek:</span>
                  <span class="fw-medium small text-truncate" style="max-width: 170px;">{{ cancelConfirmRequest.project?.name || '-' }}</span>
                </div>
                <div class="d-flex justify-content-between align-items-center">
                  <span class="text-secondary small">Target:</span>
                  <span class="fw-medium small font-monospace text-truncate" style="max-width: 170px;">{{ cancelConfirmRequest.repository?.name || cancelConfirmRequest.target?.name || '-' }}</span>
                </div>
              </div>
            </div>
          </div>
          <div class="modal-footer bg-transparent border-top-0 pt-0">
            <div class="w-100">
              <div class="row g-2">
                <div class="col-6">
                  <button
                    type="button"
                    class="btn btn-secondary w-100"
                    :disabled="isCancellingId !== null"
                    @click="closeCancelModal"
                  >
                    Batal
                  </button>
                </div>
                <div class="col-6">
                  <button
                    type="button"
                    class="btn btn-danger w-100"
                    :disabled="isCancellingId !== null"
                    @click="confirmAndExecuteCancel"
                  >
                    <svg
                      v-if="isCancellingId !== null"
                      xmlns="http://www.w3.org/2000/svg"
                      class="icon animate-spin me-1"
                      width="18"
                      height="18"
                      viewBox="0 0 24 24"
                      stroke-width="2"
                      stroke="currentColor"
                      fill="none"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                    >
                      <path stroke="none" d="M0 0h24v24H0z" fill="none"/>
                      <path d="M20 11a8.1 8.1 0 0 0 -15.5 -2m-.5 -4v4h4" />
                      <path d="M4 13a8.1 8.1 0 0 0 15.5 2m.5 4v-4h-4" />
                    </svg>
                    <span>{{ isCancellingId !== null ? 'Membatalkan...' : 'Ya, Hentikan' }}</span>
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Modal Konfirmasi Tolak Pengajuan Scan (Admin Only) -->
    <div
      v-if="rejectModalJob"
      class="modal modal-blur fade show d-block"
      tabindex="-1"
      role="dialog"
      style="background: rgba(0, 0, 0, 0.5);"
      @click.self="rejectModalJob = null"
    >
      <div class="modal-dialog modal-dialog-centered" role="document">
        <div class="modal-content border-0 shadow-lg">
          <div class="modal-header bg-danger text-white py-3">
            <h5 class="modal-title fw-bold">Tolak Pengajuan Pemindaian</h5>
            <button type="button" class="btn-close btn-close-white" @click="rejectModalJob = null"></button>
          </div>
          <div class="modal-body">
            <p class="mb-2">Anda akan menolak pengajuan scan untuk proyek <strong>{{ rejectModalJob.project?.name }}</strong> ({{ rejectModalJob.code }}).</p>
            <div class="mb-3">
              <label class="form-label required">Alasan Penolakan</label>
              <textarea
                v-model="rejectReasonInput"
                class="form-control"
                rows="3"
                placeholder="Contoh: Target berada di luar cakupan otorisasi pengujian organisasi atau URL tidak dapat diakses."
              ></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button type="button" class="btn btn-secondary" @click="rejectModalJob = null">Batal</button>
            <button
              type="button"
              class="btn btn-danger d-inline-flex align-items-center gap-2"
              :disabled="isSubmittingReject"
              @click="submitRejectScanRequest"
            >
              <span v-if="isSubmittingReject" class="spinner-border spinner-border-sm"></span>
              <span>Konfirmasi Tolak Scan</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.animate-spin {
  animation: spin 1s linear infinite;
}

/* Transitions */
.animate-fade-in {
  animation: fadeIn 0.2s ease-in-out;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(4px); }
  to { opacity: 1; transform: translateY(0); }
}

.toast-slide-enter-active,
.toast-slide-leave-active {
  transition: all 0.28s cubic-bezier(0.16, 1, 0.3, 1);
}

.toast-slide-enter-from {
  opacity: 0;
  transform: translateY(-16px) scale(0.96);
}

.toast-slide-leave-to {
  opacity: 0;
  transform: translateY(-12px) scale(0.96);
}

/* Asset Select Card */
.asset-select-card {
  transition: all 0.2s ease;
  user-select: none;
}

.asset-select-card:hover {
  transform: translateY(-2px);
  border-color: var(--tblr-primary) !important;
  box-shadow: 0 4px 12px rgba(var(--tblr-primary-rgb), 0.15) !important;
}

/* Restyled Search Bar */
.search-box-wrapper {
  display: flex;
  align-items: center;
}

.modern-search-input {
  width: 270px;
  border-radius: 8px;
  padding-right: 34px;
  background-color: rgba(var(--tblr-body-bg-rgb), 0.7);
  font-size: 0.825rem;
  border: 1px solid var(--tblr-border-color);
}

.modern-search-input:focus {
  border-color: var(--tblr-primary);
  background-color: var(--tblr-bg-surface);
  box-shadow: 0 0 0 3px rgba(var(--tblr-primary-rgb), 0.18);
}

.search-clear-btn {
  position: absolute;
  right: 8px;
  top: 50%;
  transform: translateY(-50%);
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: rgba(var(--tblr-body-color-rgb), 0.1);
  z-index: 5;
  transition: all 0.15s ease;
}

.search-clear-btn:hover {
  background: rgba(214, 57, 57, 0.2);
  color: var(--tblr-danger) !important;
}

/* Scan Job Clickable Row */
.scan-job-row {
  cursor: pointer;
  transition: background-color 0.15s ease;
}

.scan-job-row:hover > td {
  background-color: rgba(var(--tblr-primary-rgb), 0.05);
}

.scan-job-row.table-active > td {
  background-color: rgba(var(--tblr-primary-rgb), 0.08);
}

.scan-job-row td:first-child .btn,
.scan-job-row td:first-child .btn svg {
  color: #ffffff !important;
  stroke: #ffffff !important;
}

/* Prevent Tabler modal-content .btn-close override from breaking inner close buttons */
.modal-body .btn-close {
  position: static !important;
  width: 1em !important;
  height: 1em !important;
  margin: 0 !important;
  padding: 0.25em !important;
}
</style>

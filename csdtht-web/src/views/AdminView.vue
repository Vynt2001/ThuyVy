<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  checkAuth,
  loginAdmin,
  logoutAdmin,
  fetchContent,
  saveContent,
  uploadBanner,
  deleteBanner,
  uploadImage,
  deleteImage
} from '../utils/api'
import { compressImageFile } from '../utils/imageCompress'

const checkingAuth = ref(true)
const authenticated = ref(false)
const password = ref('')
const loginError = ref('')
const loggingIn = ref(false)

const activeTab = ref('general')
const form = ref(null)
const loadingData = ref(false)

const saveState = ref('idle') // idle | saving | success | error
const saveMessage = ref('')

// Banner editor & preview state
const defaultBannerConfig = () => ({
  posX: 50,
  posY: 42,
  zoom: 100,
  overlay: 65,
  height: 'normal'
})

const bannerDraftFile = ref(null)
const bannerPreviewUrl = ref('')
const bannerDraftConfig = ref(defaultBannerConfig())
const bannerPreviewMode = ref('desktop') // desktop | mobile
const bannerDirty = ref(false)
const savingBanner = ref(false)
const bannerStatus = ref('')
const bannerError = ref('')
const bannerInput = ref(null)

const effectiveBannerUrl = computed(() => {
  return bannerPreviewUrl.value || form.value?.bannerImage || ''
})

const previewImgStyle = computed(() => {
  const { posX, posY, zoom } = bannerDraftConfig.value
  return {
    objectPosition: `${posX}% ${posY}%`,
    transform: zoom > 100 ? `scale(${zoom / 100})` : undefined,
    transformOrigin: `${posX}% ${posY}%`
  }
})

const previewOverlayStyle = computed(() => {
  const o = bannerDraftConfig.value.overlay / 100
  const bottom = Math.min(0.95, o + 0.18).toFixed(2)
  const mid = (o * 0.55).toFixed(2)
  const top = (o * 0.14).toFixed(2)
  return {
    background: `linear-gradient(to top, rgba(2,6,23,${bottom}) 0%, rgba(2,6,23,${mid}) 48%, rgba(2,6,23,${top}) 100%)`
  }
})

const previewHeightClass = computed(() => {
  const h = bannerDraftConfig.value.height
  if (bannerPreviewMode.value === 'mobile') {
    if (h === 'compact') return 'min-h-[260px]'
    if (h === 'tall') return 'min-h-[380px]'
    return 'min-h-[320px]'
  }
  if (h === 'compact') return 'min-h-[280px]'
  if (h === 'tall') return 'min-h-[430px]'
  return 'min-h-[350px]'
})

// Upload state
const uploadCaption = ref('')
const uploading = ref(false)
const uploadError = ref('')
const fileInput = ref(null)

// Delete confirmation modal
const pendingDeleteImage = ref(null)
const deletingImage = ref(false)

const tabs = [
  { id: 'general', label: 'Thông tin chung' },
  { id: 'programs', label: 'Chương trình học' },
  { id: 'facilities', label: 'Cơ sở vật chất' },
  { id: 'gallery', label: 'Hình ảnh' }
]

async function loadAdminData() {
  loadingData.value = true
  try {
    const data = await fetchContent()
    form.value = {
      ...data,
      bannerConfig: {
        ...defaultBannerConfig(),
        ...(data.bannerConfig || {})
      },
      programs: (data.programs || []).map((p) => ({
        ...p,
        items: [...(p.items || [])]
      })),
      facilities: [...(data.facilities || [])],
      gallery: [...(data.gallery || [])].sort((a, b) => (a.order ?? 0) - (b.order ?? 0))
    }
    syncBannerDraftFromForm()
  } catch (err) {
    saveState.value = 'error'
    saveMessage.value = err.message || 'Không thể tải dữ liệu quản trị.'
  } finally {
    loadingData.value = false
  }
}

onMounted(async () => {
  document.title = 'Quản trị – Cơ sở Dạy Thêm Thúy Vy'
  try {
    const res = await checkAuth()
    authenticated.value = Boolean(res?.authenticated)
    if (authenticated.value) {
      await loadAdminData()
    }
  } catch {
    authenticated.value = false
  } finally {
    checkingAuth.value = false
  }
})

async function handleLogin() {
  loginError.value = ''
  if (!password.value) {
    loginError.value = 'Vui lòng nhập mật khẩu quản trị.'
    return
  }
  loggingIn.value = true
  try {
    await loginAdmin(password.value)
    password.value = ''
    authenticated.value = true
    await loadAdminData()
  } catch (err) {
    loginError.value = err.message || 'Đăng nhập thất bại.'
  } finally {
    loggingIn.value = false
  }
}

async function handleLogout() {
  try {
    await logoutAdmin()
  } finally {
    authenticated.value = false
    form.value = null
    saveState.value = 'idle'
    saveMessage.value = ''
  }
}

async function handleSave() {
  if (!form.value) return
  saveState.value = 'saving'
  saveMessage.value = 'Đang lưu...'

  try {
    if (bannerDraftFile.value) {
      const { blob, filename } = await compressImageFile(bannerDraftFile.value, 1600, 0.85)
      const res = await uploadBanner(blob, filename)
      form.value.bannerImage = res.bannerImage
    }

    // Normalize gallery order and include latest banner adjustments before saving
    const payload = {
      ...form.value,
      bannerConfig: { ...bannerDraftConfig.value },
      programs: form.value.programs.map((p) => ({
        ...p,
        items: p.items.map((x) => x.trim()).filter(Boolean)
      })),
      facilities: form.value.facilities.map((x) => x.trim()).filter(Boolean),
      gallery: form.value.gallery.map((img, idx) => ({
        ...img,
        order: idx
      }))
    }

    const saved = await saveContent(payload)
    form.value = {
      ...saved,
      bannerConfig: {
        ...defaultBannerConfig(),
        ...(saved.bannerConfig || {})
      }
    }
    syncBannerDraftFromForm()
    saveState.value = 'success'
    saveMessage.value = 'Đã lưu thành công!'
    setTimeout(() => {
      if (saveState.value === 'success') {
        saveState.value = 'idle'
        saveMessage.value = ''
      }
    }, 3500)
  } catch (err) {
    if (err.status === 401) {
      authenticated.value = false
      form.value = null
      loginError.value = 'Phiên đăng nhập đã hết hạn. Vui lòng đăng nhập lại.'
      return
    }
    saveState.value = 'error'
    saveMessage.value = err.message || 'Có lỗi xảy ra khi lưu.'
  }
}

// Program helpers
function addProgram() {
  form.value.programs.push({
    id: 'prog-' + Date.now(),
    title: '',
    gradeRange: '',
    items: ['']
  })
}

function removeProgram(idx) {
  form.value.programs.splice(idx, 1)
}

function addProgramItem(progIdx) {
  form.value.programs[progIdx].items.push('')
}

function removeProgramItem(progIdx, itemIdx) {
  form.value.programs[progIdx].items.splice(itemIdx, 1)
}

// Facilities helpers
function addFacility() {
  form.value.facilities.push('')
}

function removeFacility(idx) {
  form.value.facilities.splice(idx, 1)
}

onUnmounted(() => {
  if (bannerPreviewUrl.value) {
    URL.revokeObjectURL(bannerPreviewUrl.value)
  }
})

// Banner helpers
function syncBannerDraftFromForm() {
  if (bannerPreviewUrl.value) {
    URL.revokeObjectURL(bannerPreviewUrl.value)
    bannerPreviewUrl.value = ''
  }
  bannerDraftFile.value = null
  bannerDraftConfig.value = {
    ...defaultBannerConfig(),
    ...(form.value?.bannerConfig || {})
  }
  bannerDirty.value = false
  if (bannerInput.value) bannerInput.value.value = ''
}

function handleBannerSelect(event) {
  const file = event.target.files?.[0]
  if (!file) return

  bannerError.value = ''
  bannerStatus.value = ''
  if (bannerPreviewUrl.value) {
    URL.revokeObjectURL(bannerPreviewUrl.value)
  }
  bannerDraftFile.value = file
  bannerPreviewUrl.value = URL.createObjectURL(file)
  bannerDirty.value = true
}

function markBannerDirty() {
  bannerDirty.value = true
  bannerStatus.value = ''
  bannerError.value = ''
}

function resetBannerAdjustments() {
  bannerDraftConfig.value = defaultBannerConfig()
  bannerDirty.value = true
  bannerStatus.value = ''
}

function cancelBannerEdits() {
  syncBannerDraftFromForm()
  bannerError.value = ''
  bannerStatus.value = ''
}

async function handleSaveBanner() {
  if (!form.value) return
  bannerError.value = ''
  bannerStatus.value = ''
  savingBanner.value = true
  try {
    if (bannerDraftFile.value) {
      const { blob, filename } = await compressImageFile(bannerDraftFile.value, 1600, 0.85)
      const res = await uploadBanner(blob, filename)
      form.value.bannerImage = res.bannerImage
    }

    const updatedPayload = {
      ...form.value,
      bannerConfig: { ...bannerDraftConfig.value }
    }
    const saved = await saveContent(updatedPayload)
    form.value = {
      ...saved,
      bannerConfig: {
        ...defaultBannerConfig(),
        ...(saved.bannerConfig || {})
      }
    }
    syncBannerDraftFromForm()
    bannerStatus.value = 'Đã lưu ảnh và cấu hình banner thành công!'
    setTimeout(() => {
      if (bannerStatus.value) bannerStatus.value = ''
    }, 3500)
  } catch (err) {
    if (err.status === 401) {
      authenticated.value = false
      form.value = null
      loginError.value = 'Phiên đăng nhập đã hết hạn. Vui lòng đăng nhập lại.'
      return
    }
    bannerError.value = err.message || 'Không thể lưu banner.'
  } finally {
    savingBanner.value = false
  }
}

async function handleRemoveBanner() {
  if (!form.value?.bannerImage && !bannerDraftFile.value) return
  if (!window.confirm('Xóa ảnh banner và quay lại nền xanh mặc định?')) return
  bannerError.value = ''
  bannerStatus.value = ''
  savingBanner.value = true
  try {
    if (form.value?.bannerImage) {
      await deleteBanner()
      form.value.bannerImage = ''
    }
    syncBannerDraftFromForm()
    bannerStatus.value = 'Đã xóa ảnh banner.'
  } catch (err) {
    bannerError.value = err.message || 'Không thể xóa ảnh banner.'
  } finally {
    savingBanner.value = false
  }
}

// Gallery helpers
async function handleFileSelect(event) {
  const file = event.target.files?.[0]
  if (!file) return

  uploadError.value = ''
  uploading.value = true
  try {
    const { blob, filename } = await compressImageFile(file, 1280, 0.82)
    const added = await uploadImage(blob, filename, uploadCaption.value.trim())
    form.value.gallery.push(added)
    uploadCaption.value = ''
    if (fileInput.value) fileInput.value.value = ''
  } catch (err) {
    if (err.status === 401) {
      authenticated.value = false
      form.value = null
      loginError.value = 'Phiên đăng nhập đã hết hạn. Vui lòng đăng nhập lại.'
      return
    }
    uploadError.value = err.message || 'Không thể tải ảnh lên.'
  } finally {
    uploading.value = false
  }
}

function moveImage(idx, delta) {
  const targetIdx = idx + delta
  if (targetIdx < 0 || targetIdx >= form.value.gallery.length) return
  const list = form.value.gallery
  const [moved] = list.splice(idx, 1)
  list.splice(targetIdx, 0, moved)
  list.forEach((img, i) => {
    img.order = i
  })
}

function setCoverImage(id) {
  form.value.gallery.forEach((img) => {
    img.isCover = img.id === id
  })
}

function askDeleteImage(img) {
  pendingDeleteImage.value = img
}

async function confirmDeleteImage() {
  if (!pendingDeleteImage.value) return
  deletingImage.value = true
  try {
    await deleteImage(pendingDeleteImage.value.id)
    form.value.gallery = form.value.gallery.filter((x) => x.id !== pendingDeleteImage.value.id)
    if (form.value.gallery.length > 0 && !form.value.gallery.some((x) => x.isCover)) {
      form.value.gallery[0].isCover = true
    }
    pendingDeleteImage.value = null
  } catch (err) {
    uploadError.value = err.message || 'Không thể xóa ảnh.'
  } finally {
    deletingImage.value = false
  }
}
</script>

<template>
  <div class="min-h-screen bg-[#f6f8fb] text-slate-800">
    <!-- Checking Session -->
    <div v-if="checkingAuth" class="min-h-screen flex items-center justify-center p-6">
      <div class="w-9 h-9 border-4 border-[#0b63b8] border-t-transparent rounded-full animate-spin"></div>
    </div>

    <!-- LOGIN SCREEN -->
    <div v-else-if="!authenticated" class="min-h-screen flex items-center justify-center p-4">
      <div class="max-w-md w-full bg-white rounded-2xl border border-slate-200 shadow-sm p-6 sm:p-8">
        <div class="text-center mb-6">
          <div class="w-12 h-12 rounded-2xl bg-[#0b63b8] text-white flex items-center justify-center mx-auto mb-3">
            <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
            </svg>
          </div>
          <h1 class="text-xl font-extrabold text-slate-900">Đăng nhập quản trị</h1>
          <p class="text-slate-500 text-sm mt-1">
            Cơ sở Dạy Thêm – Học Thêm Thúy Vy
          </p>
        </div>

        <form class="space-y-4" @submit.prevent="handleLogin">
          <div>
            <label for="admin-password" class="block text-sm font-semibold text-slate-700 mb-1.5">
              Mật khẩu quản trị
            </label>
            <input
              id="admin-password"
              v-model="password"
              type="password"
              autocomplete="current-password"
              placeholder="Nhập mật khẩu..."
              class="w-full px-4 py-3 rounded-xl border border-slate-300 focus:border-[#0b63b8] focus:ring-2 focus:ring-[#0b63b8]/20 outline-none text-base"
            />
          </div>

          <p v-if="loginError" class="text-sm font-medium text-[#c92a2a] bg-red-50 border border-red-200 rounded-xl px-3.5 py-2.5">
            {{ loginError }}
          </p>

          <button
            type="submit"
            :disabled="loggingIn"
            class="w-full py-3 rounded-xl bg-[#0b63b8] text-white font-bold text-base hover:bg-[#084b8c] disabled:opacity-60 transition"
          >
            {{ loggingIn ? 'Đang đăng nhập...' : 'Đăng nhập' }}
          </button>
        </form>

        <div class="mt-6 text-center">
          <router-link to="/" class="text-sm font-medium text-slate-500 hover:text-[#0b63b8]">
            &larr; Quay lại trang chủ
          </router-link>
        </div>
      </div>
    </div>

    <!-- ADMIN DASHBOARD -->
    <div v-else class="pb-28">
      <!-- Top Bar -->
      <header class="sticky top-0 z-30 bg-white border-b border-slate-200 shadow-xs">
        <div class="max-w-4xl mx-auto px-4 py-3 flex flex-wrap items-center justify-between gap-3">
          <div>
            <h1 class="text-lg font-extrabold text-[#084b8c]">Quản trị Website</h1>
            <p class="text-xs text-slate-500">Chỉnh sửa nội dung và hình ảnh cơ sở</p>
          </div>
          <div class="flex items-center gap-2">
            <a
              href="/"
              target="_blank"
              rel="noopener noreferrer"
              class="px-3.5 py-2 rounded-xl bg-blue-50 text-[#0b63b8] font-semibold text-sm hover:bg-blue-100 transition"
            >
              Xem trang web
            </a>
            <button
              type="button"
              class="px-3.5 py-2 rounded-xl border border-slate-300 text-slate-700 font-semibold text-sm hover:bg-slate-100 transition"
              @click="handleLogout"
            >
              Đăng xuất
            </button>
          </div>
        </div>

        <!-- Tabs -->
        <div class="max-w-4xl mx-auto px-4 flex gap-1 overflow-x-auto border-t border-slate-100">
          <button
            v-for="tab in tabs"
            :key="tab.id"
            type="button"
            class="px-4 py-2.5 text-sm font-bold whitespace-nowrap border-b-2 transition"
            :class="
              activeTab === tab.id
                ? 'border-[#0b63b8] text-[#0b63b8]'
                : 'border-transparent text-slate-500 hover:text-slate-800'
            "
            @click="activeTab = tab.id"
          >
            {{ tab.label }}
          </button>
        </div>
      </header>

      <main class="max-w-4xl mx-auto px-4 py-6">
        <div v-if="loadingData || !form" class="py-12 text-center text-slate-500">
          Đang tải dữ liệu...
        </div>

        <template v-else>
          <!-- TAB 1: GENERAL & CONTACT -->
          <section v-show="activeTab === 'general'" class="bg-white rounded-2xl border border-slate-200 shadow-sm p-5 sm:p-6 space-y-5">
            <h2 class="text-lg font-bold text-slate-900">Thông tin chung &amp; Liên hệ</h2>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="sm:col-span-2">
                <label class="block text-sm font-semibold text-slate-700 mb-1">Tên cơ sở</label>
                <input v-model="form.siteName" type="text" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none" />
              </div>

              <div class="sm:col-span-2">
                <label class="block text-sm font-semibold text-slate-700 mb-1">Địa chỉ</label>
                <input v-model="form.address" type="text" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none" />
              </div>

              <div>
                <label class="block text-sm font-semibold text-slate-700 mb-1">Khẩu hiệu (Badge)</label>
                <input v-model="form.badge" type="text" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none" />
              </div>

              <div>
                <label class="block text-sm font-semibold text-slate-700 mb-1">Link Zalo</label>
                <input v-model="form.zaloUrl" type="url" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none" />
              </div>

              <div>
                <label class="block text-sm font-semibold text-slate-700 mb-1">Số điện thoại 1 (Chính)</label>
                <input v-model="form.phone1" type="text" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none" />
              </div>

              <div>
                <label class="block text-sm font-semibold text-slate-700 mb-1">Số điện thoại 2 (Phụ)</label>
                <input v-model="form.phone2" type="text" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none" />
              </div>

              <div class="sm:col-span-2">
                <label class="block text-sm font-semibold text-slate-700 mb-1">Câu nhấn mạnh (Highlight)</label>
                <input v-model="form.highlight" type="text" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none" />
              </div>

              <div class="sm:col-span-2">
                <label class="block text-sm font-semibold text-slate-700 mb-1">Link Google Maps (nút chỉ đường)</label>
                <input v-model="form.mapsUrl" type="url" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none" />
              </div>

              <div class="sm:col-span-2">
                <label class="block text-sm font-semibold text-slate-700 mb-1">Link bản đồ nhúng (iframe)</label>
                <input v-model="form.mapsEmbedUrl" type="url" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none" />
              </div>

              <div class="sm:col-span-2">
                <label class="block text-sm font-semibold text-slate-700 mb-1">Dòng lưu ý dưới mục chương trình</label>
                <textarea v-model="form.programNote" rows="3" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none"></textarea>
              </div>

              <div class="sm:col-span-2">
                <label class="block text-sm font-semibold text-slate-700 mb-1">Nội dung khối Hợp tác giáo viên</label>
                <textarea v-model="form.teacherCoop" rows="4" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none"></textarea>
              </div>

              <div class="sm:col-span-2">
                <label class="block text-sm font-semibold text-slate-700 mb-1">Dòng ghi chú cuối trang (Footer)</label>
                <textarea v-model="form.footerNote" rows="2" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none"></textarea>
              </div>

              <div class="sm:col-span-2">
                <label class="block text-sm font-semibold text-slate-700 mb-1">Mô tả chia sẻ Zalo / Facebook (SEO)</label>
                <textarea v-model="form.seoDescription" rows="2" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none"></textarea>
              </div>
            </div>
          </section>

          <!-- TAB 2: PROGRAMS -->
          <section v-show="activeTab === 'programs'" class="space-y-4">
            <div class="flex items-center justify-between">
              <h2 class="text-lg font-bold text-slate-900">Chương trình tiếp nhận học viên</h2>
              <button
                type="button"
                class="px-3.5 py-2 rounded-xl bg-[#0b63b8] text-white text-sm font-semibold hover:bg-[#084b8c] transition"
                @click="addProgram"
              >
                + Thêm nhóm lớp
              </button>
            </div>

            <div
              v-for="(prog, pIdx) in form.programs"
              :key="prog.id || pIdx"
              class="bg-white rounded-2xl border border-slate-200 shadow-sm p-5 space-y-4"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="text-sm font-bold text-[#0b63b8]">Nhóm {{ pIdx + 1 }}</span>
                <button
                  v-if="form.programs.length > 1"
                  type="button"
                  class="text-sm font-semibold text-[#c92a2a] hover:underline"
                  @click="removeProgram(pIdx)"
                >
                  Xóa nhóm này
                </button>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label class="block text-sm font-semibold text-slate-700 mb-1">Tiêu đề chương trình</label>
                  <input v-model="prog.title" type="text" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none" />
                </div>
                <div>
                  <label class="block text-sm font-semibold text-slate-700 mb-1">Khối lớp áp dụng</label>
                  <input v-model="prog.gradeRange" type="text" placeholder="Ví dụ: Lớp 1 – Lớp 5" class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none" />
                </div>
              </div>

              <div class="space-y-2">
                <label class="block text-sm font-semibold text-slate-700">Các ý mô tả</label>
                <div
                  v-for="(_, iIdx) in prog.items"
                  :key="iIdx"
                  class="flex items-center gap-2"
                >
                  <input
                    v-model="prog.items[iIdx]"
                    type="text"
                    class="flex-1 px-3.5 py-2 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none"
                  />
                  <button
                    type="button"
                    class="px-3 py-2 rounded-xl bg-red-50 text-[#c92a2a] font-semibold text-sm hover:bg-red-100"
                    @click="removeProgramItem(pIdx, iIdx)"
                  >
                    Xóa
                  </button>
                </div>
                <button
                  type="button"
                  class="text-sm font-semibold text-[#0b63b8] hover:underline pt-1"
                  @click="addProgramItem(pIdx)"
                >
                  + Thêm dòng mô tả
                </button>
              </div>
            </div>
          </section>

          <!-- TAB 3: FACILITIES -->
          <section v-show="activeTab === 'facilities'" class="bg-white rounded-2xl border border-slate-200 shadow-sm p-5 sm:p-6 space-y-4">
            <div class="flex items-center justify-between">
              <h2 class="text-lg font-bold text-slate-900">Danh sách cơ sở vật chất</h2>
              <button
                type="button"
                class="px-3.5 py-2 rounded-xl bg-[#0b63b8] text-white text-sm font-semibold hover:bg-[#084b8c] transition"
                @click="addFacility"
              >
                + Thêm tiện ích
              </button>
            </div>

            <div class="space-y-2.5">
              <div
                v-for="(_, idx) in form.facilities"
                :key="idx"
                class="flex items-center gap-2"
              >
                <input
                  v-model="form.facilities[idx]"
                  type="text"
                  placeholder="Ví dụ: Phòng học thoáng mát, sạch sẽ..."
                  class="flex-1 px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none"
                />
                <button
                  type="button"
                  class="px-3 py-2.5 rounded-xl bg-red-50 text-[#c92a2a] font-semibold text-sm hover:bg-red-100"
                  @click="removeFacility(idx)"
                >
                  Xóa
                </button>
              </div>
            </div>
          </section>

          <!-- TAB 4: GALLERY -->
          <section v-show="activeTab === 'gallery'" class="space-y-5">
            <!-- Banner Editor & Live Preview Box -->
            <div class="bg-white rounded-2xl border border-slate-200 shadow-sm p-5 sm:p-6 space-y-5">
              <div class="flex flex-wrap items-start justify-between gap-3">
                <div>
                  <h2 class="text-lg font-bold text-slate-900">Ảnh Banner đầu trang (Chỉnh sửa &amp; Xem trước)</h2>
                  <p class="text-sm text-slate-500 mt-0.5">
                    Chọn ảnh và tinh chỉnh góc nhìn, độ phóng, lớp phủ rồi xem trước trực tiếp trước khi bấm Lưu Banner.
                  </p>
                </div>

                <!-- Preview Viewport Toggle -->
                <div class="inline-flex rounded-xl bg-slate-100 p-1 text-xs font-bold">
                  <button
                    type="button"
                    class="px-3 py-1.5 rounded-lg transition"
                    :class="bannerPreviewMode === 'desktop' ? 'bg-white text-[#0b63b8] shadow-xs' : 'text-slate-600'"
                    @click="bannerPreviewMode = 'desktop'"
                  >
                    Máy tính
                  </button>
                  <button
                    type="button"
                    class="px-3 py-1.5 rounded-lg transition"
                    :class="bannerPreviewMode === 'mobile' ? 'bg-white text-[#0b63b8] shadow-xs' : 'text-slate-600'"
                    @click="bannerPreviewMode = 'mobile'"
                  >
                    Điện thoại
                  </button>
                </div>
              </div>

              <!-- LIVE PREVIEW FRAME -->
              <div class="bg-slate-100/80 rounded-2xl p-3 sm:p-4 border border-slate-200 flex justify-center">
                <div
                  class="relative overflow-hidden rounded-xl text-white w-full transition-all duration-200 flex items-end shadow-md"
                  :class="[
                    bannerPreviewMode === 'mobile' ? 'max-w-[360px]' : 'w-full',
                    effectiveBannerUrl ? [previewHeightClass, 'bg-slate-900'] : 'min-h-[220px] bg-gradient-to-br from-[#0b63b8] to-[#084b8c]'
                  ]"
                >
                  <template v-if="effectiveBannerUrl">
                    <img
                      :src="effectiveBannerUrl"
                      alt="Xem trước banner"
                      class="absolute inset-0 w-full h-full object-cover"
                      :style="previewImgStyle"
                    />
                    <div class="absolute inset-0" :style="previewOverlayStyle"></div>
                  </template>

                  <div class="relative z-10 w-full p-5 sm:p-6">
                    <span
                      v-if="form.badge"
                      class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#c92a2a] text-white text-xs font-bold uppercase mb-2.5"
                    >
                      <span class="w-1.5 h-1.5 rounded-full bg-white"></span>
                      {{ form.badge }}
                    </span>
                    <p
                      class="font-extrabold leading-tight drop-shadow-sm mb-1.5"
                      :class="bannerPreviewMode === 'mobile' ? 'text-xl' : 'text-2xl sm:text-3xl'"
                    >
                      {{ form.siteName }}
                    </p>
                    <p v-if="form.address" class="text-white/90 text-xs sm:text-sm mb-4">
                      📍 {{ form.address }}
                    </p>
                    <div
                      class="grid gap-2 max-w-xl"
                      :class="bannerPreviewMode === 'mobile' ? 'grid-cols-1' : 'grid-cols-3'"
                    >
                      <span class="px-3 py-2 rounded-lg bg-white text-[#084b8c] font-bold text-xs text-center">
                        Gọi {{ form.phone1 }}
                      </span>
                      <span class="px-3 py-2 rounded-lg bg-white/20 border border-white/40 text-white font-bold text-xs text-center">
                        Gọi {{ form.phone2 }}
                      </span>
                      <span class="px-3 py-2 rounded-lg bg-[#0068ff] text-white font-bold text-xs text-center">
                        Nhắn Zalo
                      </span>
                    </div>
                  </div>

                  <span
                    v-if="bannerDraftFile"
                    class="absolute top-3 right-3 z-20 px-2.5 py-1 rounded-lg bg-amber-400 text-slate-900 text-xs font-bold shadow"
                  >
                    Ảnh xem trước (chưa lưu)
                  </span>
                </div>
              </div>

              <!-- ADJUSTMENT CONTROLS -->
              <div v-if="effectiveBannerUrl" class="grid grid-cols-1 sm:grid-cols-2 gap-4 bg-slate-50 rounded-xl p-4 border border-slate-200/80">
                <div>
                  <div class="flex justify-between text-xs font-semibold text-slate-700 mb-1">
                    <span>Vị trí Lên / Xuống</span>
                    <span>{{ bannerDraftConfig.posY }}%</span>
                  </div>
                  <input
                    v-model.number="bannerDraftConfig.posY"
                    type="range"
                    min="0"
                    max="100"
                    class="w-full accent-[#0b63b8]"
                    @input="markBannerDirty"
                  />
                </div>

                <div>
                  <div class="flex justify-between text-xs font-semibold text-slate-700 mb-1">
                    <span>Vị trí Trái / Phải</span>
                    <span>{{ bannerDraftConfig.posX }}%</span>
                  </div>
                  <input
                    v-model.number="bannerDraftConfig.posX"
                    type="range"
                    min="0"
                    max="100"
                    class="w-full accent-[#0b63b8]"
                    @input="markBannerDirty"
                  />
                </div>

                <div>
                  <div class="flex justify-between text-xs font-semibold text-slate-700 mb-1">
                    <span>Phóng to (Zoom)</span>
                    <span>{{ bannerDraftConfig.zoom }}%</span>
                  </div>
                  <input
                    v-model.number="bannerDraftConfig.zoom"
                    type="range"
                    min="100"
                    max="160"
                    class="w-full accent-[#0b63b8]"
                    @input="markBannerDirty"
                  />
                </div>

                <div>
                  <div class="flex justify-between text-xs font-semibold text-slate-700 mb-1">
                    <span>Độ tối nền chữ (Overlay)</span>
                    <span>{{ bannerDraftConfig.overlay }}%</span>
                  </div>
                  <input
                    v-model.number="bannerDraftConfig.overlay"
                    type="range"
                    min="0"
                    max="90"
                    class="w-full accent-[#0b63b8]"
                    @input="markBannerDirty"
                  />
                </div>

                <div class="sm:col-span-2 flex flex-wrap items-center justify-between gap-3 pt-1">
                  <div class="flex items-center gap-2">
                    <span class="text-xs font-semibold text-slate-700">Chiều cao banner:</span>
                    <div class="inline-flex rounded-lg bg-white border border-slate-200 p-0.5 text-xs font-semibold">
                      <button
                        v-for="opt in [
                          { id: 'compact', label: 'Gọn' },
                          { id: 'normal', label: 'Vừa' },
                          { id: 'tall', label: 'Cao' }
                        ]"
                        :key="opt.id"
                        type="button"
                        class="px-2.5 py-1 rounded-md transition"
                        :class="bannerDraftConfig.height === opt.id ? 'bg-[#0b63b8] text-white' : 'text-slate-600 hover:text-slate-900'"
                        @click="bannerDraftConfig.height = opt.id; markBannerDirty()"
                      >
                        {{ opt.label }}
                      </button>
                    </div>
                  </div>

                  <button
                    type="button"
                    class="text-xs font-semibold text-slate-600 hover:text-[#0b63b8] underline"
                    @click="resetBannerAdjustments"
                  >
                    Đặt lại mặc định
                  </button>
                </div>
              </div>

              <!-- BANNER ACTION BUTTONS -->
              <div class="flex flex-wrap items-center gap-2.5">
                <label
                  class="inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-xl bg-blue-50 text-[#0b63b8] border border-blue-200 font-bold text-sm cursor-pointer hover:bg-blue-100 transition"
                  :class="{ 'opacity-60 pointer-events-none': savingBanner }"
                >
                  <span>{{ effectiveBannerUrl ? 'Chọn ảnh khác' : '+ Chọn ảnh Banner' }}</span>
                  <input
                    ref="bannerInput"
                    type="file"
                    accept="image/*"
                    class="hidden"
                    :disabled="savingBanner"
                    @change="handleBannerSelect"
                  />
                </label>

                <button
                  v-if="effectiveBannerUrl"
                  type="button"
                  :disabled="savingBanner || !bannerDirty"
                  class="px-5 py-2.5 rounded-xl bg-[#0b63b8] text-white font-bold text-sm hover:bg-[#084b8c] disabled:opacity-50 transition"
                  @click="handleSaveBanner"
                >
                  {{ savingBanner ? 'Đang lưu banner...' : 'Lưu Banner' }}
                </button>

                <button
                  v-if="bannerDirty"
                  type="button"
                  :disabled="savingBanner"
                  class="px-4 py-2.5 rounded-xl border border-slate-300 text-slate-700 font-semibold text-sm hover:bg-slate-100 disabled:opacity-50 transition"
                  @click="cancelBannerEdits"
                >
                  Hủy thay đổi
                </button>

                <button
                  v-if="form.bannerImage"
                  type="button"
                  :disabled="savingBanner"
                  class="ml-auto px-4 py-2.5 rounded-xl bg-red-50 text-[#c92a2a] font-bold text-sm hover:bg-red-100 disabled:opacity-60 transition"
                  @click="handleRemoveBanner"
                >
                  Xóa ảnh Banner
                </button>
              </div>

              <p v-if="bannerStatus" class="text-sm font-semibold text-emerald-700 bg-emerald-50 border border-emerald-200 rounded-xl px-3.5 py-2.5">
                {{ bannerStatus }}
              </p>
              <p v-if="bannerError" class="text-sm font-medium text-[#c92a2a] bg-red-50 border border-red-200 rounded-xl px-3.5 py-2.5">
                {{ bannerError }}
              </p>
            </div>

            <!-- Upload Box -->
            <div class="bg-white rounded-2xl border border-slate-200 shadow-sm p-5 sm:p-6 space-y-4">
              <div>
                <h2 class="text-lg font-bold text-slate-900">Tải thêm ảnh phòng học</h2>
                <p class="text-sm text-slate-500 mt-0.5">
                  Ảnh sẽ được tự động thu gọn và nén nhẹ trên máy trước khi tải lên.
                </p>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-12 gap-3 items-end">
                <div class="sm:col-span-7">
                  <label class="block text-sm font-semibold text-slate-700 mb-1">Chú thích ngắn cho ảnh (tùy chọn)</label>
                  <input
                    v-model="uploadCaption"
                    type="text"
                    placeholder="Ví dụ: Phòng học lầu 1 rộng rãi, đủ ánh sáng"
                    class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none"
                  />
                </div>
                <div class="sm:col-span-5">
                  <label
                    class="flex items-center justify-center gap-2 w-full px-4 py-2.5 rounded-xl bg-[#0b63b8] text-white font-bold cursor-pointer hover:bg-[#084b8c] transition"
                    :class="{ 'opacity-60 pointer-events-none': uploading }"
                  >
                    <span>{{ uploading ? 'Đang nén & tải lên...' : '+ Chọn ảnh từ máy' }}</span>
                    <input
                      ref="fileInput"
                      type="file"
                      accept="image/*"
                      class="hidden"
                      :disabled="uploading"
                      @change="handleFileSelect"
                    />
                  </label>
                </div>
              </div>

              <p v-if="uploadError" class="text-sm font-medium text-[#c92a2a] bg-red-50 border border-red-200 rounded-xl px-3.5 py-2.5">
                {{ uploadError }}
              </p>
            </div>

            <!-- Image List -->
            <div v-if="form.gallery.length === 0" class="bg-white rounded-2xl border border-dashed border-slate-300 p-8 text-center text-slate-500">
              Chưa có hình ảnh nào. Hãy chọn ảnh từ điện thoại hoặc máy tính để tải lên.
            </div>

            <div v-else class="space-y-3">
              <div
                v-for="(img, idx) in form.gallery"
                :key="img.id"
                class="bg-white rounded-2xl border border-slate-200 shadow-sm p-4 flex flex-col sm:flex-row gap-4"
              >
                <img
                  :src="img.url"
                  :alt="img.caption || 'Ảnh cơ sở'"
                  class="w-full sm:w-40 h-32 object-cover rounded-xl bg-slate-100 shrink-0"
                />
                <div class="flex-1 space-y-3">
                  <div>
                    <label class="block text-xs font-semibold text-slate-500 mb-1">Chú thích ảnh</label>
                    <input
                      v-model="img.caption"
                      type="text"
                      placeholder="Nhập chú thích..."
                      class="w-full px-3 py-2 rounded-xl border border-slate-300 focus:border-[#0b63b8] outline-none text-sm"
                    />
                  </div>

                  <div class="flex flex-wrap items-center gap-2">
                    <button
                      type="button"
                      class="px-3 py-1.5 rounded-lg text-xs font-bold transition"
                      :class="
                        img.isCover
                          ? 'bg-emerald-600 text-white'
                          : 'bg-slate-100 text-slate-700 hover:bg-slate-200'
                      "
                      @click="setCoverImage(img.id)"
                    >
                      {{ img.isCover ? '★ Đang làm ảnh bìa Zalo' : 'Đặt làm ảnh bìa Zalo' }}
                    </button>

                    <button
                      type="button"
                      :disabled="idx === 0"
                      class="px-2.5 py-1.5 rounded-lg bg-slate-100 text-slate-700 text-xs font-semibold hover:bg-slate-200 disabled:opacity-40"
                      @click="moveImage(idx, -1)"
                    >
                      ↑ Lên
                    </button>

                    <button
                      type="button"
                      :disabled="idx === form.gallery.length - 1"
                      class="px-2.5 py-1.5 rounded-lg bg-slate-100 text-slate-700 text-xs font-semibold hover:bg-slate-200 disabled:opacity-40"
                      @click="moveImage(idx, 1)"
                    >
                      ↓ Xuống
                    </button>

                    <button
                      type="button"
                      class="ml-auto px-3 py-1.5 rounded-lg bg-red-50 text-[#c92a2a] text-xs font-bold hover:bg-red-100"
                      @click="askDeleteImage(img)"
                    >
                      Xóa ảnh
                    </button>
                  </div>
                </div>
              </div>
              <p class="text-xs text-slate-500">
                * Sau khi sửa chú thích, đổi thứ tự hoặc chọn ảnh bìa, hãy bấm <strong>Lưu thay đổi</strong> ở thanh dưới cùng.
              </p>
            </div>
          </section>
        </template>
      </main>

      <!-- STICKY SAVE BAR -->
      <div class="fixed inset-x-0 bottom-0 z-30 bg-white/95 backdrop-blur border-t border-slate-200 shadow-[0_-4px_16px_rgba(0,0,0,0.06)]">
        <div class="max-w-4xl mx-auto px-4 py-3 flex items-center justify-between gap-3">
          <div class="text-sm font-semibold min-w-0 truncate">
            <span v-if="saveState === 'saving'" class="text-[#0b63b8]">{{ saveMessage }}</span>
            <span v-else-if="saveState === 'success'" class="text-emerald-700">{{ saveMessage }}</span>
            <span v-else-if="saveState === 'error'" class="text-[#c92a2a]">{{ saveMessage }}</span>
            <span v-else class="text-slate-500">Nhớ bấm lưu sau khi chỉnh sửa</span>
          </div>

          <button
            type="button"
            :disabled="saveState === 'saving' || !form"
            class="px-6 py-2.5 rounded-xl bg-[#0b63b8] text-white font-bold text-base hover:bg-[#084b8c] disabled:opacity-60 shrink-0 transition"
            @click="handleSave"
          >
            {{ saveState === 'saving' ? 'Đang lưu...' : 'Lưu thay đổi' }}
          </button>
        </div>
      </div>

      <!-- DELETE CONFIRMATION MODAL -->
      <div
        v-if="pendingDeleteImage"
        class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4"
        @click.self="pendingDeleteImage = null"
      >
        <div class="max-w-sm w-full bg-white rounded-2xl p-6 shadow-xl space-y-4">
          <h3 class="text-lg font-bold text-slate-900">Xác nhận xóa ảnh?</h3>
          <p class="text-sm text-slate-600">
            Ảnh này sẽ bị xóa vĩnh viễn khỏi trang web và không thể khôi phục.
          </p>
          <div class="flex justify-end gap-2.5 pt-2">
            <button
              type="button"
              :disabled="deletingImage"
              class="px-4 py-2 rounded-xl border border-slate-300 text-slate-700 font-semibold text-sm hover:bg-slate-100"
              @click="pendingDeleteImage = null"
            >
              Hủy
            </button>
            <button
              type="button"
              :disabled="deletingImage"
              class="px-4 py-2 rounded-xl bg-[#c92a2a] text-white font-bold text-sm hover:bg-red-700 disabled:opacity-60"
              @click="confirmDeleteImage"
            >
              {{ deletingImage ? 'Đang xóa...' : 'Xóa ảnh' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

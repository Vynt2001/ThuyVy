<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { fetchContent, formatTelHref } from '../utils/api'

const content = ref(null)
const loading = ref(true)
const errorMsg = ref('')

// Lightbox state
const lightboxIndex = ref(-1)

const sortedGallery = computed(() => {
  if (!content.value?.gallery) return []
  return [...content.value.gallery].sort((a, b) => (a.order ?? 0) - (b.order ?? 0))
})

const bannerCfg = computed(() => {
  const cfg = content.value?.bannerConfig || {}
  return {
    posX: cfg.posX ?? 50,
    posY: cfg.posY ?? 42,
    zoom: cfg.zoom ?? 100,
    overlay: cfg.overlay ?? 65,
    height: cfg.height || 'normal'
  }
})

const bannerHeightClass = computed(() => {
  switch (bannerCfg.value.height) {
    case 'compact':
      return 'min-h-[300px] sm:min-h-[360px] lg:min-h-[400px]'
    case 'tall':
      return 'min-h-[440px] sm:min-h-[540px] lg:min-h-[600px]'
    default:
      return 'min-h-[380px] sm:min-h-[460px] lg:min-h-[500px]'
  }
})

const bannerImgStyle = computed(() => {
  const { posX, posY, zoom } = bannerCfg.value
  return {
    objectPosition: `${posX}% ${posY}%`,
    transform: zoom > 100 ? `scale(${zoom / 100})` : undefined,
    transformOrigin: `${posX}% ${posY}%`
  }
})

const bannerOverlayStyle = computed(() => {
  const o = bannerCfg.value.overlay / 100
  const bottom = Math.min(0.95, o + 0.18).toFixed(2)
  const mid = (o * 0.55).toFixed(2)
  const top = (o * 0.14).toFixed(2)
  return {
    background: `linear-gradient(to top, rgba(2,6,23,${bottom}) 0%, rgba(2,6,23,${mid}) 48%, rgba(2,6,23,${top}) 100%)`
  }
})

const activeLightboxImage = computed(() => {
  if (lightboxIndex.value < 0 || lightboxIndex.value >= sortedGallery.value.length) return null
  return sortedGallery.value[lightboxIndex.value]
})

function openLightbox(idx) {
  lightboxIndex.value = idx
  document.body.style.overflow = 'hidden'
}

function closeLightbox() {
  lightboxIndex.value = -1
  document.body.style.overflow = ''
}

function prevLightbox() {
  if (sortedGallery.value.length <= 1) return
  lightboxIndex.value =
    (lightboxIndex.value - 1 + sortedGallery.value.length) % sortedGallery.value.length
}

function nextLightbox() {
  if (sortedGallery.value.length <= 1) return
  lightboxIndex.value = (lightboxIndex.value + 1) % sortedGallery.value.length
}

function handleKeydown(e) {
  if (lightboxIndex.value < 0) return
  if (e.key === 'Escape') closeLightbox()
  else if (e.key === 'ArrowLeft') prevLightbox()
  else if (e.key === 'ArrowRight') nextLightbox()
}

function applyClientMeta(data) {
  if (!data) return
  if (data.siteName) {
    document.title = data.siteName
  }
  const desc = data.seoDescription || `${data.siteName} – ${data.address}`
  let metaDesc = document.querySelector('meta[name="description"]')
  if (!metaDesc) {
    metaDesc = document.createElement('meta')
    metaDesc.setAttribute('name', 'description')
    document.head.appendChild(metaDesc)
  }
  metaDesc.setAttribute('content', desc)
}

onMounted(async () => {
  window.addEventListener('keydown', handleKeydown)
  try {
    const data = await fetchContent()
    content.value = data
    applyClientMeta(data)
  } catch (err) {
    errorMsg.value = err.message || 'Không thể tải thông tin cơ sở.'
  } finally {
    loading.value = false
  }
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  document.body.style.overflow = ''
})
</script>

<template>
  <div class="min-h-screen bg-[#f6f8fb] text-slate-800 pb-20 md:pb-0">
    <!-- Loading State -->
    <div v-if="loading" class="min-h-screen flex items-center justify-center p-6">
      <div class="text-center">
        <div class="w-10 h-10 border-4 border-[#0b63b8] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
        <p class="text-slate-600 font-medium">Đang tải thông tin...</p>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="errorMsg" class="min-h-screen flex items-center justify-center p-6">
      <div class="max-w-md w-full bg-white rounded-2xl shadow-sm border border-slate-200 p-6 text-center">
        <p class="text-[#c92a2a] font-semibold text-lg mb-2">Không thể tải trang</p>
        <p class="text-slate-600 mb-4">{{ errorMsg }}</p>
        <button
          type="button"
          class="px-5 py-2.5 rounded-xl bg-[#0b63b8] text-white font-semibold hover:bg-[#084b8c] transition"
          @click="window.location.reload()"
        >
          Tải lại trang
        </button>
      </div>
    </div>

    <!-- Main Content -->
    <template v-else-if="content">
      <!-- HERO SECTION -->
      <header
        class="relative overflow-hidden text-white"
        :class="
          content.bannerImage
            ? [bannerHeightClass, 'flex items-end bg-slate-900']
            : 'bg-gradient-to-br from-[#0b63b8] to-[#084b8c]'
        "
      >
        <template v-if="content.bannerImage">
          <img
            :src="content.bannerImage"
            :alt="content.siteName"
            class="absolute inset-0 w-full h-full object-cover"
            :style="bannerImgStyle"
          />
          <div class="absolute inset-0" :style="bannerOverlayStyle"></div>
        </template>

        <div
          class="relative z-10 w-full max-w-5xl mx-auto px-4 sm:px-6"
          :class="content.bannerImage ? 'pt-32 sm:pt-44 pb-8 sm:pb-10' : 'py-10 sm:py-14'"
        >
          <div class="max-w-3xl">
            <span
              v-if="content.badge"
              class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-[#c92a2a] text-white text-sm font-bold tracking-wide uppercase shadow-md mb-3.5"
            >
              <span class="w-2 h-2 rounded-full bg-white animate-pulse"></span>
              {{ content.badge }}
            </span>

            <h1 class="text-2xl sm:text-4xl font-extrabold leading-tight tracking-tight drop-shadow-sm mb-2.5">
              {{ content.siteName }}
            </h1>

            <p v-if="content.address" class="flex items-start gap-2 text-white/90 text-base sm:text-lg drop-shadow-xs mb-6">
              <svg class="w-5 h-5 mt-1 shrink-0 text-white/85" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                <path stroke-linecap="round" stroke-linejoin="round" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
              </svg>
              <span>{{ content.address }}</span>
            </p>

            <!-- 3 Primary Action Buttons -->
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <a
                v-if="content.phone1"
                :href="formatTelHref(content.phone1)"
                class="flex items-center justify-center gap-2.5 px-4 py-3.5 rounded-xl bg-white text-[#084b8c] font-bold text-base shadow-md hover:bg-blue-50 active:scale-[0.99] transition"
              >
                <svg class="w-5 h-5 shrink-0 text-[#c92a2a]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z" />
                </svg>
                <span>Gọi {{ content.phone1 }}</span>
              </a>

              <a
                v-if="content.phone2"
                :href="formatTelHref(content.phone2)"
                class="flex items-center justify-center gap-2.5 px-4 py-3.5 rounded-xl bg-white/20 backdrop-blur-sm text-white border border-white/40 font-bold text-base shadow-md hover:bg-white/30 active:scale-[0.99] transition"
              >
                <svg class="w-5 h-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z" />
                </svg>
                <span>Gọi {{ content.phone2 }}</span>
              </a>

              <a
                v-if="content.zaloUrl"
                :href="content.zaloUrl"
                target="_blank"
                rel="noopener noreferrer"
                class="flex items-center justify-center gap-2.5 px-4 py-3.5 rounded-xl bg-[#0068ff] text-white font-bold text-base shadow-md hover:bg-[#0057d9] active:scale-[0.99] transition"
              >
                <svg class="w-5 h-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M8 10h.01M12 10h.01M16 10h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z" />
                </svg>
                <span>Nhắn Zalo</span>
              </a>
            </div>
          </div>
        </div>
      </header>

      <main class="max-w-5xl mx-auto px-4 sm:px-6 py-8 sm:py-12 space-y-10 sm:space-y-14">
        <!-- PROGRAMS SECTION -->
        <section id="chuong-trinh" class="space-y-5">
          <div>
            <h2 class="text-xl sm:text-2xl font-extrabold text-[#084b8c]">
              Chương trình tiếp nhận học viên
            </h2>
            <div class="w-14 h-1 bg-[#c92a2a] rounded-full mt-2"></div>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
            <article
              v-for="(prog, idx) in content.programs"
              :key="prog.id || idx"
              class="bg-white rounded-2xl border border-slate-200/90 shadow-sm p-6 flex flex-col"
            >
              <div class="flex flex-wrap items-center justify-between gap-2 mb-3">
                <span class="inline-block px-3 py-1 rounded-lg bg-blue-50 text-[#0b63b8] font-bold text-sm">
                  {{ prog.gradeRange }}
                </span>
              </div>
              <h3 class="text-lg sm:text-xl font-bold text-slate-900 mb-3">
                {{ prog.title }}
              </h3>
              <ul class="space-y-2.5 text-slate-700 leading-relaxed">
                <li
                  v-for="(item, itemIdx) in prog.items"
                  :key="itemIdx"
                  class="flex items-start gap-2.5"
                >
                  <svg class="w-5 h-5 mt-0.5 shrink-0 text-[#0b63b8]" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                  </svg>
                  <span>{{ item }}</span>
                </li>
              </ul>
            </article>
          </div>

          <!-- Highlight Box -->
          <div
            v-if="content.highlight"
            class="rounded-2xl bg-[#0b63b8]/10 border border-[#0b63b8]/25 px-5 py-4 flex items-center gap-3"
          >
            <span class="w-9 h-9 rounded-full bg-[#c92a2a] text-white flex items-center justify-center shrink-0 font-bold">
              ★
            </span>
            <p class="text-[#084b8c] font-bold text-base sm:text-lg leading-snug">
              {{ content.highlight }}
            </p>
          </div>

          <!-- Note Box -->
          <div
            v-if="content.programNote"
            class="rounded-2xl bg-amber-50 border border-amber-200/80 px-5 py-4 text-slate-700 leading-relaxed"
          >
            <p>
              <strong class="text-amber-900">Lưu ý:</strong>
              {{ content.programNote }}
            </p>
          </div>
        </section>

        <!-- FACILITIES & GALLERY SECTION -->
        <section id="co-so-vat-chat" class="space-y-6">
          <div>
            <h2 class="text-xl sm:text-2xl font-extrabold text-[#084b8c]">
              Cơ sở vật chất &amp; Không gian học tập
            </h2>
            <div class="w-14 h-1 bg-[#c92a2a] rounded-full mt-2"></div>
          </div>

          <div class="bg-white rounded-2xl border border-slate-200/90 shadow-sm p-6">
            <ul class="grid grid-cols-1 sm:grid-cols-2 gap-3.5 text-slate-700 leading-relaxed">
              <li
                v-for="(fac, idx) in content.facilities"
                :key="idx"
                class="flex items-start gap-3"
              >
                <span class="w-6 h-6 rounded-full bg-blue-50 text-[#0b63b8] flex items-center justify-center shrink-0 mt-0.5">
                  <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                  </svg>
                </span>
                <span>{{ fac }}</span>
              </li>
            </ul>
          </div>

          <!-- Photo Gallery Grid -->
          <div v-if="sortedGallery.length > 0" class="space-y-3">
            <h3 class="text-lg font-bold text-slate-800">Hình ảnh thực tế tại cơ sở</h3>
            <div class="grid grid-cols-2 md:grid-cols-3 gap-3 sm:gap-4">
              <button
                v-for="(img, idx) in sortedGallery"
                :key="img.id"
                type="button"
                class="group relative overflow-hidden rounded-xl bg-slate-200 aspect-[4/3] text-left focus:outline-none focus:ring-2 focus:ring-[#0b63b8]"
                @click="openLightbox(idx)"
              >
                <img
                  :src="img.url"
                  :alt="img.caption || content.siteName"
                  loading="lazy"
                  class="w-full h-full object-cover group-hover:scale-105 transition duration-300"
                />
                <div
                  v-if="img.caption"
                  class="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/75 via-black/35 to-transparent px-3 py-2 text-white text-sm font-medium line-clamp-2"
                >
                  {{ img.caption }}
                </div>
              </button>
            </div>
          </div>
        </section>

        <!-- TEACHER COOPERATION SECTION -->
        <section v-if="content.teacherCoop" id="hop-tac-giao-vien">
          <div class="bg-white rounded-2xl border border-slate-200/90 shadow-sm p-6 sm:p-8">
            <div class="mb-3">
              <h2 class="text-xl sm:text-2xl font-extrabold text-[#084b8c]">
                Hợp tác cùng quý thầy cô
              </h2>
              <div class="w-14 h-1 bg-[#c92a2a] rounded-full mt-2"></div>
            </div>
            <p class="text-slate-700 leading-relaxed whitespace-pre-line">
              {{ content.teacherCoop }}
            </p>
          </div>
        </section>

        <!-- CONTACT & MAPS SECTION -->
        <section id="lien-he" class="space-y-5">
          <div>
            <h2 class="text-xl sm:text-2xl font-extrabold text-[#084b8c]">
              Liên hệ &amp; Chỉ đường
            </h2>
            <div class="w-14 h-1 bg-[#c92a2a] rounded-full mt-2"></div>
          </div>

          <div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-stretch">
            <div class="lg:col-span-5 bg-white rounded-2xl border border-slate-200/90 shadow-sm p-6 flex flex-col justify-between space-y-5">
              <div class="space-y-4">
                <div>
                  <p class="text-sm font-semibold text-slate-500 uppercase tracking-wide mb-1">Địa chỉ</p>
                  <p class="text-slate-900 font-semibold leading-relaxed">{{ content.address }}</p>
                </div>

                <div>
                  <p class="text-sm font-semibold text-slate-500 uppercase tracking-wide mb-2">Điện thoại liên hệ</p>
                  <div class="space-y-2">
                    <a
                      v-if="content.phone1"
                      :href="formatTelHref(content.phone1)"
                      class="flex items-center gap-2.5 text-lg font-bold text-[#0b63b8] hover:text-[#084b8c]"
                    >
                      <span class="w-8 h-8 rounded-lg bg-blue-50 flex items-center justify-center text-[#c92a2a]">☎</span>
                      <span>{{ content.phone1 }}</span>
                      <span class="text-xs font-semibold px-2 py-0.5 rounded bg-slate-100 text-slate-600">Chính</span>
                    </a>
                    <a
                      v-if="content.phone2"
                      :href="formatTelHref(content.phone2)"
                      class="flex items-center gap-2.5 text-lg font-bold text-[#0b63b8] hover:text-[#084b8c]"
                    >
                      <span class="w-8 h-8 rounded-lg bg-blue-50 flex items-center justify-center text-[#0b63b8]">☎</span>
                      <span>{{ content.phone2 }}</span>
                    </a>
                  </div>
                </div>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-1 gap-2.5 pt-2">
                <a
                  v-if="content.zaloUrl"
                  :href="content.zaloUrl"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="flex items-center justify-center gap-2 px-4 py-3 rounded-xl bg-[#0068ff] text-white font-bold hover:bg-[#0057d9] transition"
                >
                  Nhắn tin qua Zalo
                </a>
                <a
                  v-if="content.mapsUrl"
                  :href="content.mapsUrl"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="flex items-center justify-center gap-2 px-4 py-3 rounded-xl bg-[#0b63b8] text-white font-bold hover:bg-[#084b8c] transition"
                >
                  Mở chỉ đường Google Maps
                </a>
              </div>
            </div>

            <div class="lg:col-span-7 bg-white rounded-2xl border border-slate-200/90 shadow-sm overflow-hidden min-h-[300px] sm:min-h-[360px]">
              <iframe
                v-if="content.mapsEmbedUrl"
                :src="content.mapsEmbedUrl"
                class="w-full h-full min-h-[300px] sm:min-h-[360px] border-0"
                loading="lazy"
                referrerpolicy="no-referrer-when-downgrade"
                :title="'Bản đồ ' + content.siteName"
              ></iframe>
            </div>
          </div>
        </section>
      </main>

      <!-- FOOTER -->
      <footer class="bg-slate-900 text-slate-300 mt-10">
        <div class="max-w-5xl mx-auto px-4 sm:px-6 py-8 space-y-3">
          <div class="flex items-start justify-between gap-4">
            <div>
              <p class="text-white font-bold text-lg">{{ content.siteName }}</p>
              <p v-if="content.address" class="text-slate-400 text-sm mt-0.5">{{ content.address }}</p>
            </div>
            <router-link
              to="/admin"
              title="Trang quản trị"
              aria-label="Trang quản trị"
              class="p-2 rounded-lg text-slate-500 hover:text-slate-300 hover:bg-slate-800 transition shrink-0"
            >
              <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
              </svg>
            </router-link>
          </div>
          <p v-if="content.footerNote" class="text-slate-400 text-sm leading-relaxed border-t border-slate-800 pt-3">
            {{ content.footerNote }}
          </p>
        </div>
      </footer>

      <!-- MOBILE STICKY BOTTOM BAR -->
      <div class="md:hidden fixed inset-x-0 bottom-0 z-40 bg-white/95 backdrop-blur border-t border-slate-200 px-3 py-2.5 shadow-[0_-4px_16px_rgba(0,0,0,0.08)]">
        <div class="grid grid-cols-2 gap-2.5">
          <a
            v-if="content.phone1"
            :href="formatTelHref(content.phone1)"
            class="flex items-center justify-center gap-2 py-3 rounded-xl bg-[#c92a2a] text-white font-bold text-base active:scale-[0.98] transition"
          >
            <svg class="w-5 h-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z" />
            </svg>
            <span>Gọi ngay</span>
          </a>
          <a
            v-if="content.zaloUrl"
            :href="content.zaloUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="flex items-center justify-center gap-2 py-3 rounded-xl bg-[#0068ff] text-white font-bold text-base active:scale-[0.98] transition"
          >
            <svg class="w-5 h-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M8 10h.01M12 10h.01M16 10h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z" />
            </svg>
            <span>Nhắn Zalo</span>
          </a>
        </div>
      </div>

      <!-- LIGHTBOX MODAL -->
      <div
        v-if="activeLightboxImage"
        class="fixed inset-0 z-50 bg-black/90 flex flex-col items-center justify-center p-4"
        @click.self="closeLightbox"
      >
        <button
          type="button"
          aria-label="Đóng"
          class="absolute top-4 right-4 w-11 h-11 rounded-full bg-white/15 text-white hover:bg-white/25 flex items-center justify-center text-2xl font-bold"
          @click="closeLightbox"
        >
          &times;
        </button>

        <button
          v-if="sortedGallery.length > 1"
          type="button"
          aria-label="Ảnh trước"
          class="absolute left-3 sm:left-5 top-1/2 -translate-y-1/2 w-11 h-11 rounded-full bg-white/15 text-white hover:bg-white/25 flex items-center justify-center text-2xl"
          @click="prevLightbox"
        >
          &#8249;
        </button>

        <img
          :src="activeLightboxImage.url"
          :alt="activeLightboxImage.caption || content.siteName"
          class="max-h-[78vh] max-w-[92vw] object-contain rounded-lg shadow-2xl"
        />

        <p
          v-if="activeLightboxImage.caption"
          class="mt-4 text-white text-center text-base max-w-2xl px-4"
        >
          {{ activeLightboxImage.caption }}
        </p>

        <p class="mt-1 text-slate-400 text-sm">
          {{ lightboxIndex + 1 }} / {{ sortedGallery.length }}
        </p>

        <button
          v-if="sortedGallery.length > 1"
          type="button"
          aria-label="Ảnh tiếp theo"
          class="absolute right-3 sm:right-5 top-1/2 -translate-y-1/2 w-11 h-11 rounded-full bg-white/15 text-white hover:bg-white/25 flex items-center justify-center text-2xl"
          @click="nextLightbox"
        >
          &#8250;
        </button>
      </div>
    </template>
  </div>
</template>

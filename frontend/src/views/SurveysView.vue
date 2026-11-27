<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import {
  Plus,
  Search,
  LayoutGrid,
  List,
  Files,
  SlidersHorizontal,
} from "lucide-vue-next";
import { api } from "../lib/api";
import { state, can } from "../lib/state";
import { statusLabels } from "../lib/types";
import type { Survey } from "../lib/types";
import SurveyCard from "../components/SurveyCard.vue";
import CreateSurvey from "../components/CreateSurvey.vue";
const route = useRoute(),
  surveys = ref<Survey[]>([]),
  loading = ref(true),
  error = ref(""),
  q = ref(String(route.query.q || "")),
  status = ref("all"),
  layout = ref("grid"),
  sort = ref("updated"),
  create = ref(false);
const filtered = computed(() =>
  surveys.value
    .filter(
      (s) =>
        (status.value === "all"
          ? s.status !== "archived"
          : s.status === status.value) &&
        s.title.toLowerCase().includes(q.value.toLowerCase()),
    )
    .sort((a, b) =>
      sort.value === "responses"
        ? b.response_count - a.response_count
        : sort.value === "title"
          ? a.title.localeCompare(b.title)
          : b.updated_at.localeCompare(a.updated_at),
    ),
);
async function load() {
  loading.value = true;
  try {
    surveys.value = await api(`/workspaces/${state.workspaceId}/surveys`);
  } catch (e) {
    error.value = (e as Error).message;
  } finally {
    loading.value = false;
  }
}
watch(
  () => route.query.q,
  (v) => (q.value = String(v || "")),
);
onMounted(load);
</script>
<template>
  <div class="page-heading">
    <div>
      <span class="eyebrow">A HOME FOR YOUR QUESTIONS</span>
      <h1>Semua survei<span class="heading-period">.</span></h1>
      <p>Kelola ide, kumpulkan jawaban, dan lihat apa yang Anda temukan.</p>
    </div>
    <button v-if="can('edit')" class="btn primary" @click="create = true">
      <Plus :size="18" />Buat survei
    </button>
  </div>
  <div class="survey-list-toolbar">
    <div class="status-tabs">
      <button
        v-for="s in ['all', 'published', 'draft', 'closed', 'archived']"
        :key="s"
        :class="{ active: status === s }"
        @click="status = s"
      >
        {{ s === "all" ? "Semua survei" : statusLabels[s]
        }}<span>{{
          surveys.filter((v) =>
            s === "all" ? v.status !== "archived" : v.status === s,
          ).length
        }}</span>
      </button>
    </div>
    <div class="filter-bar">
      <div class="search-field">
        <Search :size="17" /><input
          v-model="q"
          placeholder="Cari berdasarkan judul..."
          aria-label="Cari berdasarkan judul"
        />
      </div>
      <select v-model="sort" aria-label="Urutkan survei">
        <option value="updated">Terakhir diperbarui</option>
        <option value="responses">Respons terbanyak</option>
        <option value="title">Judul A–Z</option>
      </select>
      <div class="segmented">
        <button
          :class="{ active: layout === 'grid' }"
          aria-label="Tampilan grid"
          @click="layout = 'grid'"
        >
          <LayoutGrid :size="17" /></button
        ><button
          :class="{ active: layout === 'list' }"
          aria-label="Tampilan daftar"
          @click="layout = 'list'"
        >
          <List :size="18" />
        </button>
      </div>
    </div>
  </div>
  <div v-if="error" class="error-box">{{ error }}</div>
  <div v-if="loading" class="loading-block">
    <span class="spinner"></span>Memuat survei...
  </div>
  <template v-else
    ><div
      v-if="filtered.length"
      :class="layout === 'grid' ? 'survey-grid' : 'survey-list'"
    >
      <SurveyCard
        v-for="survey in filtered"
        :key="survey.id"
        :survey="survey"
        :list="layout === 'list'"
        @updated="load"
      />
    </div>
    <div v-else class="empty-state">
      <Files :size="38" />
      <h3>
        {{
          q
            ? "Belum ada survei yang cocok."
            : "Masih ada ruang untuk pertanyaan baru."
        }}
      </h3>
      <p>
        {{
          q
            ? "Coba kata pencarian atau filter lainnya."
            : "Mulai dari ide Anda atau gunakan template yang tersedia."
        }}
      </p>
      <button v-if="can('edit')" class="btn primary" @click="create = true">
        Buat survei
      </button>
    </div>
    <p class="results-caption">
      Menampilkan {{ filtered.length }} dari {{ surveys.length }} survei dalam
      workspace.
    </p></template
  ><CreateSurvey v-if="create" @close="create = false" @created="load" />
</template>

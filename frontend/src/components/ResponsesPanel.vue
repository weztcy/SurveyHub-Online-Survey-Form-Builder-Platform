<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import {
  ChevronLeft,
  ChevronRight,
  ArrowUpRight,
  X,
  MessagesSquare,
  Download,
  Filter,
} from "lucide-vue-next";
import type { Survey, SurveyResponse } from "../lib/types";
import { api, date, number } from "../lib/api";
import { active, can, toast } from "../lib/state";
import ExportButtons from "./ExportButtons.vue";
const props = defineProps<{ survey: Survey }>(),
  from = ref(""),
  to = ref(""),
  sort = ref("newest"),
  page = ref(1),
  data = ref<{ items: SurveyResponse[]; total: number } | null>(null),
  error = ref(""),
  loading = ref(false),
  detail = ref<SurveyResponse | null>(null);
const query = computed(() =>
  new URLSearchParams({
    from: from.value,
    to: to.value,
    sort: sort.value,
    page: String(page.value),
    size: "15",
  }).toString(),
);
let request = 0;
async function load() {
  const id = ++request;
  loading.value = true;
  error.value = "";
  try {
    const result = await api(
      `/surveys/${props.survey.id}/responses?${query.value}`,
    );
    if (id === request) data.value = result;
  } catch (e) {
    if (id === request) error.value = (e as Error).message;
  } finally {
    if (id === request) loading.value = false;
  }
}
watch([from, to, sort], () => {
  page.value = 1;
  load();
});
watch(page, load);
onMounted(load);
function summary(r: SurveyResponse) {
  return r.snapshot.questions
    .filter((q) => q.type !== "file" && r.answers[q.id] !== undefined)
    .slice(0, 3)
    .map((q) => {
      const a = r.answers[q.id];
      return Array.isArray(a) ? a.join(", ") : String(a);
    })
    .join(" · ");
}
async function open(r: SurveyResponse) {
  try {
    detail.value = await api("/responses/" + r.id);
  } catch (e) {
    toast((e as Error).message, true);
  }
}
</script>
<template>
  <div class="section-heading">
    <div>
      <h2>Setiap jawaban punya cerita.</h2>
      <p>{{ number(data?.total || 0) }} respons pada rentang yang dipilih.</p>
    </div>
    <ExportButtons
      v-if="can('export', survey.id)"
      :survey-id="survey.id"
      :from="from"
      :to="to"
    />
  </div>
  <div class="panel responses-panel">
    <div class="responses-toolbar">
      <div class="date-filters">
        <label>Dari<input v-model="from" type="date" /></label><span>—</span
        ><label>Sampai<input v-model="to" type="date" /></label
        ><button
          v-if="from || to"
          class="text-link"
          @click="
            from = '';
            to = '';
          "
        >
          Reset
        </button>
      </div>
      <select v-model="sort" aria-label="Urutkan respons">
        <option value="newest">Terbaru dahulu</option>
        <option value="oldest">Terlama dahulu</option>
      </select>
    </div>
    <div v-if="error" class="error-box">{{ error }}</div>
    <div v-if="loading" class="loading-block compact">
      <span class="spinner"></span>Memuat respons...
    </div>
    <div v-else-if="data?.items.length" class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>RESPONSE ID</th>
            <th>DIKIRIM PADA</th>
            <th>RINGKASAN JAWABAN</th>
            <th>VERSI</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="r in data.items"
            :key="r.id"
            tabindex="0"
            @click="open(r)"
            @keydown.enter="open(r)"
          >
            <td>
              <span class="response-id">#{{ r.id.slice(0, 12) }}</span>
            </td>
            <td>
              {{ date(r.submitted_at, true, active()?.workspace.timezone) }}
            </td>
            <td class="answer-summary">{{ summary(r) }}</td>
            <td>
              <span class="subtle-pill">{{ r.version_id.slice(-7) }}</span>
            </td>
            <td>
              <button class="icon-button" aria-label="Lihat detail respons">
                <ArrowUpRight :size="17" />
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else class="empty-state">
      <MessagesSquare :size="35" />
      <h3>Perspektif pertama belum tiba.</h3>
      <p>
        {{
          from || to
            ? "Coba rentang tanggal yang berbeda."
            : "Bagikan survei untuk mulai mengumpulkan jawaban."
        }}
      </p>
    </div>
    <div v-if="data?.total" class="pagination">
      <span
        >Halaman {{ page }} dari {{ Math.ceil(data.total / 15) }} ·
        {{ active()?.workspace.timezone }}</span
      >
      <div>
        <button
          class="btn small"
          :disabled="page === 1 || loading"
          @click="page--"
        >
          <ChevronLeft :size="15" />Sebelumnya</button
        ><button
          class="btn small"
          :disabled="page * 15 >= data.total || loading"
          @click="page++"
        >
          Berikutnya<ChevronRight :size="15" />
        </button>
      </div>
    </div>
  </div>
  <div
    v-if="detail"
    class="modal-overlay"
    @click.self="detail = null"
    @keydown.esc="detail = null"
  >
    <section
      class="modal response-detail"
      role="dialog"
      aria-modal="true"
      aria-labelledby="response-title"
    >
      <button
        class="icon-button modal-close"
        aria-label="Tutup"
        @click="detail = null"
      >
        <X :size="20" /></button
      ><span class="eyebrow">A PERSPECTIVE, CAPTURED</span>
      <h2 id="response-title">Detail respons</h2>
      <p>
        {{ date(detail.submitted_at, true, active()?.workspace.timezone) }} ·
        #{{ detail.id.slice(0, 12) }}
      </p>
      <div class="info-box">
        Pertanyaan ditampilkan sesuai snapshot saat jawaban dikirim.
      </div>
      <div
        v-for="(q, i) in detail.snapshot.questions"
        :key="q.id"
        class="detail-answer"
      >
        <label>{{ i + 1 }}. {{ q.title }}</label
        ><a
          v-if="q.type === 'file' && detail.answers[q.id]"
          :href="'/api/v1/uploads/' + detail.answers[q.id]"
          class="text-link"
          ><Download :size="16" />Unduh file</a
        >
        <p v-else>
          {{
            detail.answers[q.id] === undefined ||
            detail.answers[q.id] === null ||
            detail.answers[q.id] === ""
              ? "Tidak dijawab"
              : Array.isArray(detail.answers[q.id])
                ? (detail.answers[q.id] as string[]).join(", ")
                : detail.answers[q.id]
          }}
        </p>
      </div>
    </section>
  </div>
</template>

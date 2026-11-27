<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import {
  MessagesSquare,
  CalendarDays,
  ChartColumn,
  Star,
} from "lucide-vue-next";
import type { Survey, Question } from "../lib/types";
import { api, date, number } from "../lib/api";
import { can } from "../lib/state";
import ExportButtons from "./ExportButtons.vue";
import TrendChart from "./TrendChart.vue";
interface QuestionStat {
  key: string;
  question: Question;
  total: number;
  answered: number;
  empty: number;
  mean: number;
  median: number;
  counts: Record<string, number>;
  percentages: Record<string, number>;
  texts: string[];
}
const props = defineProps<{ survey: Survey }>(),
  from = ref(""),
  to = ref(""),
  data = ref<{
    total: number;
    trend: Record<string, number>;
    questions: QuestionStat[];
    first_at: string;
    last_at: string;
    timezone: string;
    interval: string;
  } | null>(null),
  loading = ref(false),
  error = ref("");
let request = 0;
async function load() {
  const id = ++request;
  error.value = "";
  loading.value = true;
  try {
    const value = await api(
      `/surveys/${props.survey.id}/analytics?` +
        new URLSearchParams({ from: from.value, to: to.value }),
    );
    if (id === request) data.value = value;
  } catch (e) {
    if (id === request) error.value = (e as Error).message;
  } finally {
    if (id === request) loading.value = false;
  }
}
onMounted(load);
watch([from, to], load);
const trendDays = computed(() => {
  const keys = Object.keys(data.value?.trend || {});
  return from.value || to.value || data.value?.interval !== "day" ? 0 : 28;
});
</script>
<template>
  <div class="section-heading">
    <div>
      <h2>Temukan makna di balik jawaban.</h2>
      <p>Semua metrik mengikuti rentang tanggal yang sama.</p>
    </div>
    <ExportButtons
      v-if="can('export', survey.id)"
      :survey-id="survey.id"
      :from="from"
      :to="to"
    />
  </div>
  <div class="analytics-filters panel">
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
        Reset filter
      </button>
    </div>
    <span class="text-muted">{{ data?.timezone }}</span>
  </div>
  <div v-if="error" class="error-box">{{ error }}</div>
  <div v-if="loading" class="loading-block">
    <span class="spinner"></span>Menghitung insight...
  </div>
  <template v-else-if="data"
    ><div class="analytics-stats">
      <div class="stat-card">
        <div class="stat-label">Total respons<MessagesSquare :size="17" /></div>
        <div class="stat-number">{{ number(data.total) }}</div>
        <small>Dalam rentang filter</small>
      </div>
      <div class="stat-card">
        <div class="stat-label">Respons pertama<CalendarDays :size="17" /></div>
        <div class="stat-date">
          {{ date(data.first_at, true, data.timezone) }}
        </div>
        <small>{{ data.timezone }}</small>
      </div>
      <div class="stat-card">
        <div class="stat-label">
          Respons terakhir<CalendarDays :size="17" />
        </div>
        <div class="stat-date">
          {{ date(data.last_at, true, data.timezone) }}
        </div>
        <small>{{ data.timezone }}</small>
      </div>
    </div>
    <section v-if="data.total" class="panel analytics-trend">
      <div class="panel-heading">
        <div>
          <h2>Ritme respons</h2>
          <p>
            Jumlah respons per
            {{
              data.interval === "month"
                ? "bulan"
                : data.interval === "week"
                  ? "minggu"
                  : "hari"
            }}
            · {{ data.timezone }}
          </p>
        </div>
      </div>
      <TrendChart :data="data.trend" :days="trendDays" />
    </section>
    <div v-if="!data.total" class="empty-state">
      <ChartColumn :size="38" />
      <h3>Insight tumbuh bersama respons.</h3>
      <p>
        Belum ada respons pada periode ini. Bagikan survei atau ubah rentang
        tanggal.
      </p>
    </div>
    <div class="question-analytics-grid">
      <section
        v-for="(stat, index) in data.questions"
        :key="stat.key"
        class="panel question-analytics"
      >
        <div class="analytics-question-heading">
          <span class="question-type-badge">{{
            String(index + 1).padStart(2, "0")
          }}</span><span class="subtle-pill">{{ stat.question.type }}</span>
        </div>
        <h3>{{ stat.question.title }}</h3>
        <p class="analytics-answer-base">
          {{ stat.answered }} menjawab · {{ stat.empty }} kosong ·
          {{ stat.total }} menerima pertanyaan versi ini
        </p>
        <div
          v-if="['rating', 'scale'].includes(stat.question.type)"
          class="rating-summary"
        >
          <strong
            >{{ stat.mean.toFixed(1)
            }}<small>/ {{ stat.question.config.max }}</small></strong
          >
          <div>
            Rata-rata<span>Median {{ stat.median.toFixed(1) }}</span>
          </div>
          <Star :size="28" />
        </div>
        <div v-if="Object.keys(stat.counts).length" class="distribution-bars">
          <div v-for="(count, label) in stat.counts" :key="label">
            <div class="distribution-label">
              <span>{{ label }}</span><strong
                >{{ count }}
                <small
                  >({{ stat.percentages[label]?.toFixed(1) || "0.0" }}%)</small
                ></strong
              >
            </div>
            <div class="distribution-track">
              <i :style="{ width: (stat.percentages[label] || 0) + '%' }"></i>
            </div>
          </div>
          <small
            >Persentase dihitung dari {{ stat.answered }} responden yang
            menjawab. Checkbox dapat berjumlah lebih dari 100%.</small
          >
        </div>
        <div v-else-if="stat.texts?.length" class="text-answers">
          <blockquote v-for="(text, i) in stat.texts.slice(0, 5)" :key="i">
            {{ text }}
          </blockquote>
          <RouterLink
            :to="'/surveys/' + survey.id + '/responses'"
            class="text-link"
            >Lihat seluruh jawaban →</RouterLink
          >
        </div>
        <p v-else class="empty-inline">
          {{
            stat.question.type === "file"
              ? "File tersedia melalui detail respons untuk anggota yang berizin."
              : "Belum ada jawaban untuk pertanyaan ini."
          }}
        </p>
      </section>
    </div></template
  >
</template>

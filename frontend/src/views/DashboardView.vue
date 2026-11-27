<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import {
  ArrowUpRight,
  Plus,
  Files,
  MessagesSquare,
  Radio,
  Users,
  ChevronRight,
  ArrowRight,
  RefreshCw,
} from "lucide-vue-next";
import { api, number, date } from "../lib/api";
import { state, can } from "../lib/state";
import type { Dashboard, User } from "../lib/types";
import TrendChart from "../components/TrendChart.vue";
import SurveyCard from "../components/SurveyCard.vue";
import CreateSurvey from "../components/CreateSurvey.vue";
const data = ref<Dashboard | null>(null),
  teamPreview = ref<Pick<User, "id" | "name" | "status">[]>([]),
  error = ref(""),
  create = ref(false),
  days = ref(28),
  route = useRoute();
const analytics = computed(() => route.path === "/analytics");
const recent = computed(
  () =>
    data.value?.surveys
      .filter((s) => s.status !== "archived")
      .sort((a, b) => b.updated_at.localeCompare(a.updated_at))
      .slice(0, 6) || [],
);
const trendTotal = computed(() => {
  const from = new Date();
  const today = from.toISOString().slice(0, 10);
  from.setUTCDate(from.getUTCDate() - (days.value - 1));
  const firstDay = from.toISOString().slice(0, 10);
  return Object.entries(data.value?.trend || {})
    .filter(([day]) => day >= firstDay && day <= today)
    .reduce((n, [, v]) => n + v, 0);
});
async function load() {
  error.value = "";
  try {
    data.value = await api(`/workspaces/${state.workspaceId}/dashboard`);
  } catch (e) {
    error.value = (e as Error).message;
  }
}
async function loadTeamPreview() {
  try {
    const { members } = await api<{
      members: { user: Pick<User, "id" | "name" | "status"> }[];
    }>(`/workspaces/${state.workspaceId}/members`);
    teamPreview.value = members
      .map(({ user }) => user)
      .filter((user) => user.status === "active")
      .slice(0, 3);
  } catch {
    teamPreview.value = [];
  }
}
onMounted(() => {
  load();
  loadTeamPreview();
});
</script>
<template>
  <div class="page-heading">
    <div>
      <span class="eyebrow">{{
        analytics
          ? "SEE THE BIGGER PICTURE"
          : "A LITTLE CURIOSITY. A LOT OF POSSIBILITY."
      }}</span>
      <h1>
        {{
          analytics
            ? "Setiap respons, sebuah perspektif."
            : `Halo, ${state.user?.name.split(" ")[0]}.`
        }}<span v-if="!analytics" class="greeting-spark">✳</span>
      </h1>
      <p>
        {{
          analytics
            ? "Ringkasan seluruh respons dan aktivitas workspace Anda."
            : "Ide yang lebih baik dimulai dengan mendengarkan. Ini kabar workspace Anda."
        }}
      </p>
    </div>
    <button v-if="can('edit')" class="btn primary" @click="create = true">
      <Plus :size="18" />Buat survei
    </button>
  </div>
  <div v-if="error" class="error-box">
    {{ error }} <button class="text-link" @click="load">Coba lagi</button>
  </div>
  <div v-if="!data && !error" class="loading-block">
    <span class="spinner"></span>Menyiapkan workspace...
  </div>
  <template v-if="data"
    ><section class="stats-grid">
      <div class="stat-card">
        <div class="stat-label">
          Total survei <span class="stat-icon"><Files :size="17" /></span>
        </div>
        <div class="stat-number">
          {{ number(data.surveys.filter((s) => s.status !== "archived").length)
          }}<span class="stat-pill neutral">{{ data.counts.draft }} draft</span>
        </div>
        <small>Ide yang sudah mulai berbentuk</small>
      </div>
      <div class="stat-card">
        <div class="stat-label">
          Total respons
          <span class="stat-icon green"><MessagesSquare :size="17" /></span>
        </div>
        <div class="stat-number">
          {{ number(data.total_responses)
          }}<span class="stat-pill">All time <ArrowUpRight :size="12" /></span>
        </div>
        <small>Perspektif yang telah terkumpul</small>
      </div>
      <div class="stat-card">
        <div class="stat-label">
          Survei aktif
          <span class="stat-icon orange"><Radio :size="17" /></span>
        </div>
        <div class="stat-number">
          {{ data.surveys.filter((s) => s.availability === "accepting").length
          }}<span class="live-indicator"><i></i> Live now</span>
        </div>
        <small>Siap menerima cerita berikutnya</small>
      </div>
      <div class="stat-card">
        <div class="stat-label">
          Anggota tim <span class="stat-icon purple"><Users :size="17" /></span>
        </div>
        <div class="stat-number">
          {{ data.team_count
          }}<span v-if="teamPreview.length" class="avatar-stack">
            <i v-for="user in teamPreview" :key="user.id" :title="user.name">{{
              user.name
                .trim()
                .split(/\s+/)
                .slice(0, 2)
                .map((word) => word.charAt(0))
                .join("")
                .toUpperCase()
            }}</i>
          </span>
        </div>
        <RouterLink to="/team" class="stat-foot-link"
          >Bersama, temukan lebih banyak <ArrowUpRight :size="12"
        /></RouterLink>
      </div>
    </section>
    <div class="insights-grid">
      <section class="panel chart-panel">
        <div class="panel-heading">
          <div>
            <h2>
              Respons dari waktu ke waktu
              <span class="subtle-pill">LIVE DATA</span>
            </h2>
            <p>Setiap jawaban membuka sudut pandang baru.</p>
          </div>
          <select v-model.number="days" aria-label="Rentang grafik">
            <option :value="28">28 hari terakhir</option>
            <option :value="14">14 hari terakhir</option>
            <option :value="7">7 hari terakhir</option>
          </select>
        </div>
        <div class="chart-value">
          {{ number(trendTotal)
          }}<span>respons terkumpul <span class="legend-dot"></span></span>
        </div>
        <TrendChart :data="data.trend" :days="days" />
        <div class="chart-note">Jumlah respons tersimpan per hari · UTC</div>
      </section>
      <section class="insight-note">
        <span class="note-label">FROM QUESTIONS TO POSSIBILITIES</span>
        <div class="abstract-flower"><span>✳</span><i></i><b></b></div>
        <h2>Your next big idea<br />starts with a question.</h2>
        <p>
          Tak perlu mulai dari nol. Temukan template yang tepat, beri sentuhan
          Anda.
        </p>
        <RouterLink to="/templates"
          >Jelajahi template <ArrowUpRight :size="17"
        /></RouterLink>
      </section>
    </div>
    <div class="section-heading">
      <div>
        <h2>
          {{ analytics ? "Performa survei" : "Survei terbaru"
          }}<span class="count-pill">{{
            data.surveys.filter((s) => s.status !== "archived").length
          }}</span>
        </h2>
        <p>
          {{
            analytics
              ? "Buka survei untuk melihat distribusi jawaban dan mengekspor data."
              : "Dari ide pertama hingga insight berikutnya."
          }}
        </p>
      </div>
      <RouterLink to="/surveys" class="text-link"
        >Lihat semua survei <ArrowRight :size="16"
      /></RouterLink>
    </div>
    <div v-if="recent.length" class="survey-grid">
      <SurveyCard
        v-for="survey in recent"
        :key="survey.id"
        :survey="survey"
        @updated="load"
      />
    </div>
    <div v-else class="empty-state">
      <Files :size="34" />
      <h3>Pertanyaan pertama Anda menunggu.</h3>
      <p>Buat survei pertama untuk mulai mengumpulkan perspektif.</p>
      <button v-if="can('edit')" class="btn primary" @click="create = true">
        Buat survei
      </button>
    </div>
    <section class="panel activity-panel">
      <div class="panel-heading">
        <div>
          <h2>Aktivitas workspace</h2>
          <p>Hal-hal yang membuat kita terus bergerak.</p>
        </div>
        <span class="subtle-pill">LATEST UPDATES</span>
      </div>
      <div
        v-for="(a, i) in data.activity.slice(0, 5)"
        :key="a.id"
        class="activity-row"
      >
        <span :class="['avatar', i % 2 ? 'lavender' : 'sage']">{{
          a.actor
            .split(" ")
            .map((n) => n[0])
            .slice(0, 2)
            .join("")
        }}</span>
        <div>
          <strong>{{ a.actor }}</strong> {{ a.action.toLowerCase() }}
          <span>{{ a.target }}</span>
        </div>
        <time>{{ date(a.created_at, true) }}</time>
      </div>
      <p v-if="!data.activity.length" class="empty-inline">
        Aktivitas tim akan muncul di sini.
      </p>
    </section></template
  ><CreateSurvey v-if="create" @close="create = false" @created="load" />
</template>

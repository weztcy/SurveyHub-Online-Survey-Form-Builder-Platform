<script setup lang="ts">
import { onMounted, ref } from "vue";
import {
  Search,
  ShieldCheck,
  Users,
  Files,
  MessagesSquare,
  Building2,
} from "lucide-vue-next";
import { api, date, number } from "../lib/api";
import { toast, confirmAction } from "../lib/state";
const data = ref<any>(null),
  q = ref(""),
  error = ref("");
async function load() {
  try {
    data.value = await api("/admin?q=" + encodeURIComponent(q.value));
    error.value = "";
  } catch (e) {
    error.value = (e as Error).message;
  }
}
onMounted(load);
async function status(user: any) {
  const next = user.status === "active" ? "disabled" : "active";
  if (
    !(await confirmAction(
      next === "disabled" ? "Nonaktifkan akun?" : "Aktifkan akun?",
      "Perubahan langsung berlaku pada login dan seluruh endpoint terlindungi.",
    ))
  )
    return;
  try {
    await api("/admin/users/" + user.id, "PATCH", { status: next });
    toast("Status akun diperbarui.");
    load();
  } catch (e) {
    toast((e as Error).message, true);
  }
}
</script>
<template>
  <div class="page-heading">
    <div>
      <span class="eyebrow">PLATFORM OPERATIONS</span>
      <h1>Gambaran besar SurveyHub<span class="heading-period">.</span></h1>
      <p>Pantau penggunaan platform dan kelola akun pengguna.</p>
    </div>
    <span class="admin-label"><ShieldCheck :size="17" />Administrator</span>
  </div>
  <div v-if="error" class="error-box">{{ error }}</div>
  <template v-if="data"
    ><section class="stats-grid">
      <div
        v-for="metric in [
          { label: 'Pengguna', value: data.user_count, icon: Users },
          { label: 'Workspace', value: data.workspace_count, icon: Building2 },
          { label: 'Survei', value: data.survey_count, icon: Files },
          {
            label: 'Respons',
            value: data.response_count,
            icon: MessagesSquare,
          },
        ]"
        :key="metric.label"
        class="stat-card"
      >
        <div class="stat-label">
          {{ metric.label }}<component :is="metric.icon" :size="18" />
        </div>
        <div class="stat-number">{{ number(metric.value) }}</div>
        <small>Seluruh platform</small>
      </div>
    </section>
    <section class="panel team-table">
      <div class="panel-heading">
        <h2>Akun pengguna</h2>
        <form class="search-field" @submit.prevent="load">
          <Search :size="16" /><input
            v-model="q"
            placeholder="Cari pengguna..."
            aria-label="Cari pengguna"
          /><button class="btn small">Cari</button>
        </form>
      </div>
      <div class="table-scroll">
        <table>
          <thead>
            <tr>
              <th>NAMA</th>
              <th>EMAIL</th>
              <th>STATUS</th>
              <th>TERDAFTAR</th>
              <th>TINDAKAN</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="user in data.users" :key="user.id">
              <td>
                <strong>{{ user.name }}</strong
                ><span v-if="user.admin" class="you-badge">Admin</span>
              </td>
              <td>{{ user.email }}</td>
              <td>
                <span
                  :class="[
                    'status-badge',
                    user.status === 'active' ? 'published' : 'closed',
                  ]"
                  ><i></i>{{ user.status }}</span
                >
              </td>
              <td>{{ date(user.created_at) }}</td>
              <td>
                <button
                  v-if="!user.admin"
                  :class="[
                    'text-link',
                    { 'danger-text': user.status === 'active' },
                  ]"
                  @click="status(user)"
                >
                  {{ user.status === "active" ? "Nonaktifkan" : "Aktifkan" }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
    <section class="panel activity-panel">
      <div class="panel-heading">
        <h2>Log operasional</h2>
        <span class="subtle-pill">100 TERBARU</span>
      </div>
      <div v-for="log in data.logs" :key="log.id" class="activity-row">
        <span class="activity-dot"></span>
        <div>
          <strong>{{ log.actor }}</strong> {{ log.action
          }}<span>{{ log.target }}</span>
        </div>
        <time>{{ date(log.created_at, true) }}</time>
      </div>
    </section></template
  >
</template>

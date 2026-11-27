<script setup lang="ts">
import { computed, ref } from "vue";
import { isNavigationFailure, useRoute, useRouter } from "vue-router";
import {
  LayoutDashboard,
  Files,
  PanelsTopLeft,
  ChartNoAxesCombined,
  Users,
  Settings,
  ShieldCheck,
  LogOut,
  ChevronDown,
  ArrowUpRight,
  Menu,
  X,
  Check,
  Search,
  Plus,
  Command,
} from "lucide-vue-next";
import { state, active, answerConfirm, toast } from "./lib/state";
import { api } from "./lib/api";
const route = useRoute(),
  router = useRouter(),
  mobile = ref(false),
  search = ref("");
const shell = computed(() => !route.meta.public && state.user);
const nav = [
  { to: "/", label: "Overview", icon: LayoutDashboard },
  { to: "/surveys", label: "Semua survei", icon: Files },
  { to: "/templates", label: "Template", icon: PanelsTopLeft },
  { to: "/analytics", label: "Analitik workspace", icon: ChartNoAxesCombined },
];
const workspace = computed(() => active());
async function changeWorkspace(e: Event) {
  const input = e.target as HTMLSelectElement;
  const workspaceId = input.value;
  if (route.path !== "/") {
    const result = await router.push("/");
    if (isNavigationFailure(result)) {
      input.value = state.workspaceId;
      return;
    }
  }
  state.workspaceId = workspaceId;
  localStorage.setItem("surveyhub_workspace", state.workspaceId);
}
async function logout() {
  await api("/auth/logout", "POST");
  state.user = null;
  state.workspaces = [];
  router.push("/login");
}
function goSearch() {
  router.push({ path: "/surveys", query: { q: search.value } });
}
</script>
<template>
  <div v-if="shell" class="app-shell">
    <div v-if="mobile" class="sidebar-scrim" @click="mobile = false"></div>
    <aside :class="['sidebar', { open: mobile }]">
      <RouterLink to="/" class="brand"
        ><span class="brand-mark"><i></i><i></i><i></i></span>SurveyHub<span
          class="brand-dot"
          >.</span
        ></RouterLink
      >
      <div class="workspace-switch">
        <span class="workspace-icon"
          >{{ workspace?.workspace.name.trim().charAt(0).toUpperCase()
          }}<span></span
        ></span>
        <div>
          <small>WORKSPACE</small
          ><select
            aria-label="Pilih workspace"
            :value="state.workspaceId"
            @change="changeWorkspace"
          >
            <option
              v-for="item in state.workspaces"
              :key="item.workspace.id"
              :value="item.workspace.id"
            >
              {{ item.workspace.name }}
            </option>
          </select>
        </div>
        <ChevronDown :size="14" />
      </div>
      <div class="nav-caption">WORKSPACE</div>
      <nav>
        <RouterLink
          v-for="item in nav"
          :key="item.to"
          :to="item.to"
          :class="{
            selected:
              route.path === item.to ||
              (item.to === '/surveys' && route.path.startsWith('/surveys/')),
          }"
          @click="mobile = false"
          ><component :is="item.icon" :size="19" /><span>{{ item.label }}</span
          ><span v-if="item.to === '/templates'" class="tiny-badge"
            >NEW</span
          ></RouterLink
        >
      </nav>
      <div class="nav-caption nav-second">MANAGE</div>
      <nav>
        <RouterLink
          to="/team"
          :class="{ selected: route.path === '/team' }"
          @click="mobile = false"
          ><Users :size="19" />Anggota tim</RouterLink
        ><RouterLink
          to="/settings"
          :class="{ selected: route.path === '/settings' }"
          @click="mobile = false"
          ><Settings :size="19" />Pengaturan</RouterLink
        ><RouterLink
          v-if="state.user?.admin"
          to="/admin"
          :class="{ selected: route.path === '/admin' }"
          @click="mobile = false"
          ><ShieldCheck :size="19" />Administrasi</RouterLink
        >
      </nav>
      <div class="sidebar-bottom">
        <div class="sidebar-note">
          <span class="note-spark">✳</span
          ><strong>Good questions.<br />Great possibilities.</strong>
          <p>Ubah rasa ingin tahu menjadi langkah berikutnya.</p>
          <RouterLink to="/templates"
            >Temukan inspirasi <ArrowUpRight :size="15"
          /></RouterLink>
        </div>
        <div class="user-mini">
          <span class="avatar">{{
            state.user?.name
              .split(" ")
              .map((n) => n[0])
              .slice(0, 2)
              .join("")
          }}</span><RouterLink to="/settings"
            ><strong>{{ state.user?.name }}</strong
            ><small>{{
              workspace?.membership.role === "owner"
                ? "Workspace owner"
                : workspace?.membership.role
            }}</small></RouterLink
          ><button class="icon-button" aria-label="Keluar" @click="logout">
            <LogOut :size="17" />
          </button>
        </div>
      </div>
    </aside>
    <div class="main-shell">
      <header class="topbar">
        <button
          class="icon-button mobile-menu"
          aria-label="Buka navigasi"
          @click="mobile = true"
        >
          <Menu :size="22" />
        </button>
        <div class="breadcrumb">
          Workspace <span>/</span>
          <strong>{{
            route.path.startsWith("/surveys/")
              ? "Survey workspace"
              : route.path === "/team"
                ? "Team"
                : route.path === "/settings"
                  ? "Settings"
                  : route.path === "/admin"
                    ? "Administration"
                    : route.path === "/templates"
                      ? "Templates"
                      : route.path === "/surveys"
                        ? "Surveys"
                        : route.path === "/analytics"
                          ? "Analytics"
                          : "Overview"
          }}</strong>
        </div>
        <form class="top-search" @submit.prevent="goSearch">
          <Search :size="16" /><input
            v-model="search"
            placeholder="Cari survei..."
            aria-label="Cari survei"
          /><kbd>↵</kbd>
        </form>
        <span class="top-divider"></span
        ><span class="top-status"><span></span> All systems ready</span>
      </header>
      <main class="main-content"><RouterView :key="state.workspaceId" /></main>
      <footer class="app-footer">
        <span>© {{ new Date().getFullYear() }} SurveyHub</span
        ><span>Made for curious minds. <span class="footer-dot">✳</span></span>
      </footer>
    </div>
  </div>
  <RouterView v-else />
  <div class="toast-stack" aria-live="polite">
    <div
      v-for="t in state.toasts"
      :key="t.id"
      :class="['toast', { error: t.error }]"
    >
      <Check v-if="!t.error" :size="18" /><X v-else :size="18" />{{ t.message }}
    </div>
  </div>
  <div
    v-if="state.confirm"
    class="modal-overlay"
    @keydown.esc="answerConfirm(false)"
  >
    <section
      class="modal small"
      role="alertdialog"
      aria-modal="true"
      aria-labelledby="confirm-title"
    >
      <span class="modal-symbol danger">!</span>
      <h2 id="confirm-title">{{ state.confirm.title }}</h2>
      <p>{{ state.confirm.message }}</p>
      <div class="modal-actions">
        <button class="btn" autofocus @click="answerConfirm(false)">
          Batal</button
        ><button class="btn danger-solid" @click="answerConfirm(true)">
          Ya, lanjutkan
        </button>
      </div>
    </section>
  </div>
</template>

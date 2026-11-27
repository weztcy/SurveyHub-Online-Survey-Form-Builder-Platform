<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import { UserRound, Building2, Plus, Save, Trash2 } from "lucide-vue-next";
import { api } from "../lib/api";
import {
  active,
  state,
  toast,
  loadWorkspaces,
  can,
  confirmAction,
} from "../lib/state";
const router = useRouter(),
  name = ref(state.user?.name || ""),
  currentPassword = ref(""),
  password = ref(""),
  workspaceName = ref(active()?.workspace.name || ""),
  timezone = ref(active()?.workspace.timezone || "Asia/Bangkok"),
  newName = ref(""),
  busy = ref(""),
  error = ref("");
async function profile() {
  busy.value = "profile";
  error.value = "";
  try {
    state.user = await api("/me", "PATCH", {
      name: name.value,
      current_password: currentPassword.value,
      password: password.value,
    });
    currentPassword.value = "";
    password.value = "";
    toast("Profil berhasil disimpan.");
  } catch (e) {
    error.value = (e as Error).message;
  } finally {
    busy.value = "";
  }
}
async function workspace() {
  busy.value = "workspace";
  try {
    await api("/workspaces/" + state.workspaceId, "PATCH", {
      name: workspaceName.value,
      timezone: timezone.value,
    });
    await loadWorkspaces();
    toast("Workspace diperbarui.");
  } catch (e) {
    toast((e as Error).message, true);
  } finally {
    busy.value = "";
  }
}
async function create() {
  busy.value = "new";
  try {
    await api("/workspaces", "POST", {
      name: newName.value,
      timezone: timezone.value,
    });
    await loadWorkspaces();
    newName.value = "";
    toast("Workspace baru dibuat. Pilih melalui menu workspace.");
  } catch (e) {
    toast((e as Error).message, true);
  } finally {
    busy.value = "";
  }
}
async function remove() {
  if (
    !(await confirmAction(
      "Hapus workspace beserta surveinya?",
      "Semua anggota akan kehilangan akses. Survei, respons, dan file mengikuti retensi 30 hari.",
    ))
  )
    return;
  try {
    await api("/workspaces/" + state.workspaceId, "DELETE");
    await loadWorkspaces();
    toast("Workspace dihapus.");
    router.push("/");
  } catch (e) {
    toast((e as Error).message, true);
  }
}
</script>
<template>
  <div class="page-heading">
    <div>
      <span class="eyebrow">MAKE YOURSELF AT HOME</span>
      <h1>Ruang Anda, cara Anda<span class="heading-period">.</span></h1>
      <p>Kelola profil, keamanan akun, dan workspace.</p>
    </div>
  </div>
  <div class="account-layout">
    <section>
      <form class="panel settings-section" @submit.prevent="profile">
        <div class="settings-section-title">
          <UserRound :size="22" />
          <div>
            <h2>Profil & keamanan akun</h2>
            <p>Sedikit tentang orang di balik pertanyaan.</p>
          </div>
        </div>
        <div v-if="error" class="error-box">{{ error }}</div>
        <label
          >Nama lengkap<input v-model="name" required maxlength="100" /></label
        ><label
          >Email<input :value="state.user?.email" type="email" disabled /><small
            >Email digunakan sebagai identitas login dan penerimaan
            undangan.</small
          ></label
        >
        <div class="form-divider"></div>
        <h3>Ubah kata sandi</h3>
        <p class="text-muted">
          Biarkan kosong jika tidak ingin mengganti kata sandi.
        </p>
        <label
          >Kata sandi saat ini<input
            v-model="currentPassword"
            type="password"
            autocomplete="current-password" /></label
        ><label
          >Kata sandi baru<input
            v-model="password"
            type="password"
            autocomplete="new-password"
            minlength="10"
          /><small
            >Minimal 10 karakter, huruf besar, huruf kecil, dan angka.</small
          ></label
        ><button class="btn primary" :disabled="busy === 'profile'">
          <Save :size="16" />{{
            busy === "profile" ? "Menyimpan..." : "Simpan profil"
          }}
        </button>
      </form>
      <form
        v-if="can('owner') && active()"
        class="panel settings-section"
        @submit.prevent="workspace"
      >
        <div class="settings-section-title">
          <Building2 :size="22" />
          <div>
            <h2>Pengaturan workspace</h2>
            <p>Tempat ide dan kolaborasi bertemu.</p>
          </div>
        </div>
        <label
          >Nama workspace<input
            v-model="workspaceName"
            required
            maxlength="100" /></label
        ><label
          >Zona waktu<select v-model="timezone">
            <option
              v-for="tz in [
                'Asia/Bangkok',
                'Asia/Jakarta',
                'Asia/Makassar',
                'Asia/Jayapura',
                'Asia/Singapore',
                'Asia/Tokyo',
                'Europe/London',
                'America/New_York',
                'UTC',
              ]"
              :key="tz"
            >
              {{ tz }}
            </option></select
          ><small
            >Filter tanggal dan analitik survei mengikuti zona workspace
            ini.</small
          ></label
        ><button class="btn primary" :disabled="busy === 'workspace'">
          <Save :size="16" />Simpan workspace
        </button>
      </form>
    </section>
    <aside>
      <form class="panel settings-section" @submit.prevent="create">
        <span class="modal-symbol"><Plus :size="24" /></span>
        <h2>Ruang untuk proyek baru.</h2>
        <p class="text-muted">
          Pisahkan tim dan survei dengan workspace tambahan.
        </p>
        <label
          >Nama workspace baru<input
            v-model="newName"
            required
            maxlength="100"
            placeholder="Misalnya, Research Team" /></label
        ><button class="btn full" :disabled="busy === 'new'">
          <Plus :size="16" />Buat workspace
        </button>
      </form>
      <section class="panel settings-section retention-note">
        <h3>Data Anda, dikelola dengan jelas.</h3>
        <p>
          Survei yang dihapus disembunyikan segera. Respons dan file ditahan
          selama 30 hari sebelum dapat dibersihkan melalui perintah purge.
        </p>
        <p>
          File unggahan hanya dapat diunduh oleh anggota yang memiliki izin
          melihat respons.
        </p>
      </section>
      <section
        v-if="can('owner')"
        class="panel settings-section danger-section"
      >
        <h3>Hapus workspace</h3>
        <p>Hentikan akses seluruh anggota dan arsipkan data workspace.</p>
        <button class="btn danger-text" @click="remove">
          <Trash2 :size="16" />Hapus workspace
        </button>
      </section>
    </aside>
  </div>
</template>

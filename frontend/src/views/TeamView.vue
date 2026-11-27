<script setup lang="ts">
import { onMounted, ref } from "vue";
import {
  UserPlus,
  Users,
  ShieldCheck,
  MoreHorizontal,
  Trash2,
  Settings2,
  X,
  Copy,
  Mail,
  ArrowUpRight,
} from "lucide-vue-next";
import { api, date } from "../lib/api";
import { active, can, state, toast, confirmAction } from "../lib/state";
import type { Membership, User, Survey } from "../lib/types";
interface Invitation {
  id: string;
  email: string;
  role: string;
  status: string;
  expires_at: string;
}
const data = ref<{
    members: { user: User; membership: Membership }[];
    invitations: Invitation[];
  }>({ members: [], invitations: [] }),
  surveys = ref<Survey[]>([]),
  inviteOpen = ref(false),
  email = ref(""),
  role = ref("editor"),
  busy = ref(false),
  error = ref(""),
  edit = ref<Membership | null>(null),
  developmentLink = ref("");
async function load() {
  try {
    data.value = await api(`/workspaces/${state.workspaceId}/members`);
    surveys.value = await api(`/workspaces/${state.workspaceId}/surveys`);
  } catch (e) {
    error.value = (e as Error).message;
  }
}
onMounted(load);
async function invite() {
  busy.value = true;
  error.value = "";
  try {
    const result = await api(
      `/workspaces/${state.workspaceId}/members`,
      "POST",
      { email: email.value, role: role.value },
    );
    developmentLink.value = result.development_link || "";
    toast("Undangan dibuat dan email disiapkan.");
    email.value = "";
    if (!developmentLink.value) inviteOpen.value = false;
    await load();
  } catch (e) {
    error.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}
async function save() {
  if (!edit.value) return;
  busy.value = true;
  try {
    const { role, can_publish, can_read, can_export, survey_ids } = edit.value;
    await api(
      `/workspaces/${state.workspaceId}/members/${edit.value.id}`,
      "PATCH",
      { role, can_publish, can_read, can_export, survey_ids: survey_ids || [] },
    );
    toast("Izin anggota diperbarui.");
    edit.value = null;
    await load();
  } catch (e) {
    toast((e as Error).message, true);
  } finally {
    busy.value = false;
  }
}
async function remove(id: string, invitation = false) {
  if (
    !(await confirmAction(
      invitation ? "Batalkan undangan?" : "Cabut akses anggota?",
      "Akses workspace dan seluruh resource di dalamnya akan ditolak oleh backend.",
    ))
  )
    return;
  try {
    await api(
      `/workspaces/${state.workspaceId}/${invitation ? "invitations" : "members"}/${id}`,
      "DELETE",
    );
    toast("Akses dicabut.");
    await load();
  } catch (e) {
    toast((e as Error).message, true);
  }
}
function clone(m: Membership) {
  edit.value = JSON.parse(JSON.stringify(m));
}
async function copy() {
  await navigator.clipboard.writeText(developmentLink.value);
  toast("Tautan disalin.");
}
</script>
<template>
  <div class="page-heading">
    <div>
      <span class="eyebrow">BETTER TOGETHER</span>
      <h1>
        Perspektif baru, dari tim Anda<span class="heading-period">.</span>
      </h1>
      <p>
        Orang-orang di balik pertanyaan hebat. Kelola anggota dan hak akses
        mereka.
      </p>
    </div>
    <button
      v-if="can('owner')"
      class="btn primary"
      @click="
        inviteOpen = true;
        error = '';
        developmentLink = '';
      "
    >
      <UserPlus :size="17" />Undang anggota
    </button>
  </div>
  <div class="team-info-strip">
    <div>
      <span class="stat-icon"><Users :size="22" /></span
      ><strong>{{ data.members.length }} anggota</strong
      ><span>dalam {{ active()?.workspace.name }}</span>
    </div>
    <span
      ><ShieldCheck :size="16" />Akses sesuai peran, diperiksa di server</span
    >
  </div>
  <div v-if="error && !inviteOpen" class="error-box">{{ error }}</div>
  <section class="panel team-table">
    <div class="panel-heading">
      <h2>Anggota workspace</h2>
      <span class="count-pill">{{ data.members.length }}</span>
    </div>
    <div class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>ANGGOTA</th>
            <th>PERAN</th>
            <th>IZIN TAMBAHAN</th>
            <th>SURVEI</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(item, i) in data.members" :key="item.user.id">
            <td>
              <div class="table-person">
                <span :class="['avatar', i % 2 ? 'lavender' : 'sage']">{{
                  item.user.name
                    .split(" ")
                    .map((n) => n[0])
                    .slice(0, 2)
                    .join("")
                }}</span>
                <div>
                  <strong
                    >{{ item.user.name
                    }}<small
                      v-if="item.user.id === state.user?.id"
                      class="you-badge"
                      >Anda</small
                    ></strong
                  ><small>{{ item.user.email }}</small>
                </div>
              </div>
            </td>
            <td>
              <span :class="['role-badge', item.membership.role]">{{
                item.membership.role
              }}</span>
            </td>
            <td>
              <div class="permission-tags">
                <span v-if="item.membership.role === 'owner'">Semua izin</span
                ><template v-else
                  ><span v-if="item.membership.can_publish">Publish</span
                  ><span
                    v-if="
                      item.membership.can_read ||
                      item.membership.role === 'analyst'
                    "
                    >Lihat respons</span
                  ><span v-if="item.membership.can_export"
                    >Export</span
                  ></template
                >
              </div>
            </td>
            <td>
              {{
                item.membership.survey_ids?.length
                  ? item.membership.survey_ids.length + " ditugaskan"
                  : "Semua survei"
              }}
            </td>
            <td>
              <div
                v-if="can('owner') && item.membership.role !== 'owner'"
                class="button-group"
              >
                <button
                  class="icon-button"
                  :aria-label="'Ubah izin ' + item.user.name"
                  @click="clone(item.membership)"
                >
                  <Settings2 :size="17" /></button
                ><button
                  class="icon-button danger-text"
                  :aria-label="'Cabut akses ' + item.user.name"
                  @click="remove(item.membership.id)"
                >
                  <Trash2 :size="17" />
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
  <section v-if="data.invitations.length" class="panel team-table">
    <div class="panel-heading">
      <h2>Undangan tim</h2>
      <Mail :size="19" />
    </div>
    <div class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>EMAIL</th>
            <th>PERAN</th>
            <th>STATUS</th>
            <th>BERLAKU SAMPAI</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="v in data.invitations" :key="v.id">
            <td>{{ v.email }}</td>
            <td>{{ v.role }}</td>
            <td>
              <span class="subtle-pill">{{ v.status }}</span>
            </td>
            <td>{{ date(v.expires_at) }}</td>
            <td>
              <button
                v-if="v.status === 'pending'"
                class="text-link danger-text"
                @click="remove(v.id, true)"
              >
                Batalkan
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
  <div class="roles-grid">
    <article class="panel">
      <span class="role-badge owner">Owner</span>
      <h3>Memimpin arah.</h3>
      <p>Kelola seluruh survei, respons, anggota, dan pengaturan workspace.</p>
    </article>
    <article class="panel">
      <span class="role-badge editor">Editor</span>
      <h3>Membentuk pertanyaan.</h3>
      <p>
        Buat dan edit survei. Izin publikasi, respons, ekspor, dan penugasan
        diatur owner.
      </p>
    </article>
    <article class="panel">
      <span class="role-badge analyst">Analyst / Viewer</span>
      <h3>Menemukan insight.</h3>
      <p>
        Lihat respons dan analitik. Ekspor mengikuti izin yang diberikan owner.
      </p>
    </article>
  </div>
  <div v-if="inviteOpen" class="modal-overlay" @click.self="inviteOpen = false">
    <section
      class="modal"
      role="dialog"
      aria-modal="true"
      aria-labelledby="invite-title"
    >
      <button
        class="icon-button modal-close"
        aria-label="Tutup"
        @click="inviteOpen = false"
      >
        <X :size="20" /></button
      ><span class="modal-symbol"><UserPlus :size="25" /></span>
      <h2 id="invite-title">Beri ruang untuk perspektif baru.</h2>
      <p>
        Undangan berlaku 7 hari dan harus diterima menggunakan email yang sama.
      </p>
      <div v-if="error" class="error-box">{{ error }}</div>
      <div v-if="developmentLink" class="success-box block">
        <strong>Undangan development siap.</strong>
        <p>
          Email disimpan di backend/data/mail. Anda juga dapat menyalin tautan
          untuk mencoba alur penerimaan.
        </p>
        <div class="copy-field">
          <input
            :value="developmentLink"
            readonly
            aria-label="Tautan undangan development"
          /><button class="btn small" @click="copy"><Copy :size="15" /></button>
        </div>
      </div>
      <form v-else @submit.prevent="invite">
        <label
          >Email anggota<input
            v-model="email"
            type="email"
            required
            placeholder="nama@perusahaan.com"
            autofocus /></label
        ><label
          >Peran<select v-model="role">
            <option value="editor">Editor</option>
            <option value="analyst">Analyst / Viewer</option>
          </select></label
        ><button class="btn primary full" :disabled="busy">
          {{ busy ? "Mengirim..." : "Kirim undangan"
          }}<ArrowUpRight :size="17" />
        </button>
      </form>
    </section>
  </div>
  <div v-if="edit" class="modal-overlay" @click.self="edit = null">
    <section
      class="modal"
      role="dialog"
      aria-modal="true"
      aria-labelledby="edit-member"
    >
      <button
        class="icon-button modal-close"
        aria-label="Tutup"
        @click="edit = null"
      >
        <X :size="20" />
      </button>
      <h2 id="edit-member">Atur ruang kolaborasi.</h2>
      <form @submit.prevent="save">
        <label
          >Peran<select v-model="edit.role">
            <option value="editor">Editor</option>
            <option value="analyst">Analyst / Viewer</option>
          </select></label
        ><label v-if="edit.role === 'editor'" class="check-row"
          ><input v-model="edit.can_publish" type="checkbox" />Dapat
          memublikasikan dan mengatur penerimaan</label
        ><label v-if="edit.role === 'editor'" class="check-row"
          ><input v-model="edit.can_read" type="checkbox" />Dapat melihat
          respons dan analitik</label
        ><label class="check-row"
          ><input v-model="edit.can_export" type="checkbox" />Dapat mengekspor
          respons</label
        ><label>Batasi akses ke survei tertentu</label
        ><small>Kosongkan untuk memberikan akses ke semua survei.</small>
        <div class="survey-assignment-list">
          <label v-for="s in surveys" :key="s.id" class="check-row"
            ><input v-model="edit.survey_ids" type="checkbox" :value="s.id" />{{
              s.title
            }}</label
          >
        </div>
        <button class="btn primary full" :disabled="busy">
          Simpan hak akses
        </button>
      </form>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from "vue";
import {
  Save,
  CalendarDays,
  ShieldCheck,
  MessagesSquare,
} from "lucide-vue-next";
import type { Survey } from "../lib/types";
import { api } from "../lib/api";
import { active, toast } from "../lib/state";
const props = defineProps<{ survey: Survey }>(),
  emit = defineEmits<{ saved: [survey: Survey] }>();
function local(v: string) {
  if (!v) return "";
  const d = new Date(v);
  return new Date(d.getTime() - d.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 16);
}
const start = ref(local(props.survey.start_at)),
  end = ref(local(props.survey.end_at)),
  limit = ref(props.survey.response_limit),
  thankyou = ref(props.survey.thank_you),
  isPublic = ref(props.survey.public),
  error = ref(""),
  busy = ref(false);
async function save() {
  busy.value = true;
  error.value = "";
  try {
    const result = await api<Survey>("/surveys/" + props.survey.id, "PATCH", {
      start_at: start.value ? new Date(start.value).toISOString() : "",
      end_at: end.value ? new Date(end.value).toISOString() : "",
      response_limit: limit.value,
      thank_you: thankyou.value,
      public: isPublic.value,
      revision: props.survey.revision,
    });
    emit("saved", result);
    toast("Pengaturan tersimpan dan langsung berlaku.");
  } catch (e) {
    error.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <form class="settings-form" @submit.prevent="save">
    <div v-if="error" class="error-box">{{ error }}</div>
    <section class="panel settings-section">
      <div class="settings-section-title">
        <CalendarDays :size="21" />
        <div>
          <h2>Waktu yang tepat untuk bertanya.</h2>
          <p>Atur periode aktif dan jumlah respons yang dapat dikumpulkan.</p>
        </div>
      </div>
      <div class="field-two">
        <label
          >Mulai menerima respons<input
            v-model="start"
            type="datetime-local" /></label
        ><label
          >Berhenti menerima respons<input v-model="end" type="datetime-local"
        /></label>
      </div>
      <div class="info-box">
        Input waktu mengikuti zona browser Anda:
        <strong>{{ Intl.DateTimeFormat().resolvedOptions().timeZone }}</strong>.
        Data disimpan dalam UTC. Zona workspace:
        <strong>{{ active()?.workspace.timezone }}</strong>. Kosongkan untuk
        tanpa batas waktu.
      </div>
      <label class="limit-field"
        >Batas jumlah respons<input
          v-model.number="limit"
          type="number"
          min="0"
          max="1000000"
        /><small
          >0 berarti tanpa batas. Saat ini {{ survey.response_count }} respons
          tersimpan.</small
        ></label
      >
    </section>
    <section class="panel settings-section">
      <div class="settings-section-title">
        <ShieldCheck :size="21" />
        <div>
          <h2>Akses responden</h2>
          <p>Tautan publik dapat dibuka tanpa akun.</p>
        </div>
      </div>
      <label class="switch-label setting-toggle"
        ><div>
          <strong>Izinkan akses publik</strong
          ><small
            >Matikan untuk menghentikan akses melalui tautan dan embed.</small
          >
        </div>
        <input v-model="isPublic" type="checkbox" role="switch"
      /></label>
    </section>
    <section class="panel settings-section">
      <div class="settings-section-title">
        <MessagesSquare :size="21" />
        <div>
          <h2>Sebuah ucapan terima kasih.</h2>
          <p>Pesan ini muncul setelah jawaban berhasil disimpan.</p>
        </div>
      </div>
      <label
        >Pesan konfirmasi<textarea
          v-model="thankyou"
          rows="4"
          maxlength="2000"
          placeholder="Terima kasih telah berbagi perspektif!"
        ></textarea>
      </label>
    </section>
    <div class="settings-save">
      <span>Pengaturan penerimaan berlaku setelah disimpan.</span
      ><button class="btn primary" :disabled="busy">
        <Save :size="16" />{{ busy ? "Menyimpan..." : "Simpan pengaturan" }}
      </button>
    </div>
  </form>
</template>

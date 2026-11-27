<script setup lang="ts">
import { computed } from "vue";
import { Link, Copy, ExternalLink, Code, ArrowUpRight } from "lucide-vue-next";
import type { Survey } from "../lib/types";
import { availabilityLabels } from "../lib/types";
import { toast } from "../lib/state";
const props = defineProps<{ survey: Survey }>(),
  url = computed(() => location.origin + "/s/" + props.survey.token),
  embed = computed(
    () =>
      `<iframe src="${url.value}" title="SurveyHub survey" width="100%" height="800" style="border:0;border-radius:16px" loading="lazy"></iframe>`,
  );
async function copy(v: string) {
  try {
    await navigator.clipboard.writeText(v);
    toast("Berhasil disalin ke clipboard.");
  } catch {
    toast(
      "Clipboard tidak tersedia. Pilih dan salin teks secara manual.",
      true,
    );
  }
}
</script>
<template>
  <div class="distribution-layout">
    <div>
      <section class="panel settings-section">
        <span class="eyebrow">LET THE CONVERSATION BEGIN</span>
        <h2>Bagikan pertanyaan Anda.</h2>
        <p class="text-muted">Satu tautan untuk membuka banyak perspektif.</p>
        <div
          :class="
            survey.availability === 'accepting' ? 'success-box' : 'info-box'
          "
        >
          {{ availabilityLabels[survey.availability] }}.
          <span v-if="survey.status === 'draft'"
            >Publikasikan survei sebelum membagikannya.</span
          >
        </div>
        <label><Link :size="15" />Tautan publik</label>
        <div class="copy-field">
          <input
            :value="url"
            readonly
            aria-label="Tautan survei publik"
          /><button class="btn primary" @click="copy(url)">
            <Copy :size="16" />Salin
          </button>
        </div>
        <a :href="url" target="_blank" class="text-link"
          >Buka formulir publik <ExternalLink :size="15"
        /></a>
      </section>
      <section class="panel settings-section">
        <h2><Code :size="20" />Tampil di website Anda.</h2>
        <p class="text-muted">
          Salin kode berikut untuk menyematkan survei pada halaman lain.
        </p>
        <textarea
          :value="embed"
          readonly
          rows="5"
          class="code-field"
          aria-label="Kode embed"
        ></textarea
        ><button class="btn" @click="copy(embed)">
          <Copy :size="16" />Salin kode embed
        </button>
      </section>
    </div>
    <aside class="share-note">
      <span>✳</span>
      <h2>Good questions<br />are meant<br />to be shared.</h2>
      <p>
        Mulai percakapan. Dengarkan dengan terbuka. Temukan hal yang belum Anda
        bayangkan.
      </p>
    </aside>
  </div>
</template>

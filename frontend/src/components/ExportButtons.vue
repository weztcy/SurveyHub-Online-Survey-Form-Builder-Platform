<script setup lang="ts">
import { ref } from "vue";
import { Download, LoaderCircle } from "lucide-vue-next";
import { api } from "../lib/api";
import { toast } from "../lib/state";
const props = defineProps<{ surveyId: string; from: string; to: string }>(),
  busy = ref("");
async function download(format: string) {
  busy.value = format;
  try {
    let job = await api("/surveys/" + props.surveyId + "/exports", "POST", {
      format,
      from: props.from,
      to: props.to,
    });
    for (
      let attempt = 0;
      attempt < 120 && job.status === "pending";
      attempt++
    ) {
      await new Promise((r) => setTimeout(r, 500));
      job = await api("/exports/" + job.id);
    }
    if (job.status !== "ready")
      throw new Error(job.error || "Ekspor belum selesai. Silakan coba lagi.");
    const a = document.createElement("a");
    a.href = "/api/v1/exports/" + job.id + "/download";
    a.download = "surveyhub." + format;
    a.click();
    toast("File ekspor siap diunduh.");
  } catch (e) {
    toast((e as Error).message, true);
  } finally {
    busy.value = "";
  }
}
</script>
<template>
  <div class="button-group">
    <button
      v-for="format in ['csv', 'xlsx']"
      :key="format"
      class="btn small"
      :disabled="!!busy"
      @click="download(format)"
    >
      <LoaderCircle v-if="busy === format" :size="15" class="spin" /><Download
        v-else
        :size="15"
      />{{ busy === format ? "Menyiapkan..." : format.toUpperCase() }}
    </button>
  </div>
</template>

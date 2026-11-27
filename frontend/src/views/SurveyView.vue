<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import {
  onBeforeRouteLeave,
  onBeforeRouteUpdate,
  useRoute,
  useRouter,
} from "vue-router";
import {
  ArrowLeft,
  Eye,
  Send,
  ExternalLink,
  Pause,
  Check,
  Settings2,
  ChartColumn,
  MessagesSquare,
  Share2,
  PenLine,
  X,
} from "lucide-vue-next";
import { api } from "../lib/api";
import type { Survey } from "../lib/types";
import { availabilityLabels, statusLabels } from "../lib/types";
import { active, can, confirmAction, toast } from "../lib/state";
import BuilderPanel from "../components/BuilderPanel.vue";
import SurveyForm from "../components/SurveyForm.vue";
import SurveySettings from "../components/SurveySettings.vue";
import ResponsesPanel from "../components/ResponsesPanel.vue";
import AnalyticsPanel from "../components/AnalyticsPanel.vue";
import DistributionPanel from "../components/DistributionPanel.vue";
const route = useRoute(),
  router = useRouter(),
  survey = ref<Survey | null>(null),
  error = ref(""),
  dirty = ref(false),
  preview = ref(false),
  publishing = ref(false),
  builder = ref<InstanceType<typeof BuilderPanel> | null>(null);
const tab = computed(() => String(route.params.tab || "builder"));
async function load() {
  try {
    survey.value = await api("/surveys/" + route.params.id);
    error.value = "";
  } catch (e) {
    error.value = (e as Error).message;
  }
}
onMounted(load);
watch(() => route.params.id, load);
async function guard() {
  return (
    !dirty.value ||
    (await confirmAction(
      "Perubahan belum disimpan",
      "Perubahan builder akan hilang jika Anda berpindah. Tetap lanjutkan?",
    ))
  );
}
onBeforeRouteLeave(guard);
onBeforeRouteUpdate(async (to, from) => {
  if (to.fullPath !== from.fullPath) {
    const ok = await guard();
    if (ok) dirty.value = false;
    return ok;
  }
});
async function publish() {
  if (!survey.value) return;
  if (dirty.value && !(await builder.value?.save())) return;
  publishing.value = true;
  try {
    survey.value = await api(
      "/surveys/" + survey.value.id + "/publish",
      "POST",
    );
    toast("Versi survei dipublikasikan. Tautan publik siap dibagikan.");
  } catch (e) {
    toast((e as Error).message, true);
  } finally {
    publishing.value = false;
  }
}
async function showPreview() {
  if (dirty.value && !(await builder.value?.save())) return;
  preview.value = true;
}
async function close() {
  if (
    !survey.value ||
    !(await confirmAction(
      "Tutup survei?",
      "Respons baru tidak akan diterima. Anda dapat membuka kembali jika periode dan batas respons memungkinkan.",
    ))
  )
    return;
  try {
    survey.value = await api("/surveys/" + survey.value.id + "/close", "POST");
    toast("Survei ditutup.");
  } catch (e) {
    toast((e as Error).message, true);
  }
}
const tabs = computed(() =>
  [
    { id: "builder", label: "Builder", icon: PenLine, show: true },
    {
      id: "responses",
      label: "Respons",
      icon: MessagesSquare,
      show: can("read", survey.value?.id),
    },
    {
      id: "analytics",
      label: "Analitik",
      icon: ChartColumn,
      show: can("read", survey.value?.id),
    },
    {
      id: "settings",
      label: "Pengaturan",
      icon: Settings2,
      show: can("publish", survey.value?.id),
    },
    {
      id: "share",
      label: "Bagikan",
      icon: Share2,
      show: can("publish", survey.value?.id),
    },
  ].filter((t) => t.show),
);
</script>
<template>
  <div v-if="error" class="error-box">
    {{ error }}<RouterLink to="/surveys">Kembali ke survei</RouterLink>
  </div>
  <div v-else-if="!survey" class="loading-block">
    <span class="spinner"></span>Memuat survei...
  </div>
  <template v-else
    ><RouterLink to="/surveys" class="text-link back-link"
      ><ArrowLeft :size="15" />Semua survei</RouterLink
    >
    <div class="page-heading survey-heading">
      <div>
        <div class="inline-meta">
          <span :class="['status-badge', survey.status]"
            ><i></i>{{ statusLabels[survey.status] }}</span
          ><span class="text-muted"
            >{{ availabilityLabels[survey.availability] }} ·
            {{ active()?.workspace.timezone }}</span
          >
        </div>
        <h1>{{ survey.title }}</h1>
        <p>
          {{ survey.questions.length }} pertanyaan <span>·</span>
          {{ survey.response_count }} respons <span>·</span>
          {{
            survey.version_id
              ? "Versi publik tersimpan"
              : "Belum dipublikasikan"
          }}
        </p>
      </div>
      <div class="button-group">
        <button class="btn" @click="showPreview">
          <Eye :size="16" />Preview</button
        ><button
          v-if="can('publish', survey.id) && survey.status === 'published'"
          class="btn"
          @click="close"
        >
          <Pause :size="16" />Tutup</button
        ><button
          v-if="can('publish', survey.id) && survey.status !== 'archived'"
          class="btn primary"
          :disabled="publishing"
          @click="publish"
        >
          <Send :size="16" />{{
            publishing
              ? "Memublikasikan..."
              : survey.status === "published"
                ? "Publikasikan versi"
                : "Publikasikan"
          }}
        </button>
      </div>
    </div>
    <nav class="survey-tabs">
      <RouterLink
        v-for="t in tabs"
        :key="t.id"
        :to="`/surveys/${survey.id}/${t.id}`"
        :class="{ active: tab === t.id }"
        ><component :is="t.icon" :size="16" />{{ t.label
        }}<span v-if="t.id === 'responses'">{{
          survey.response_count
        }}</span></RouterLink
      ><a
        v-if="survey.status === 'published'"
        class="public-open"
        :href="'/s/' + survey.token"
        target="_blank"
        >Formulir publik <ExternalLink :size="14"
      /></a>
    </nav>
    <BuilderPanel
      v-if="tab === 'builder'"
      :key="survey.id"
      ref="builder"
      :survey="survey"
      :editable="can('edit', survey.id)"
      @saved="survey = $event"
      @dirty="dirty = $event" /><ResponsesPanel
      v-else-if="tab === 'responses' && can('read', survey.id)"
      :survey="survey" /><AnalyticsPanel
      v-else-if="tab === 'analytics' && can('read', survey.id)"
      :survey="survey" /><SurveySettings
      v-else-if="tab === 'settings' && can('publish', survey.id)"
      :survey="survey"
      @saved="survey = $event" /><DistributionPanel
      v-else-if="tab === 'share' && can('publish', survey.id)"
      :survey="survey" />
    <div v-else class="empty-state">
      <h3>Halaman tidak tersedia.</h3>
      <p>Pilih tab yang sesuai dengan hak akses Anda.</p>
    </div>
    <div v-if="preview" class="preview-overlay">
      <div class="preview-toolbar">
        <div>
          <Eye :size="18" /><strong>Preview draft</strong
          ><span>Tidak menyimpan respons · perubahan tersimpan terakhir</span>
        </div>
        <button class="btn small" @click="preview = false">
          <X :size="17" />Tutup preview
        </button>
      </div>
      <div class="public-page preview-page">
        <SurveyForm :definition="survey" preview />
      </div></div
  ></template>
</template>

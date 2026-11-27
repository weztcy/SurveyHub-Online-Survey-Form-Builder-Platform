<script setup lang="ts">
import { computed, ref } from "vue";
import { ArrowRight, Check, LockKeyhole } from "lucide-vue-next";
import type { Definition } from "../lib/types";
import { api, ApiError } from "../lib/api";
import QuestionField from "./QuestionField.vue";
const props = defineProps<{
  definition: Definition;
  token?: string;
  versionId?: string;
  preview?: boolean;
}>();
const answers = ref<Record<string, unknown>>({}),
  errors = ref<Record<string, string>>({}),
  error = ref(""),
  busy = ref(false),
  uploads = ref(0),
  success = ref(""),
  submitted = ref(false),
  previewDone = ref(false);
let idempotency = crypto.randomUUID();
const completed = computed(
  () =>
    props.definition.questions.filter((q) => {
      const a = answers.value[q.id];
      return (
        a !== null &&
        a !== undefined &&
        a !== "" &&
        (!Array.isArray(a) || a.length > 0)
      );
    }).length,
);
function edit() {
  if (!busy.value) idempotency = crypto.randomUUID();
}
async function submit() {
  error.value = "";
  errors.value = {};
  for (const q of props.definition.questions) {
    const a = answers.value[q.id];
    if (
      q.required &&
      (a === null ||
        a === undefined ||
        a === "" ||
        (Array.isArray(a) && !a.length))
    )
      errors.value[q.id] = "Pertanyaan ini wajib diisi.";
  }
  if (Object.keys(errors.value).length) {
    error.value = "Lengkapi pertanyaan wajib sebelum mengirim.";
    document
      .querySelector('[data-error="true"]')
      ?.scrollIntoView({ behavior: "smooth", block: "center" });
    return;
  }
  if (props.preview) {
    previewDone.value = true;
    return;
  }
  busy.value = true;
  try {
    const result = await api(
      `/public/surveys/${props.token}/responses`,
      "POST",
      { version_id: props.versionId, answers: answers.value },
      { "Idempotency-Key": idempotency },
    );
    success.value = result.message;
    submitted.value = true;
  } catch (e) {
    error.value = (e as Error).message;
    if (e instanceof ApiError) errors.value = e.fields;
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <div class="respondent-form">
    <template v-if="submitted || previewDone"
      ><div class="form-success">
        <span><Check :size="35" /></span
        ><span class="eyebrow">{{
          preview ? "PREVIEW SELESAI" : "YOUR VOICE MAKES A DIFFERENCE"
        }}</span>
        <h1>
          {{
            preview ? "Formulir siap untuk dicoba." : "Jawaban Anda berarti."
          }}
        </h1>
        <p>
          {{
            preview
              ? "Ini adalah simulasi. Tidak ada respons yang disimpan."
              : success || "Terima kasih! Jawaban Anda telah tersimpan."
          }}
        </p>
        <button v-if="preview" class="btn primary" @click="previewDone = false">
          Kembali ke preview
        </button>
      </div></template
    ><template v-else
      ><div class="form-intro">
        <span class="eyebrow">A MOMENT TO SHARE YOUR PERSPECTIVE</span>
        <h1>{{ definition.title }}</h1>
        <p>{{ definition.description }}</p>
        <div class="form-meta">
          <span>{{ definition.questions.length }} pertanyaan</span><i></i
          ><span
            >±
            {{
              Math.max(1, Math.ceil(definition.questions.length * 0.4))
            }}
            menit</span
          ><span class="required-legend">* Wajib diisi</span>
        </div>
      </div>
      <div class="form-progress">
        <i
          :style="{
            width:
              (completed / Math.max(definition.questions.length, 1)) * 100 +
              '%',
          }"
        ></i>
      </div>
      <form @submit.prevent="submit">
        <div
          v-for="(q, index) in definition.questions"
          :key="q.id"
          :class="['public-question', { 'has-error': errors[q.id] }]"
          :data-error="Boolean(errors[q.id])"
        >
          <div class="question-title">
            <span class="question-number">{{
              String(index + 1).padStart(2, "0")
            }}</span
            ><label :for="'q-' + q.id"
              >{{ q.title }}
              <span v-if="q.required" class="required-mark">*</span></label
            >
          </div>
          <QuestionField
            :question="q"
            :model-value="answers[q.id]"
            :token="token"
            :preview="preview"
            @update:model-value="
              answers[q.id] = $event;
              edit();
              delete errors[q.id];
            "
            @uploading="uploads += $event ? 1 : -1"
          /><span v-if="errors[q.id]" class="field-error">{{
            errors[q.id]
          }}</span>
        </div>
        <div class="form-submit-area">
          <div v-if="error" class="error-box" role="alert">{{ error }}</div>
          <button class="btn primary" :disabled="busy || uploads > 0">
            {{
              uploads > 0
                ? "Menunggu upload..."
                : busy
                  ? "Menyimpan jawaban..."
                  : preview
                    ? "Simulasikan pengiriman"
                    : "Kirim jawaban"
            }}<ArrowRight :size="18" /></button
          ><small
            ><LockKeyhole :size="13" />Jawaban hanya dapat dilihat oleh tim yang
            berizin.</small
          >
        </div>
      </form></template
    >
    <div class="form-powered">
      Powered by <strong><span>▰</span> SurveyHub.</strong>
    </div>
  </div>
</template>

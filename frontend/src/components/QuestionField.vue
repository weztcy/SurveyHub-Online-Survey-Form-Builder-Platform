<script setup lang="ts">
import { computed, ref } from "vue";
import { Star, Upload, FileCheck2, X } from "lucide-vue-next";
import type { Question } from "../lib/types";
import { api } from "../lib/api";
const props = defineProps<{
    question: Question;
    modelValue: unknown;
    token?: string;
    preview?: boolean;
  }>(),
  emit = defineEmits<{
    "update:modelValue": [value: unknown];
    uploading: [value: boolean];
  }>();
const uploading = ref(false),
  fileName = ref(""),
  error = ref(""),
  selected = computed(() =>
    Array.isArray(props.modelValue) ? props.modelValue : [],
  );
const range = computed(() =>
  Array.from(
    { length: props.question.config.max - props.question.config.min + 1 },
    (_, i) => props.question.config.min + i,
  ),
);
function set(v: unknown) {
  emit("update:modelValue", v);
}
function checkbox(o: string, checked: boolean) {
  set(checked ? [...selected.value, o] : selected.value.filter((x) => x !== o));
}
async function file(e: Event) {
  const f = (e.target as HTMLInputElement).files?.[0];
  if (!f) return;
  set(null);
  fileName.value = "";
  error.value = "";
  if (f.size > (props.question.config.max_mb || 5) * 1024 * 1024) {
    error.value = "Ukuran file melebihi batas.";
    return;
  }
  if (props.preview) {
    fileName.value = f.name;
    set("preview-file");
    return;
  }
  uploading.value = true;
  emit("uploading", true);
  try {
    const form = new FormData();
    form.append("question_id", props.question.id);
    form.append("file", f);
    const result = await api(
      `/public/surveys/${props.token}/uploads`,
      "POST",
      form,
    );
    fileName.value = result.filename;
    set(result.id);
  } catch (e) {
    error.value = (e as Error).message;
  } finally {
    uploading.value = false;
    emit("uploading", false);
  }
}
</script>
<template>
  <div class="question-field">
    <input
      v-if="question.type === 'short'"
      :id="'q-' + question.id"
      :value="modelValue"
      :minlength="question.config.min || undefined"
      :maxlength="question.config.max || undefined"
      placeholder="Jawaban Anda..."
      @input="set(($event.target as HTMLInputElement).value)"
    /><textarea
      v-else-if="question.type === 'paragraph'"
      :id="'q-' + question.id"
      :value="modelValue as string"
      :minlength="question.config.min || undefined"
      :maxlength="question.config.max || undefined"
      rows="4"
      placeholder="Bagikan pendapat Anda..."
      @input="set(($event.target as HTMLTextAreaElement).value)"
    ></textarea>
    <div
      v-else-if="question.type === 'multiple' || question.type === 'checkbox'"
      class="choice-options"
    >
      <label
        v-for="(o, i) in question.config.options"
        :key="i"
        :class="[
          'choice-option',
          {
            chosen:
              question.type === 'checkbox'
                ? selected.includes(o)
                : modelValue === o,
          },
        ]"
        ><input
          :type="question.type === 'checkbox' ? 'checkbox' : 'radio'"
          :name="question.id"
          :value="o"
          :checked="
            question.type === 'checkbox'
              ? selected.includes(o)
              : modelValue === o
          "
          @change="
            question.type === 'checkbox'
              ? checkbox(o, ($event.target as HTMLInputElement).checked)
              : set(o)
          "
        /><span>{{ o }}</span
        ><span class="option-index">{{
          String.fromCharCode(65 + i)
        }}</span></label
      ><small
        v-if="
          question.type === 'checkbox' &&
          (question.config.min || question.config.max)
        "
        >Pilih {{ question.config.min || 0 }}–{{
          question.config.max || question.config.options?.length
        }}
        opsi.</small
      >
    </div>
    <select
      v-else-if="question.type === 'dropdown'"
      :id="'q-' + question.id"
      :value="modelValue || ''"
      @change="set(($event.target as HTMLSelectElement).value)"
    >
      <option value="" disabled>Pilih jawaban...</option>
      <option v-for="o in question.config.options" :key="o">{{ o }}</option>
    </select>
    <div
      v-else-if="question.type === 'rating'"
      class="rating-input"
      role="group"
      :aria-label="question.title"
    >
      <button
        v-for="n in range"
        :key="n"
        type="button"
        :aria-label="n + ' bintang'"
        :aria-pressed="modelValue === n"
        :class="{ selected: Number(modelValue) >= n }"
        @click="set(n)"
      >
        <Star
          :size="29"
          :fill="Number(modelValue) >= n ? 'currentColor' : 'none'"
        /><small>{{ n }}</small>
      </button>
    </div>
    <div v-else-if="question.type === 'scale'" class="scale-input">
      <div role="group" :aria-label="question.title">
        <button
          v-for="n in range"
          :key="n"
          type="button"
          :class="{ selected: modelValue === n }"
          :aria-pressed="modelValue === n"
          @click="set(n)"
        >
          {{ n }}
        </button>
      </div>
      <p>
        <span>{{ question.config.min_label }}</span><span>{{
          question.config.max_label
        }}</span>
      </p>
    </div>
    <input
      v-else-if="question.type === 'date'"
      :id="'q-' + question.id"
      type="date"
      :value="modelValue"
      :min="question.config.min_date"
      :max="question.config.max_date"
      @input="set(($event.target as HTMLInputElement).value)"
    />
    <div v-else-if="question.type === 'file'" class="upload-zone">
      <label :for="'q-' + question.id"
        ><FileCheck2 v-if="fileName" :size="25" /><Upload
          v-else
          :size="25" /><strong>{{
          uploading ? "Mengunggah..." : fileName || "Klik untuk memilih file"
        }}</strong
        ><small
          >{{ question.config.allowed?.join(", ").toUpperCase() }} · Maks.
          {{ question.config.max_mb }} MB</small
        ><input
          :id="'q-' + question.id"
          type="file"
          :accept="question.config.allowed?.map((v) => '.' + v).join(',')"
          :disabled="uploading"
          @change="file" /></label
      ><button
        v-if="fileName"
        class="text-link"
        type="button"
        @click="
          fileName = '';
          set(null);
        "
      >
        Hapus pilihan
      </button>
    </div>
    <span v-if="error" class="field-error" role="alert">{{ error }}</span>
  </div>
</template>

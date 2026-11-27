<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import {
  Plus,
  GripVertical,
  ArrowUp,
  ArrowDown,
  Copy,
  Trash2,
  Check,
  Save,
  Settings2,
  ChevronDown,
} from "lucide-vue-next";
import { api, ApiError } from "../lib/api";
import type { Question, Survey } from "../lib/types";
import { newQuestion, questionTypes } from "../lib/types";
import { toast } from "../lib/state";
import QuestionField from "./QuestionField.vue";
const props = defineProps<{ survey: Survey; editable: boolean }>(),
  emit = defineEmits<{ saved: [survey: Survey]; dirty: [value: boolean] }>();
const title = ref(props.survey.title),
  description = ref(props.survey.description),
  questions = ref<Question[]>(
    JSON.parse(JSON.stringify(props.survey.questions)),
  ),
  selected = ref(questions.value[0]?.id || ""),
  saving = ref(false),
  error = ref(""),
  fields = ref<Record<string, string>>({}),
  savedSnapshot = ref(""),
  drag = ref(-1);
function snapshot() {
  return JSON.stringify({
    title: title.value,
    description: description.value,
    questions: questions.value,
  });
}
savedSnapshot.value = snapshot();
const dirty = computed(() => snapshot() !== savedSnapshot.value),
  q = computed(() => questions.value.find((q) => q.id === selected.value)),
  locked = computed(
    () =>
      !props.editable || ["closed", "archived"].includes(props.survey.status),
  );
watch(dirty, (v) => emit("dirty", v));
function beforeUnload(e: BeforeUnloadEvent) {
  if (dirty.value) {
    e.preventDefault();
    e.returnValue = "";
  }
}
onMounted(() => window.addEventListener("beforeunload", beforeUnload));
onBeforeUnmount(() => window.removeEventListener("beforeunload", beforeUnload));
function add(type: string) {
  const item = newQuestion(type);
  questions.value.push(item);
  selected.value = item.id;
}
function move(index: number, delta: number) {
  const to = index + delta;
  if (to < 0 || to >= questions.value.length) return;
  const item = questions.value.splice(index, 1)[0]!;
  questions.value.splice(to, 0, item);
}
function drop(index: number) {
  if (drag.value < 0) return;
  const item = questions.value.splice(drag.value, 1)[0]!;
  questions.value.splice(index, 0, item);
  drag.value = -1;
}
function duplicate(index: number) {
  const item = structuredClone(
    JSON.parse(JSON.stringify(questions.value[index])),
  );
  item.id = crypto.randomUUID();
  questions.value.splice(index + 1, 0, item);
  selected.value = item.id;
}
async function save() {
  if (!dirty.value) return true;
  saving.value = true;
  error.value = "";
  fields.value = {};
  try {
    const result = await api<Survey>(
      `/surveys/${props.survey.id}/builder`,
      "PUT",
      {
        title: title.value,
        description: description.value,
        questions: questions.value,
        revision: props.survey.revision,
      },
    );
    savedSnapshot.value = snapshot();
    emit("saved", result);
    emit("dirty", false);
    toast(
      "Perubahan builder tersimpan. Publikasikan untuk memperbarui formulir.",
    );
    return true;
  } catch (e) {
    error.value = (e as Error).message;
    if (e instanceof ApiError) fields.value = e.fields;
    return false;
  } finally {
    saving.value = false;
  }
}
defineExpose({ save, dirty });
</script>
<template>
  <div class="builder-layout">
    <aside class="question-palette panel">
      <span class="eyebrow">BUILD SOMETHING MEANINGFUL</span>
      <h3>Tambah pertanyaan</h3>
      <p>Pilih tipe untuk mulai.</p>
      <button
        v-for="type in questionTypes"
        :key="type.id"
        :disabled="locked"
        @click="add(type.id)"
      >
        <span>{{ type.symbol }}</span
        >{{ type.label }}<Plus :size="14" />
      </button>
      <div class="builder-tip">
        <span>✳</span><strong>Keep it simple.</strong>
        <p>Pertanyaan yang jelas menghasilkan jawaban yang lebih bermakna.</p>
      </div>
    </aside>
    <section class="builder-canvas">
      <div class="builder-savebar">
        <span :class="{ unsaved: dirty }"
          ><i></i
          >{{
            saving
              ? "Menyimpan..."
              : dirty
                ? "Perubahan belum disimpan"
                : "Semua perubahan tersimpan"
          }}</span
        ><button
          class="btn primary small"
          :disabled="!dirty || saving || locked"
          @click="save"
        >
          <Save :size="15" />Simpan
        </button>
      </div>
      <div v-if="locked" class="info-box">
        {{
          !editable
            ? "Anda memiliki akses baca."
            : "Buka kembali atau pulihkan survei untuk mengedit pertanyaan."
        }}
      </div>
      <div v-if="error" class="error-box">
        {{ error }}
        <ul v-if="Object.keys(fields).length">
          <li v-for="(v, k) in fields" :key="k">{{ v }}</li>
        </ul>
      </div>
      <div class="builder-intro panel">
        <span class="eyebrow">YOUR SURVEY</span
        ><input
          v-model="title"
          aria-label="Judul survei"
          class="survey-title-input"
          :disabled="locked"
          maxlength="200"
        /><textarea
          v-model="description"
          aria-label="Deskripsi survei"
          placeholder="Tambahkan deskripsi untuk responden..."
          rows="2"
          :disabled="locked"
        ></textarea>
      </div>
      <div
        v-for="(item, index) in questions"
        :key="item.id"
        :class="['question-editor panel', { selected: selected === item.id }]"
        :draggable="!locked"
        @dragstart="drag = index"
        @dragover.prevent
        @drop.prevent="drop(index)"
        @click="selected = item.id"
      >
        <div class="question-editor-tools">
          <span
            ><GripVertical :size="16" />{{
              String(index + 1).padStart(2, "0")
            }}
            · {{ questionTypes.find((t) => t.id === item.type)?.label }}</span
          >
          <div v-if="!locked">
            <button
              class="icon-button"
              aria-label="Pindah ke atas"
              :disabled="index === 0"
              @click.stop="move(index, -1)"
            >
              <ArrowUp :size="14" /></button
            ><button
              class="icon-button"
              aria-label="Pindah ke bawah"
              :disabled="index === questions.length - 1"
              @click.stop="move(index, 1)"
            >
              <ArrowDown :size="14" /></button
            ><button
              class="icon-button"
              aria-label="Duplikat pertanyaan"
              @click.stop="duplicate(index)"
            >
              <Copy :size="14" /></button
            ><button
              class="icon-button danger-text"
              aria-label="Hapus pertanyaan"
              @click.stop="questions.splice(index, 1)"
            >
              <Trash2 :size="14" />
            </button>
          </div>
        </div>
        <input
          v-model="item.title"
          class="question-title-input"
          aria-label="Teks pertanyaan"
          :disabled="locked"
          maxlength="1000"
        />
        <div class="builder-input-preview">
          <QuestionField :question="item" :model-value="null" preview />
        </div>
        <div class="question-editor-bottom">
          <span v-if="fields[item.id]" class="field-error">{{
            fields[item.id]
          }}</span
          ><span v-else class="text-muted">{{
            item.type === "file"
              ? "File tersimpan secara privat"
              : "Klik untuk mengatur pertanyaan"
          }}</span
          ><label class="switch-label"
            >Wajib diisi
            <input
              v-model="item.required"
              type="checkbox"
              role="switch"
              :disabled="locked"
          /></label>
        </div>
      </div>
      <button v-if="!locked" class="add-question-dashed" @click="add('short')">
        <Plus :size="18" />Tambah pertanyaan
      </button>
      <div v-if="!questions.length" class="empty-state">
        <span class="empty-spark">✳</span>
        <h3>Pertanyaan pertama Anda.</h3>
        <p>Pilih tipe pertanyaan di panel kiri untuk memulai cerita.</p>
      </div>
    </section>
    <aside class="question-config panel">
      <span class="eyebrow">THE DETAILS MATTER</span>
      <h3><Settings2 :size="17" />Pengaturan pertanyaan</h3>
      <template v-if="q"
        ><label
          >Tipe pertanyaan<select
            v-model="q.type"
            :disabled="locked"
            @change="q.config = newQuestion(q.type).config"
          >
            <option
              v-for="type in questionTypes"
              :key="type.id"
              :value="type.id"
            >
              {{ type.label }}
            </option>
          </select></label
        >
        <fieldset :disabled="locked">
          <template v-if="['multiple', 'checkbox', 'dropdown'].includes(q.type)"
            ><label>Opsi jawaban</label>
            <div
              v-for="(_, i) in q.config.options"
              :key="i"
              class="option-edit"
            >
              <input
                v-model="q.config.options![i]"
                :aria-label="'Opsi ' + (i + 1)"
              /><button
                class="icon-button"
                type="button"
                aria-label="Naikkan opsi"
                :disabled="i === 0"
                @click="
                  [q.config.options![i - 1], q.config.options![i]] = [
                    q.config.options![i]!,
                    q.config.options![i - 1]!,
                  ]
                "
              >
                <ArrowUp :size="13" /></button
              ><button
                class="icon-button"
                type="button"
                aria-label="Hapus opsi"
                @click="q.config.options!.splice(i, 1)"
              >
                <Trash2 :size="13" />
              </button>
            </div>
            <button
              class="text-link"
              @click="
                q.config.options!.push('Opsi ' + (q.config.options!.length + 1))
              "
            >
              <Plus :size="14" />Tambah opsi
            </button></template
          ><template
            v-if="
              ['short', 'paragraph', 'checkbox', 'rating', 'scale'].includes(
                q.type,
              )
            "
            ><div class="field-two">
              <label
                >{{
                  ["short", "paragraph"].includes(q.type)
                    ? "Min. karakter"
                    : "Minimum"
                }}<input
                  v-model.number="q.config.min"
                  type="number"
                  min="0" /></label
              ><label
                >{{
                  ["short", "paragraph"].includes(q.type)
                    ? "Maks. karakter"
                    : "Maksimum"
                }}<input v-model.number="q.config.max" type="number" min="0"
              /></label>
            </div>
            <small v-if="['short', 'paragraph', 'checkbox'].includes(q.type)"
              >Maksimum 0 berarti tanpa batas.</small
            ></template
          ><template v-if="['rating', 'scale'].includes(q.type)"
            ><label
              >Label minimum<input
                v-model="q.config.min_label"
                placeholder="Kurang baik" /></label
            ><label
              >Label maksimum<input
                v-model="q.config.max_label"
                placeholder="Sangat baik" /></label></template
          ><template v-if="q.type === 'date'"
            ><label
              >Tanggal paling awal<input
                v-model="q.config.min_date"
                type="date" /></label
            ><label
              >Tanggal paling akhir<input
                v-model="q.config.max_date"
                type="date" /></label></template
          ><template v-if="q.type === 'file'"
            ><label
              >Ukuran maksimum (MB)<input
                v-model.number="q.config.max_mb"
                type="number"
                min="1"
                max="5" /></label
            ><label>Tipe file yang diizinkan</label
            ><label
              v-for="ext in ['pdf', 'png', 'jpg', 'txt']"
              :key="ext"
              class="check-row"
              ><input
                v-model="q.config.allowed"
                type="checkbox"
                :value="ext"
              />{{ ext.toUpperCase() }}</label
            ><small
              >File diperiksa berdasarkan isi, ekstensi, dan ukuran.</small
            ></template
          >
        </fieldset>
        <div class="config-tip">
          Perubahan tersimpan sebagai draft. Gunakan
          <strong>Publikasikan versi</strong> untuk memperbarui formulir publik.
        </div></template
      >
      <p v-else class="empty-inline">
        Pilih sebuah pertanyaan untuk mengatur detailnya.
      </p>
    </aside>
  </div>
</template>

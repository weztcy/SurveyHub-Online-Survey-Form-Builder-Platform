<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import { X, ArrowRight, FilePlus2 } from "lucide-vue-next";
import { api } from "../lib/api";
import { state, toast } from "../lib/state";
import type { Question } from "../lib/types";
const props = defineProps<{
    initial?: {
      title: string;
      description: string;
      category: string;
      questions: Question[];
    };
  }>(),
  emit = defineEmits<{ close: []; created: [] }>(),
  router = useRouter();
const title = ref(props.initial?.title || ""),
  description = ref(props.initial?.description || ""),
  category = ref(props.initial?.category || "General survey"),
  busy = ref(false),
  error = ref("");
async function create() {
  busy.value = true;
  try {
    const survey = await api(
      `/workspaces/${state.workspaceId}/surveys`,
      "POST",
      {
        title: title.value,
        description: description.value,
        category: category.value,
        questions: props.initial?.questions || [],
      },
    );
    toast("Survei baru siap dibangun.");
    emit("created");
    emit("close");
    router.push("/surveys/" + survey.id + "/builder");
  } catch (e) {
    error.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <div
    class="modal-overlay"
    @click.self="emit('close')"
    @keydown.esc="emit('close')"
  >
    <section
      class="modal"
      role="dialog"
      aria-modal="true"
      aria-labelledby="new-survey"
    >
      <button
        class="modal-close icon-button"
        aria-label="Tutup"
        @click="emit('close')"
      >
        <X :size="20" /></button
      ><span class="modal-symbol"><FilePlus2 :size="24" /></span
      ><span class="eyebrow">MAKE ROOM FOR CURIOSITY</span>
      <h2 id="new-survey">Mulai dengan sebuah ide.</h2>
      <p>Beri nama survei Anda. Pertanyaan hebat menyusul.</p>
      <form @submit.prevent="create">
        <div v-if="error" class="error-box">{{ error }}</div>
        <label
          >Judul survei<input
            v-model="title"
            autofocus
            required
            maxlength="200"
            placeholder="Misalnya, Customer Feedback" /></label
        ><label
          >Deskripsi<textarea
            v-model="description"
            rows="3"
            placeholder="Ceritakan tujuan survei kepada responden..."
          ></textarea></label
        ><label
          >Kategori<select v-model="category">
            <option
              v-for="c in [
                'General survey',
                'Customer experience',
                'Human resources',
                'Product research',
                'Events',
                'User research',
                'Marketing',
                'Community',
              ]"
              :key="c"
            >
              {{ c }}
            </option>
          </select></label
        >
        <div class="modal-actions">
          <button type="button" class="btn" @click="emit('close')">Batal</button
          ><button class="btn primary" :disabled="busy">
            {{ busy ? "Membuat..." : "Buka builder" }}<ArrowRight :size="16" />
          </button>
        </div>
      </form>
    </section>
  </div>
</template>

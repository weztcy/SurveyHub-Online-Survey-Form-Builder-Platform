<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { LockKeyhole, Clock3 } from "lucide-vue-next";
import { api, date } from "../lib/api";
import { availabilityLabels } from "../lib/types";
import SurveyForm from "../components/SurveyForm.vue";
const route = useRoute(),
  data = ref<any>(null),
  error = ref("");
onMounted(async () => {
  try {
    data.value = await api("/public/surveys/" + route.params.token);
  } catch (e) {
    error.value = (e as Error).message;
  }
});
</script>
<template>
  <main class="public-page">
    <div class="public-top">
      <a href="/login" class="brand"
        ><span class="brand-mark"><i></i><i></i><i></i></span>SurveyHub.</a
      ><span>Your perspective matters.</span>
    </div>
    <div v-if="error" class="public-unavailable">
      <LockKeyhole :size="36" />
      <h1>Survei belum tersedia.</h1>
      <p>{{ error }}</p>
      <a class="btn" href="/login">Ke SurveyHub</a>
    </div>
    <div v-else-if="!data" class="loading-block">
      <span class="spinner"></span>Menyiapkan pertanyaan...
    </div>
    <SurveyForm
      v-else-if="data.availability === 'accepting'"
      :definition="data.definition"
      :token="String(route.params.token)"
      :version-id="data.version_id"
    />
    <div v-else class="public-unavailable">
      <Clock3 :size="38" /><span class="eyebrow">{{
        data.definition.title
      }}</span>
      <h1>
        {{ availabilityLabels[data.availability] || "Survei tidak tersedia" }}
      </h1>
      <p v-if="data.availability === 'scheduled'">
        Mulai {{ date(data.start_at, true, data.timezone) }} ({{
          data.timezone
        }})
      </p>
      <p v-else>
        Terima kasih atas ketertarikan Anda. Hubungi penyelenggara untuk
        informasi lebih lanjut.
      </p>
    </div>
  </main>
</template>

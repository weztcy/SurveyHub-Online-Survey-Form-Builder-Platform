<script setup lang="ts">
import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Users, ArrowRight } from "lucide-vue-next";
import { api } from "../lib/api";
import { loadWorkspaces, state, toast } from "../lib/state";
const route = useRoute(),
  router = useRouter(),
  error = ref(""),
  busy = ref(false);
async function accept() {
  busy.value = true;
  try {
    await api("/invitations/accept", "POST", {
      token: String(route.query.token || ""),
    });
    await loadWorkspaces();
    toast("Anda sudah bergabung dengan workspace.");
    router.push("/team");
  } catch (e) {
    error.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <section class="panel invite-landing">
    <span class="modal-symbol"><Users :size="28" /></span
    ><span class="eyebrow">A NEW PERSPECTIVE JOINS THE TEAM</span>
    <h1>Anda diundang berkolaborasi.</h1>
    <p>
      Terima undangan menggunakan akun dengan email yang diundang.<br />Anda
      sedang masuk sebagai <strong>{{ state.user?.email }}</strong>.
    </p>
    <div v-if="error" class="error-box">{{ error }}</div>
    <button class="btn primary" :disabled="busy" @click="accept">
      {{ busy ? "Menghubungkan..." : "Terima undangan"
      }}<ArrowRight :size="17" />
    </button>
  </section>
</template>

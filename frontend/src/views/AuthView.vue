<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowRight,
  ArrowUpRight,
  Eye,
  EyeOff,
  Check,
  ArrowLeft,
} from "lucide-vue-next";
import { api } from "../lib/api";
import { loadWorkspaces, state, toast } from "../lib/state";
const route = useRoute(),
  router = useRouter(),
  name = ref(""),
  email = ref(""),
  password = ref(""),
  show = ref(false),
  busy = ref(false),
  error = ref(""),
  sent = ref(false);
const mode = computed(() => route.path),
  register = computed(() => mode.value === "/register"),
  forgot = computed(() => mode.value === "/forgot-password"),
  reset = computed(() => mode.value === "/reset-password");
async function submit() {
  busy.value = true;
  error.value = "";
  try {
    if (forgot.value) {
      await api("/auth/forgot-password", "POST", { email: email.value });
      sent.value = true;
    } else if (reset.value) {
      await api("/auth/reset-password", "POST", {
        token: route.query.token,
        password: password.value,
      });
      toast("Kata sandi diperbarui. Silakan masuk.");
      router.push("/login");
    } else {
      state.user = await api(
        register.value ? "/auth/register" : "/auth/login",
        "POST",
        {
          ...(register.value ? { name: name.value } : {}),
          email: email.value,
          password: password.value,
        },
      );
      await loadWorkspaces();
      const next = String(route.query.next || "/");
      router.push(next.startsWith("/") && !next.startsWith("//") ? next : "/");
    }
  } catch (e) {
    error.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}
function demo(role: string) {
  email.value = role + "@surveyhub.demo";
  password.value = "SurveyHub2026!";
  submit();
}
</script>
<template>
  <div class="auth-page">
    <aside class="auth-story">
      <a href="/" class="brand light"
        ><span class="brand-mark"><i></i><i></i><i></i></span>SurveyHub.</a
      >
      <div class="auth-copy">
        <span class="eyebrow light">EVERY RESPONSE IS A NEW PERSPECTIVE</span>
        <h1>It starts with<br />a good question<span>.</span></h1>
        <p>
          Ide besar dimulai dari mendengarkan.<br />Buat survei yang bermakna,
          temukan insight,<br />dan tumbuh bersama audiens Anda.
        </p>
        <div class="auth-illustration">
          <div class="float-survey">
            <span class="mini-label">A little curiosity goes a long way</span>
            <h3>How was your experience?</h3>
            <div class="rating-faces">
              <span>☹</span><span>☹</span><span>😐</span><span>☺</span
              ><span class="chosen">☺</span>
            </div>
            <div class="mini-line"></div>
            <div class="mini-line short"></div>
            <span class="mini-submit"
              >Send a little insight <ArrowUpRight :size="15"
            /></span>
          </div>
          <div class="float-response">
            <span class="response-check"><Check :size="18" /></span>
            <div>
              <strong>Your voice matters.</strong
              ><small>Another perspective, received.</small>
            </div>
          </div>
          <span class="auth-asterisk">✳</span>
        </div>
      </div>
      <div class="auth-story-footer">
        <span>Simple to create. Meaningful to share.</span
        ><span>© {{ new Date().getFullYear() }} SurveyHub</span>
      </div>
    </aside>
    <main class="auth-form-area">
      <div class="auth-form">
        <RouterLink v-if="forgot || reset" to="/login" class="text-link"
          ><ArrowLeft :size="16" />Kembali ke login</RouterLink
        ><span class="eyebrow">YOUR NEXT INSIGHT AWAITS</span>
        <h2>
          {{
            forgot
              ? "Lupa kata sandi?"
              : reset
                ? "Buat kata sandi baru"
                : register
                  ? "Ruang untuk ide Anda."
                  : "Selamat datang kembali."
          }}
        </h2>
        <p class="text-muted">
          {{
            forgot
              ? "Kami akan mengirimkan instruksi untuk mengatur ulang kata sandi."
              : reset
                ? "Pilih kata sandi yang kuat untuk melindungi akun Anda."
                : register
                  ? "Mulai mendengarkan, satu pertanyaan pada satu waktu."
                  : "Masuk dan lanjutkan percakapan dengan audiens Anda."
          }}
        </p>
        <div v-if="sent" class="success-box">
          <Check :size="22" />Jika email terdaftar, instruksi reset telah
          dikirim. Pada development, email tersedia di folder backend/data/mail.
        </div>
        <form v-else @submit.prevent="submit">
          <div v-if="error" class="error-box" role="alert">{{ error }}</div>
          <label v-if="register"
            >Nama lengkap<input
              v-model="name"
              required
              maxlength="100"
              autocomplete="name"
              placeholder="Nama Anda" /></label
          ><label v-if="!reset"
            >Alamat email<input
              v-model="email"
              type="email"
              required
              autocomplete="email"
              placeholder="nama@perusahaan.com" /></label
          ><label v-if="!forgot"
            ><span class="label-row"
              >Kata sandi
              <RouterLink v-if="!register && !reset" to="/forgot-password"
                >Lupa kata sandi?</RouterLink
              ></span
            ><span class="password-field"
              ><input
                v-model="password"
                :type="show ? 'text' : 'password'"
                required
                :minlength="register || reset ? 10 : 1"
                :autocomplete="
                  register || reset ? 'new-password' : 'current-password'
                "
                placeholder="Masukkan kata sandi" /><button
                type="button"
                class="icon-button"
                :aria-label="
                  show ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'
                "
                @click="show = !show"
              >
                <EyeOff v-if="show" :size="17" /><Eye
                  v-else
                  :size="17"
                /></button></span
            ><small v-if="register || reset"
              >Minimal 10 karakter, huruf besar, huruf kecil, dan angka.</small
            ></label
          ><button class="btn primary full" :disabled="busy">
            {{
              busy
                ? "Memproses..."
                : forgot
                  ? "Kirim instruksi reset"
                  : reset
                    ? "Simpan kata sandi"
                    : register
                      ? "Buat akun"
                      : "Masuk ke workspace"
            }}<ArrowRight :size="17" />
          </button>
        </form>
        <p v-if="!forgot && !reset" class="auth-switch">
          {{ register ? "Sudah punya akun?" : "Belum punya akun?" }}
          <RouterLink
            :to="{
              path: register ? '/login' : '/register',
              query: route.query,
            }"
            >{{ register ? "Masuk" : "Daftar gratis" }}
            <ArrowUpRight :size="13"
          /></RouterLink>
        </p>
        <div v-if="!register && !forgot && !reset" class="demo-login">
          <span>COBA WORKSPACE DEMO</span>
          <div>
            <button :disabled="busy" @click="demo('dimas')">
              Owner <ArrowUpRight :size="13" /></button
            ><button :disabled="busy" @click="demo('nadia')">
              Editor <ArrowUpRight :size="13" /></button
            ><button :disabled="busy" @click="demo('raka')">
              Analyst <ArrowUpRight :size="13" />
            </button>
          </div>
          <small>Survei, respons, dan tim siap untuk dieksplorasi.</small>
        </div>
        <div class="auth-footnote">
          <span class="footnote-icon">✳</span> Your questions. Better answers.
        </div>
      </div>
    </main>
  </div>
</template>

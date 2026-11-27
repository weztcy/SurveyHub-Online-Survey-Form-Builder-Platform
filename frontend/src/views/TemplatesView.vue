<script setup lang="ts">
import { computed, ref } from "vue";
import {
  ArrowUpRight,
  MessagesSquare,
  Users,
  CalendarDays,
  Lightbulb,
  Heart,
  Star,
  FileText,
  Eye,
  X,
} from "lucide-vue-next";
import type { Question } from "../lib/types";
import { newQuestion } from "../lib/types";
import { can } from "../lib/state";
import CreateSurvey from "../components/CreateSurvey.vue";
import SurveyForm from "../components/SurveyForm.vue";
const category = ref("Semua template"),
  selected = ref<any>(null),
  preview = ref<any>(null);
function question(
  type: string,
  title: string,
  options?: string[],
  required = true,
) {
  const q = newQuestion(type);
  q.title = title;
  q.required = required;
  if (options) q.config.options = options;
  return q;
}
const templates = [
  {
    title: "Customer Satisfaction",
    description:
      "Kenali apa yang membuat pelanggan kembali, dan apa yang bisa Anda tingkatkan.",
    category: "Customer experience",
    color: "green",
    icon: MessagesSquare,
    questions: [
      question("short", "Siapa nama Anda?", undefined, false),
      question("rating", "Seberapa puas Anda dengan layanan kami?"),
      question("multiple", "Apa yang paling berkesan?", [
        "Kualitas produk",
        "Layanan pelanggan",
        "Kemudahan proses",
        "Harga",
      ]),
      question("scale", "Seberapa mungkin Anda merekomendasikan kami?"),
      question("paragraph", "Apa yang bisa kami tingkatkan?", undefined, false),
    ],
  },
  {
    title: "Employee Engagement",
    description:
      "Bangun budaya kerja yang mendengarkan dan memberi ruang untuk tumbuh.",
    category: "Human resources",
    color: "purple",
    icon: Users,
    questions: [
      question("dropdown", "Tim mana yang Anda wakili?", [
        "Design",
        "Engineering",
        "Marketing",
        "Operations",
      ]),
      question("rating", "Bagaimana pengalaman kerja Anda saat ini?"),
      question("checkbox", "Apa yang mendukung produktivitas Anda?", [
        "Fleksibilitas",
        "Kolaborasi",
        "Tools",
        "Dukungan atasan",
      ]),
      question(
        "paragraph",
        "Apa satu hal yang ingin Anda ubah?",
        undefined,
        false,
      ),
    ],
  },
  {
    title: "Event Registration",
    description:
      "Dari undangan pertama hingga hari H, buat pendaftaran terasa mudah.",
    category: "Events",
    color: "blue",
    icon: CalendarDays,
    questions: [
      question("short", "Nama lengkap"),
      question("short", "Alamat email"),
      question("dropdown", "Sesi yang ingin diikuti?", [
        "Sesi pagi",
        "Sesi siang",
        "Sesi sore",
      ]),
      question("date", "Tanggal kehadiran"),
      question("paragraph", "Kebutuhan khusus atau catatan?", undefined, false),
    ],
  },
  {
    title: "Product Discovery",
    description:
      "Temukan kebutuhan nyata sebelum mewujudkan ide besar berikutnya.",
    category: "Product research",
    color: "orange",
    icon: Lightbulb,
    questions: [
      question("multiple", "Seberapa sering Anda menghadapi masalah ini?", [
        "Setiap hari",
        "Setiap minggu",
        "Setiap bulan",
        "Jarang",
      ]),
      question("paragraph", "Ceritakan tantangan terbesar Anda."),
      question("rating", "Seberapa membantu solusi yang ada?"),
      question("file", "Tambahkan referensi jika ada.", undefined, false),
    ],
  },
  {
    title: "Website Experience",
    description:
      "Jelajahi pengalaman pengunjung, dari klik pertama hingga tujuan terakhir.",
    category: "User research",
    color: "rose",
    icon: Eye,
    questions: [
      question("rating", "Seberapa mudah menemukan informasi?"),
      question("multiple", "Perangkat apa yang Anda gunakan?", [
        "Desktop",
        "Tablet",
        "Ponsel",
      ]),
      question("paragraph", "Apa yang membingungkan?", undefined, false),
      question("file", "Upload tangkapan layar.", undefined, false),
    ],
  },
  {
    title: "Community Pulse",
    description:
      "Dengarkan komunitas dan temukan cara baru untuk saling terhubung.",
    category: "Community",
    color: "lime",
    icon: Heart,
    questions: [
      question("short", "Nama panggilan", undefined, false),
      question("checkbox", "Topik apa yang Anda minati?", [
        "Desain",
        "Teknologi",
        "Bisnis",
        "Kreativitas",
      ]),
      question("rating", "Bagaimana pengalaman komunitas Anda?"),
      question(
        "paragraph",
        "Ide untuk pertemuan berikutnya?",
        undefined,
        false,
      ),
    ],
  },
];
const filtered = computed(() =>
  templates.filter(
    (t) => category.value === "Semua template" || t.category === category.value,
  ),
);
</script>
<template>
  <div class="page-heading">
    <div>
      <span class="eyebrow">A HEAD START FOR YOUR NEXT BIG IDEA</span>
      <h1>
        Tak harus dari halaman kosong<span class="heading-period">.</span>
      </h1>
      <p>
        Template yang dirancang untuk percakapan yang lebih bermakna. Pilih,
        sesuaikan, bagikan.
      </p>
    </div>
    <span class="template-heading-art">✳</span>
  </div>
  <div class="template-hero">
    <div>
      <span class="eyebrow">THOUGHTFULLY MADE. READY TO MAKE YOURS.</span>
      <h2>Mulai lebih cepat.<br />Dengarkan lebih dalam.</h2>
      <p>Enam titik awal untuk pertanyaan-pertanyaan yang berarti.</p>
    </div>
    <div class="template-hero-art">
      <span class="hero-paper back"></span
      ><span class="hero-paper front"><i></i><i></i><b>✓</b><i></i><i></i></span
      ><span class="paper-spark">✳</span>
    </div>
  </div>
  <div class="template-tabs">
    <button
      v-for="c in [
        'Semua template',
        ...new Set(templates.map((t) => t.category)),
      ]"
      :key="c"
      :class="{ active: category === c }"
      @click="category = c"
    >
      {{ c }}
    </button>
  </div>
  <div class="template-grid">
    <article
      v-for="t in filtered"
      :key="t.title"
      :class="['template-card', t.color]"
    >
      <div class="template-card-cover">
        <span class="template-category">{{ t.category }}</span
        ><component :is="t.icon" :size="53" :stroke-width="1.2" /><span
          class="cover-doodle"
          >✳</span
        >
      </div>
      <div class="template-card-content">
        <small>{{ t.questions.length }} PERTANYAAN · BISA DISESUAIKAN</small>
        <h3>{{ t.title }}</h3>
        <p>{{ t.description }}</p>
        <div>
          <button class="text-link" @click="preview = t">
            <Eye :size="15" />Preview</button
          ><button v-if="can('edit')" class="btn small" @click="selected = t">
            Gunakan template <ArrowUpRight :size="15" />
          </button>
        </div>
      </div>
    </article>
  </div>
  <CreateSurvey v-if="selected" :initial="selected" @close="selected = null" />
  <div v-if="preview" class="preview-overlay">
    <div class="preview-toolbar">
      <strong>Preview template · {{ preview.title }}</strong
      ><button class="btn small" @click="preview = null">
        <X :size="16" />Tutup
      </button>
    </div>
    <div class="public-page preview-page">
      <SurveyForm :definition="preview" preview />
    </div>
  </div>
</template>

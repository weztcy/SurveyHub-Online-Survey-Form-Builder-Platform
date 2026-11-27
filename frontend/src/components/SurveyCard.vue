<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import {
  MoreHorizontal,
  ArrowUpRight,
  MessagesSquare,
  Users,
  CalendarDays,
  ChartColumn,
  Copy,
  Archive,
  Trash2,
  RotateCcw,
  FileText,
  ExternalLink,
} from "lucide-vue-next";
import type { Survey } from "../lib/types";
import { statusLabels } from "../lib/types";
import { api, date, number } from "../lib/api";
import { can, toast, confirmAction } from "../lib/state";
const props = defineProps<{ survey: Survey; list?: boolean }>(),
  emit = defineEmits<{ updated: [] }>(),
  router = useRouter(),
  menu = ref(false),
  busy = ref(false);
const icons = [MessagesSquare, Users, ChartColumn, CalendarDays, FileText];
async function action(name: string) {
  menu.value = false;
  if (
    name === "delete" &&
    !(await confirmAction(
      "Hapus survei ini?",
      "Survei akan disembunyikan. Data dan file ditahan selama 30 hari sebelum dapat dipurge.",
    ))
  )
    return;
  busy.value = true;
  try {
    const v = await api(
      `/surveys/${props.survey.id}${name === "delete" ? "" : "/" + name}`,
      name === "delete" ? "DELETE" : "POST",
    );
    toast(
      name === "duplicate"
        ? "Salinan survei berhasil dibuat."
        : "Survei diperbarui.",
    );
    emit("updated");
    if (name === "duplicate") router.push("/surveys/" + v.id + "/builder");
  } catch (e) {
    toast((e as Error).message, true);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <article :class="['survey-card', survey.color, { list, muted: busy }]">
    <div class="survey-card-top">
      <span class="survey-icon"
        ><component
          :is="
            icons[
              (Number(survey.id.slice(-2)) || survey.title.length) %
                icons.length
            ]
          "
          :size="23"
          :stroke-width="1.7" /></span
      ><span :class="['status-badge', survey.status]"
        ><i></i>{{ statusLabels[survey.status] }}</span
      >
      <div class="card-menu-wrap">
        <button
          class="icon-button"
          :aria-label="'Menu ' + survey.title"
          @click="menu = !menu"
        >
          <MoreHorizontal :size="20" />
        </button>
        <div v-if="menu" class="dropdown card-menu">
          <button v-if="can('edit', survey.id)" @click="action('duplicate')">
            <Copy :size="15" />Duplikat</button
          ><a
            v-if="survey.status === 'published'"
            :href="'/s/' + survey.token"
            target="_blank"
            ><ExternalLink :size="15" />Buka formulir</a
          ><button
            v-if="can('owner') && survey.status !== 'archived'"
            @click="action('archive')"
          >
            <Archive :size="15" />Arsipkan</button
          ><button
            v-if="can('owner') && survey.status === 'archived'"
            @click="action('restore')"
          >
            <RotateCcw :size="15" />Pulihkan</button
          ><button
            v-if="can('owner')"
            class="danger-text"
            @click="action('delete')"
          >
            <Trash2 :size="15" />Hapus survei
          </button>
        </div>
      </div>
    </div>
    <RouterLink
      :to="
        '/surveys/' +
        survey.id +
        '/' +
        (can('edit', survey.id) ? 'builder' : 'analytics')
      "
      class="survey-card-body"
      ><small>{{ survey.category || "General survey" }}</small>
      <h3>{{ survey.title }}</h3>
      <p>
        {{
          survey.description ||
          "Mulai pertanyaan yang berarti dan dengarkan audiens Anda."
        }}
      </p></RouterLink
    >
    <div class="survey-card-footer">
      <span
        ><MessagesSquare :size="14" /><strong>{{
          number(survey.response_count)
        }}</strong>
        respons</span
      ><RouterLink
        :to="
          '/surveys/' +
          survey.id +
          '/' +
          (can('read', survey.id) ? 'analytics' : 'builder')
        "
        :aria-label="'Buka ' + survey.title"
        ><ArrowUpRight :size="18"
      /></RouterLink>
    </div>
    <div class="card-date">Diperbarui {{ date(survey.updated_at) }}</div>
  </article>
</template>

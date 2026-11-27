<script setup lang="ts">
import { computed, ref } from "vue";
import { number } from "../lib/api";
const props = defineProps<{ data: Record<string, number>; days?: number }>();
const hover = ref(-1);
const points = computed(() => {
  const keys = Object.keys(props.data).sort();
  const end = new Date();
  const out: { date: string; value: number }[] = [];
  for (let i = (props.days || 28) - 1; i >= 0; i--) {
    const d = new Date(end);
    d.setUTCDate(d.getUTCDate() - i);
    const key = d.toISOString().slice(0, 10);
    out.push({ date: key, value: props.data[key] || 0 });
  }
  if (keys.length && props.days === 0)
    return keys.map((date) => ({ date, value: props.data[date] || 0 }));
  return out;
});
const maximum = computed(
  () => Math.max(...points.value.map((p) => p.value), 4) * 1.2,
);
const positions = computed(() =>
  points.value.map((p, i) => ({
    x: 46 + (i * 690) / Math.max(points.value.length - 1, 1),
    y: 168 - (p.value / maximum.value) * 140,
    ...p,
  })),
);
const line = computed(() =>
  positions.value.map((p, i) => `${i ? "L" : "M"} ${p.x},${p.y}`).join(" "),
);
const area = computed(() => line.value + " L 736,168 L 46,168 Z");
</script>
<template>
  <div class="trend-chart">
    <svg
      viewBox="0 0 770 205"
      role="img"
      aria-label="Grafik jumlah respons per hari"
    >
      <defs>
        <linearGradient id="chart-fill" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#72ad99" stop-opacity=".25" />
          <stop offset="100%" stop-color="#72ad99" stop-opacity=".01" />
        </linearGradient>
      </defs>
      <g v-for="i in [0, 1, 2, 3]" :key="i">
        <line
          x1="46"
          :y1="28 + i * 46.7"
          x2="740"
          :y2="28 + i * 46.7"
          stroke="#edf0ed"
          stroke-dasharray="4 5"
        />
        <text
          x="28"
          :y="32 + i * 46.7"
          text-anchor="end"
          fill="#9a9f9c"
          font-size="10"
        >
          {{ Math.round(maximum * (1 - i / 3)) }}
        </text>
      </g>
      <path :d="area" fill="url(#chart-fill)" />
      <path
        :d="line"
        stroke="#0d7661"
        stroke-width="2.6"
        fill="none"
        stroke-linejoin="round"
        stroke-linecap="round"
      />
      <g v-for="(p, i) in positions" :key="p.date">
        <text
          v-if="i % 5 === 0 || i === positions.length - 1"
          :x="p.x"
          y="195"
          text-anchor="middle"
          fill="#8b928e"
          font-size="10"
        >
          {{
            new Date(p.date).toLocaleDateString("en-GB", {
              day: "numeric",
              month: "short",
            })
          }}
        </text>
        <rect
          :x="p.x - 12"
          y="20"
          width="24"
          height="155"
          fill="transparent"
          @mouseenter="hover = i"
          @mouseleave="hover = -1"
        />
        <g v-if="hover === i">
          <line
            :x1="p.x"
            y1="20"
            :x2="p.x"
            y2="168"
            stroke="#a2b8af"
            stroke-dasharray="3 3"
          />
          <circle
            :cx="p.x"
            :cy="p.y"
            r="5"
            fill="#0d7661"
            stroke="white"
            stroke-width="3"
          />
          <rect
            :x="Math.min(Math.max(p.x - 48, 46), 640)"
            y="0"
            width="96"
            height="23"
            rx="6"
            fill="#203c32"
          />
          <text
            :x="Math.min(Math.max(p.x, 94), 688)"
            y="16"
            fill="white"
            font-size="10"
            text-anchor="middle"
          >
            {{ number(p.value) }} respons
          </text>
        </g>
      </g>
    </svg>
  </div>
</template>

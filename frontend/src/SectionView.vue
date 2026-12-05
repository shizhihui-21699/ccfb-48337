<script setup>
import { computed, ref } from 'vue'

const props = defineProps({
  result: { type: Object, required: true },
  input: { type: Object, required: true },
})

const W = 1080
const H = 520
const PAD = { l: 56, r: 24, t: 26, b: 44 }

const hover = ref(null)

const geom = computed(() => {
  const rows = props.result.rows
  const xs = rows.map((r) => r.x)
  let xMin = 0
  let xMax = Math.max(...xs) + props.input.rowDepth
  const yMin = Math.min(0, props.input.viewpointY) - 0.3
  const yMax = Math.max(...rows.map((r) => r.eyeY)) + 0.6
  const sx = (W - PAD.l - PAD.r) / (xMax - xMin)
  const sy = (H - PAD.t - PAD.b) / (yMax - yMin)
  const X = (x) => PAD.l + (x - xMin) * sx
  const Y = (y) => H - PAD.b - (y - yMin) * sy
  return { X, Y, xMin, xMax, yMin, yMax, sx, sy }
})

// 台阶剖面折线（踏面 + 踢面），轮椅排按平台处理
const stepPath = computed(() => {
  const { X, Y } = geom.value
  const rows = props.result.rows
  let d = ''
  let prevX = 0
  for (let k = 0; k < rows.length; k++) {
    const r = rows[k]
    const xL = k === 0 ? r.x - props.input.rowDepth / 2 : prevX
    const xR = r.x + props.input.rowDepth / 2
    d += `M ${X(xL).toFixed(1)} ${Y(r.floorY).toFixed(1)} `
    d += `L ${X(xR).toFixed(1)} ${Y(r.floorY).toFixed(1)} `
    if (k < rows.length - 1) {
      const next = rows[k + 1]
      d += `L ${X(xR).toFixed(1)} ${Y(next.floorY).toFixed(1)} `
    }
    prevX = xR
  }
  return d
})

// 每排眼睛到视点的视线
const sightLines = computed(() => {
  const { X, Y } = geom.value
  const vp = { x: 0, y: props.input.viewpointY }
  return props.result.rows.map((r) => ({
    d: `M ${X(vp.x)} ${Y(vp.y)} L ${X(r.x)} ${Y(r.eyeY)}`,
    row: r.index,
  }))
})

const tickYs = computed(() => {
  const span = geom.value.yMax - geom.value.yMin
  const step = span > 8 ? 2 : span > 4 ? 1 : 0.5
  const out = []
  for (let v = Math.ceil(geom.value.yMin / step) * step; v <= geom.value.yMax; v += step) {
    out.push(Number(v.toFixed(3)))
  }
  return out
})

const tickXs = computed(() => {
  const span = geom.value.xMax - geom.value.xMin
  const step = span > 60 ? 10 : span > 20 ? 5 : 2
  const out = []
  for (let v = 0; v <= geom.value.xMax; v += step) out.push(v)
  return out
})

function onRow(r) { hover.value = r }
function onLeave() { hover.value = null }
</script>

<template>
  <div class="svg-wrap">
    <svg :viewBox="`0 0 ${W} ${H}`" class="section" role="img" aria-label="看台剖面视线图">
      <!-- 网格与坐标轴 -->
      <g class="grid">
        <line v-for="t in tickXs" :key="'gx'+t"
          :x1="geom.X(t)" :x2="geom.X(t)" :y1="PAD.t" :y2="H-PAD.b"
          stroke="var(--line)" stroke-width="1" stroke-dasharray="3 4" />
        <line v-for="t in tickYs" :key="'gy'+t"
          :x1="PAD.l" :x2="W-PAD.r" :y1="geom.Y(t)" :y2="geom.Y(t)"
          stroke="var(--line)" stroke-width="1" stroke-dasharray="3 4" />
        <text v-for="t in tickXs" :key="'tx'+t" :x="geom.X(t)" :y="H-PAD.b+18"
          text-anchor="middle" font-size="10.5" fill="var(--muted)">{{ t }}m</text>
        <text v-for="t in tickYs" :key="'ty'+t" :x="PAD.l-8" :y="geom.Y(t)+3.5"
          text-anchor="end" font-size="10.5" fill="var(--muted)">{{ t }}m</text>
      </g>

      <!-- 场地线 -->
      <line :x1="PAD.l" :x2="W-PAD.r" :y1="geom.Y(0)" :y2="geom.Y(0)"
        stroke="var(--muted)" stroke-width="1.5" />

      <!-- 横走道平台 -->
      <g v-for="a in result.aisles" :key="'a'+a.afterRow">
        <rect :x="geom.X(a.xStart)" :y="geom.Y(a.floorY)-3"
          :width="(a.xEnd-a.xStart)*geom.sx" height="6"
          rx="2" fill="var(--warn)" opacity="0.55" />
        <text :x="geom.X((a.xStart+a.xEnd)/2)" :y="geom.Y(a.floorY)-8"
          text-anchor="middle" font-size="10.5" fill="var(--warn)">横走道</text>
      </g>

      <!-- 视线（淡蓝射线） -->
      <g class="sight">
        <path v-for="s in sightLines" :key="s.d" :d="s.d"
          stroke="var(--accent)" stroke-width="0.7" opacity="0.28" fill="none" />
      </g>

      <!-- 台阶剖面 -->
      <path :d="stepPath" stroke="var(--ink)" stroke-width="2" fill="none" />

      <!-- 每排眼睛点 / 轮椅点 -->
      <g v-for="r in result.rows" :key="r.index"
        @mouseenter="onRow(r)" @mouseleave="onLeave">
        <!-- 透明热区，便于悬停 -->
        <rect :x="geom.X(r.x)-geom.sx*props.input.rowDepth/2" :y="PAD.t"
          :width="geom.sx*props.input.rowDepth" :height="H-PAD.t-PAD.b"
          fill="transparent" />
        <circle v-if="r.kind === 'seat'"
          :cx="geom.X(r.x)" :cy="geom.Y(r.eyeY)" r="2.6"
          :fill="r.actualC < input.cValue - 1e-9 && r.index > 1 ? 'var(--bad)' : 'var(--accent)'" />
        <g v-else>
          <rect :x="geom.X(r.x)-5" :y="geom.Y(r.eyeY)-5" width="10" height="10"
            rx="2" fill="var(--wheel)" />
          <text :x="geom.X(r.x)" :y="geom.Y(r.floorY)-7"
            text-anchor="middle" font-size="10" fill="var(--wheel)">轮椅席</text>
        </g>
      </g>

      <!-- 视点 -->
      <g>
        <circle :cx="geom.X(0)" :cy="geom.Y(input.viewpointY)" r="4.5"
          fill="var(--bad)" stroke="var(--panel)" stroke-width="1.5" />
        <text :x="geom.X(0)+8" :y="geom.Y(input.viewpointY)-7"
          font-size="11.5" fill="var(--bad)" font-weight="600">视点</text>
      </g>

      <!-- 悬停信息 -->
      <g v-if="hover" class="tip">
        <rect :x="Math.min(geom.X(hover.x)+10, W-190)" :y="PAD.t+6"
          width="178" height="86" rx="8"
          fill="var(--panel)" stroke="var(--line)" />
        <text :x="Math.min(geom.X(hover.x)+20, W-180)" :y="PAD.t+26"
          font-size="12" font-weight="650" fill="var(--ink)">
          第 {{ hover.index }} 排{{ hover.kind === 'wheelchair' ? '（轮椅席）' : '' }}
        </text>
        <text :x="Math.min(geom.X(hover.x)+20, W-180)" :y="PAD.t+44"
          font-size="11.5" fill="var(--muted)">水平距离 {{ hover.x.toFixed(2) }}m</text>
        <text :x="Math.min(geom.X(hover.x)+20, W-180)" :y="PAD.t+60"
          font-size="11.5" fill="var(--muted)">踏面 {{ hover.floorY.toFixed(3) }}m ／ 眼高 {{ hover.eyeY.toFixed(3) }}m</text>
        <text :x="Math.min(geom.X(hover.x)+20, W-180)" :y="PAD.t+76"
          font-size="11.5"
          :fill="hover.index > 1 && hover.actualC < input.cValue ? 'var(--bad)' : 'var(--muted)'">
          实际 C = {{ (hover.actualC * 1000).toFixed(0) }}mm
        </text>
      </g>
    </svg>

    <div class="legend">
      <span><i style="background:var(--accent)"></i>座位视线 / 眼睛</span>
      <span><i style="background:var(--bad)"></i>视点 / 视线亏欠排</span>
      <span><i style="background:var(--wheel)"></i>轮椅席</span>
      <span><i style="background:var(--warn)"></i>横走道</span>
      <span>悬停图中任意排查看参数</span>
    </div>
  </div>
</template>

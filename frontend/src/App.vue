<script setup>
import { onMounted, reactive, ref } from 'vue'
import { calculate, defaultInput, fetchPresets } from './api.js'
import SectionView from './SectionView.vue'

const form = reactive(JSON.parse(JSON.stringify(defaultInput)))
const result = ref(null)
const loading = ref(false)
const errorMsg = ref('')
const presets = ref({})

const numFields = [
  ['viewpointY', '视点标高', 'm'],
  ['firstRowFloorY', '首排踏面标高', 'm'],
  ['firstRowDistance', '首排水平距离', 'm'],
  ['rowDepth', '排距（进深）', 'm'],
  ['rowCount', '总排数', '排'],
  ['cValue', '视线升高差 C', 'm'],
  ['eyeHeight', '坐姿眼高', 'm'],
  ['wheelchairEyeHeight', '轮椅席眼高', 'm'],
  ['maxRise', '单级抬高上限', 'm'],
  ['riseStep', '级高模数', 'm'],
  ['maxSegmentRows', '坡段最大排数', '排'],
]

async function run() {
  loading.value = true
  errorMsg.value = ''
  try {
    // 输入规整
    const payload = JSON.parse(JSON.stringify(form))
    payload.aisles = payload.aisles
      .map((a) => ({ afterRow: Number(a.afterRow), width: Number(a.width) }))
      .filter((a) => Number.isFinite(a.afterRow) && Number.isFinite(a.width))
    payload.wheelchairRows = payload.wheelchairRows
      .map(Number)
      .filter((v) => Number.isFinite(v))
    for (const [k] of numFields) payload[k] = Number(payload[k])
    result.value = await calculate(payload)
  } catch (e) {
    errorMsg.value = e.message
  } finally {
    loading.value = false
  }
}

function addAisle() { form.aisles.push({ afterRow: null, width: 1.6 }) }
function removeAisle(i) { form.aisles.splice(i, 1) }
const wcInput = ref('')
function addWheelchair() {
  const v = parseInt(wcInput.value, 10)
  if (Number.isFinite(v) && !form.wheelchairRows.includes(v)) form.wheelchairRows.push(v)
  wcInput.value = ''
}
function removeWheelchair(v) {
  form.wheelchairRows = form.wheelchairRows.filter((x) => x !== v)
}

async function applyPreset(key) {
  const p = presets.value[key]
  if (!p) return
  Object.assign(form, JSON.parse(JSON.stringify(p)))
  await run()
}

function cmm(v) { return `${Math.round(v * 1000)}mm` }

onMounted(async () => {
  try {
    presets.value = await fetchPresets()
  } catch {
    /* 后端未启动时忽略，用户仍可手输 */
  }
  await run()
})
</script>

<template>
  <header class="app-header">
    <h1>看台剖面视线设计工具</h1>
    <span class="sub">视点法逐排递推 · 等高级坡段切分 · 轮椅席独立校核</span>
  </header>

  <div class="layout">
    <!-- 左侧参数 -->
    <div>
      <div class="panel">
        <h2>示范数据</h2>
        <div class="btn-row">
          <button v-for="(p, key) in presets" :key="key" @click="applyPreset(key)">
            足球场一侧看台
          </button>
        </div>
      </div>

      <div class="panel">
        <h2>视点与首排</h2>
        <div v-for="[k, label, unit] in numFields.slice(0, 3)" :key="k" class="field">
          <label>{{ label }} <span class="unit">({{ unit }})</span></label>
          <input v-model.number="form[k]" type="number" step="0.01" />
        </div>
      </div>

      <div class="panel">
        <h2>排布置</h2>
        <div v-for="[k, label, unit] in numFields.slice(3, 5)" :key="k" class="field">
          <label>{{ label }} <span class="unit">({{ unit }})</span></label>
          <input v-model.number="form[k]" type="number" step="1" min="1" />
        </div>
      </div>

      <div class="panel">
        <h2>视线标准</h2>
        <div v-for="[k, label, unit] in numFields.slice(5, 8)" :key="k" class="field">
          <label>{{ label }} <span class="unit">({{ unit }})</span></label>
          <input v-model.number="form[k]" type="number" step="0.01" />
        </div>
        <div class="btn-row">
          <button @click="form.cValue = 0.12">对位 C=120mm</button>
          <button @click="form.cValue = 0.06">错位 C=60mm</button>
        </div>
      </div>

      <div class="panel">
        <h2>台阶与坡段</h2>
        <div v-for="[k, label, unit] in numFields.slice(8)" :key="k" class="field">
          <label>{{ label }} <span class="unit">({{ unit }})</span></label>
          <input v-model.number="form[k]" type="number" step="0.01" />
        </div>
      </div>

      <div class="panel">
        <h2>横走道（位于某排之后）</h2>
        <div class="list-editor">
          <div v-for="(a, i) in form.aisles" :key="i" class="row2">
            <input v-model.number="a.afterRow" type="number" placeholder="排号" min="1" />
            <input v-model.number="a.width" type="number" placeholder="宽度m" step="0.1" />
            <button @click="removeAisle(i)">×</button>
          </div>
          <button @click="addAisle">＋ 添加横走道</button>
        </div>
      </div>

      <div class="panel">
        <h2>轮椅席排号</h2>
        <div>
          <span v-for="v in form.wheelchairRows" :key="v" class="tag">
            第 {{ v }} 排 <button @click="removeWheelchair(v)">×</button>
          </span>
        </div>
        <div class="row2" style="margin-top:8px; display:flex; gap:6px">
          <input v-model="wcInput" type="number" placeholder="输入排号" style="flex:1" />
          <button @click="addWheelchair">＋ 添加</button>
        </div>
      </div>

      <div class="btn-row" style="margin-top:14px">
        <button class="primary" :disabled="loading" @click="run">
          {{ loading ? '计算中…' : '重新计算剖面' }}
        </button>
      </div>
      <div v-if="errorMsg" class="alert error" style="margin-top:10px">{{ errorMsg }}</div>
    </div>

    <!-- 右侧结果 -->
    <div v-if="result">
      <div class="panel">
        <h2>总体指标</h2>
        <div class="kpi-grid">
          <div class="kpi"><div class="k">总排数 / 坡段</div>
            <div class="v">{{ result.summary.rowCount }} / {{ result.summary.segmentCount }}</div></div>
          <div class="kpi"><div class="k">总抬高</div>
            <div class="v">{{ result.summary.totalRise.toFixed(2) }}m</div></div>
          <div class="kpi"><div class="k">末排踏面标高</div>
            <div class="v">{{ result.summary.highestFloorY.toFixed(2) }}m</div></div>
          <div class="kpi"><div class="k">最高眼位</div>
            <div class="v">{{ result.summary.highestEyeY.toFixed(2) }}m</div></div>
          <div class="kpi" :class="result.summary.deficientRowCount ? 'bad' : 'ok'">
            <div class="k">全局最小实际 C（第{{ result.summary.minActualCRow }}排）</div>
            <div class="v">{{ cmm(result.summary.globalMinActualC) }}</div></div>
          <div class="kpi" :class="result.summary.deficientRowCount ? 'bad' : 'ok'">
            <div class="k">视线亏欠排数</div>
            <div class="v">{{ result.summary.deficientRowCount }}</div></div>
          <div class="kpi"><div class="k">轮椅席 / 横走道</div>
            <div class="v">{{ result.summary.wheelchairCount }} / {{ result.summary.aisleCount }}</div></div>
        </div>

        <div v-for="(w, i) in result.warnings" :key="'w'+i" class="alert warn">⚠ {{ w }}</div>
      </div>

      <div class="panel">
        <h2>剖面与逐排视线</h2>
        <SectionView :result="result" :input="form" />
      </div>

      <div class="panel">
        <h2>坡段划分（同级高 / 实际 minC）</h2>
        <div class="seg-chips">
          <div v-for="s in result.segments" :key="s.index"
            class="seg-chip" :class="{ clamped: s.riseClamped }">
            坡段{{ s.index }}：第{{ s.startRow }}–{{ s.endRow }}排 ·
            级高 {{ cmm(s.rise) }} · minC {{ cmm(s.minActualC) }}
            <template v-if="s.riseClamped"> · 已触上限</template>
          </div>
        </div>
      </div>

      <div class="panel">
        <h2>逐排明细</h2>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>排号</th><th>类型</th><th>水平距离(m)</th><th>踏面(m)</th>
                <th>眼高(m)</th><th>理论眼高(m)</th><th>本级抬高</th>
                <th>实际 C</th><th>坡段</th><th>校核</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="r in result.rows" :key="r.index"
                :class="{ wc: r.kind === 'wheelchair', bad: r.index > 1 && r.actualC < form.cValue }">
                <td>{{ r.index }}</td>
                <td>
                  <span v-if="r.kind === 'wheelchair'" class="pill wc">轮椅</span>
                  <span v-else>座位</span>
                </td>
                <td>{{ r.x.toFixed(2) }}</td>
                <td>{{ r.floorY.toFixed(3) }}</td>
                <td>{{ r.eyeY.toFixed(3) }}</td>
                <td>{{ r.theoreticalEyeY.toFixed(3) }}</td>
                <td>{{ r.index === 1 ? '—' : cmm(r.riseFromPrev) }}</td>
                <td>{{ r.index === 1 ? '—' : cmm(r.actualC) }}</td>
                <td>{{ r.segmentIndex === 0 ? '—' : r.segmentIndex }}</td>
                <td>
                  <span v-if="r.warnings.length" class="pill bad" :title="r.warnings.join('；')">
                    {{ r.warnings.length }} 条提示
                  </span>
                  <span v-else-if="r.index > 1" class="pill ok">达标</span>
                  <span v-else>首排</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>

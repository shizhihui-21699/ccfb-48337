// 后端接口封装与默认参数（与 backend/sightline/presets.go 对应）
export const defaultInput = {
  viewpointY: 0,
  firstRowFloorY: 0.9,
  firstRowDistance: 72,
  rowDepth: 0.8,
  rowCount: 48,
  cValue: 0.12,
  eyeHeight: 1.15,
  wheelchairEyeHeight: 1.1,
  maxRise: 0.45,
  riseStep: 0.01,
  maxSegmentRows: 20,
  aisles: [
    { afterRow: 16, width: 1.6 },
    { afterRow: 32, width: 1.6 },
  ],
  wheelchairRows: [33],
}

export async function fetchPresets() {
  const r = await fetch('/api/presets')
  if (!r.ok) throw new Error('预设加载失败')
  return (await r.json()).data
}

export async function calculate(input) {
  const r = await fetch('/api/calculate', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  const body = await r.json()
  if (!r.ok) throw new Error(body.error || '计算失败')
  return body.data
}

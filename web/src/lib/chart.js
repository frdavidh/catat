export const PIE_COLORS = [
  '#ef4444',
  '#f97316',
  '#eab308',
  '#22c55e',
  '#06b6d4',
  '#3b82f6',
  '#8b5cf6',
  '#ec4899',
]

// Titik pada lingkaran; 0 derajat berada di atas sebelum SVG diputar.
function point(angle, radius, center) {
  const radians = ((angle - 90) * Math.PI) / 180
  return `${center + radius * Math.cos(radians)} ${center + radius * Math.sin(radians)}`
}

function arcPath(start, end, radius = 80, center = 100) {
  // Satu busur 360 derajat tidak tergambar, jadi dibagi dua.
  const sweep = Math.min(end - start, 359.999)
  const large = sweep > 180 ? 1 : 0
  return `M ${center} ${center} L ${point(start, radius, center)} A ${radius} ${radius} 0 ${large} 1 ${point(start + sweep, radius, center)} Z`
}

export function pieSegments(items) {
  const total = items.reduce((sum, item) => sum + Number(item.total_amount), 0)
  let angle = 0
  return items.map((item, index) => {
    const share = total > 0 ? Number(item.total_amount) / total : 0
    const start = angle
    angle += share * 360
    return {
      name: item.category_name,
      amount: Number(item.total_amount),
      percentage: share * 100,
      path: share > 0 ? arcPath(start, angle) : '',
      color: PIE_COLORS[index % PIE_COLORS.length],
    }
  })
}

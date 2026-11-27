function pad(value) {
  return String(value).padStart(2, '0');
}

export function formatDateTime(value) {
  if (!value) return '-';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '-';
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(
    date.getMinutes(),
  )}:${pad(date.getSeconds())}`;
}

export function formatDate(value) {
  if (!value) return '-';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return String(value);
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

export function formatSize(bytes) {
  const size = Number(bytes) || 0;
  if (size < 1024) return `${size} B`;
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`;
  return `${(size / 1024 / 1024).toFixed(2)} MB`;
}

export function numberText(value) {
  const number = Number(value);
  if (!Number.isFinite(number)) return '0';
  return String(Number(number.toFixed(4)));
}

// 旧日志内容中可能带有方案编号，展示时统一脱敏
export function maskProposalNo(value) {
  return String(value || '')
    .replace(/由方案\s*PS\d{8,}\s*（/g, '由原方案（')
    .replace(/变更方案\s*PS\d{8,}\s*已/g, '变更方案已')
    .replace(/PS\d{8,}/g, '')
    .replace(/\s{2,}/g, ' ')
    .trim();
}

// 详情/编辑页标题：项目车型 · 零件号 · 零件名称
export function proposalTitle(proposal) {
  const parts = [proposal?.project_model, proposal?.part_no, proposal?.part_name]
    .map((item) => String(item || '').trim())
    .filter(Boolean);

  return parts.length ? parts.join(' · ') : '-';
}

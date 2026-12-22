import { getSelectedMultiWeights, isFollowHansEnabled, isSlotConfigured, slots } from './slots';
import { listFontsDir } from './fontFiles';
import { MULTI_SLOT_KEYS, MULTI_WEIGHTS } from './constants';
import { nearestWeight } from './fontsXml';
import type { FontSlot, MultiSlotKey, WeightLevel } from './types';

const testStatusText = document.getElementById('test-status-text')!;
const testContent = document.getElementById('test-content')!;

type TestSlot = MultiSlotKey;

const TEST_FAMILIES: Record<TestSlot, string> = {
  hans: 'FontMM-Hans',
  hant: 'FontMM-Hant',
  en: 'FontMM-En',
  ja: 'FontMM-Ja',
  ko: 'FontMM-Ko',
};

// 记录已注册进 document.fonts 的 FontFace, 刷新时先清理避免旧字重描述符残留
const registeredFaces: FontFace[] = [];

function clearRegisteredFaces(): void {
  for (const face of registeredFaces) {
    document.fonts.delete(face);
  }
  registeredFaces.length = 0;
}

async function registerFont(
  family: string,
  file: string,
  weightRange = '100 900',
): Promise<boolean> {
  try {
    const font = new FontFace(family, `url('fonts-test/${file}')`, { weight: weightRange });
    await font.load();
    document.fonts.add(font);
    registeredFaces.push(font);
    return true;
  } catch {
    return false;
  }
}

// 为多字重槽位按连续权重区间注册 FontFace (相同目标字体文件合并为一个区间, 只加载一次)
async function registerMultiSlotFonts(
  family: string,
  slotKey: TestSlot,
  availWeights: WeightLevel[],
  availableFiles: string[],
): Promise<boolean> {
  const usable = availWeights.filter((w) => availableFiles.includes(`multi-${slotKey}-${w}.ttf`));
  if (usable.length === 0) return false;

  // 按最接近匹配将 100..900 归并到连续字重区间
  const segments: { sourceW: WeightLevel; minW: number; maxW: number }[] = [];
  for (const w of MULTI_WEIGHTS) {
    const target = nearestWeight(usable, w) as WeightLevel;
    const prev = segments[segments.length - 1];
    if (prev && prev.sourceW === target) {
      prev.maxW = w;
    } else {
      segments.push({ sourceW: target, minW: w, maxW: w });
    }
  }

  let anyLoaded = false;
  for (const seg of segments) {
    const descriptor = seg.minW === seg.maxW ? String(seg.minW) : `${seg.minW} ${seg.maxW}`;
    const ok = await registerFont(family, `multi-${slotKey}-${seg.sourceW}.ttf`, descriptor);
    if (ok) anyLoaded = true;
  }
  return anyLoaded;
}

// 测试页字体只加载一次 (进入时), 槽位或模式变化后重置
let testLoaded = false;

export function invalidateTestFonts(): void {
  testLoaded = false;
}

document.addEventListener('fonts-changed', () => invalidateTestFonts());

function describeSlot(key: TestSlot): string {
  const slot = slots[key];
  if (slot.mode === 'multi') {
    const ws = getSelectedMultiWeights(slot);
    if (ws.length === 0) return '';
    const regName = slot.multiWeights?.[nearestWeight(ws, 400) as WeightLevel]?.fileName ?? '';
    return regName ? `多字重 ${ws.length} 档 · ${regName}` : `多字重 ${ws.length} 档`;
  }
  return slot.path ? slot.fileName : '';
}

async function loadSlotFamily(key: TestSlot, availableFiles: string[]): Promise<boolean> {
  const slot = slots[key];
  const family = TEST_FAMILIES[key];
  if (slot.mode === 'multi') {
    const ws = getSelectedMultiWeights(slot);
    return ws.length > 0 ? registerMultiSlotFonts(family, key, ws, availableFiles) : false;
  }
  const file = `${key}.ttf`;
  return slot.path && availableFiles.includes(file) ? registerFont(family, file) : false;
}

export async function loadTestFonts(): Promise<void> {
  if (testLoaded) return;
  testContent.hidden = true;
  testStatusText.textContent = '正在加载字体...';

  clearRegisteredFaces();
  const available = await listFontsDir();

  const loaded = new Map<TestSlot, boolean>();
  for (const key of MULTI_SLOT_KEYS) {
    loaded.set(key, await loadSlotFamily(key, available));
  }

  // fallback 逻辑: hant/en 未配置时回退 hans; ja/ko 未配置时跟随 hans (开关开启) 或保持系统字体
  const followHans = isFollowHansEnabled();
  const hans = loaded.get('hans') ? TEST_FAMILIES.hans : 'sans-serif';
  const hant = loaded.get('hant') ? TEST_FAMILIES.hant : hans;
  const en = loaded.get('en') ? TEST_FAMILIES.en : hans;
  const ja = loaded.get('ja') ? TEST_FAMILIES.ja : followHans ? hans : 'sans-serif';
  const ko = loaded.get('ko') ? TEST_FAMILIES.ko : followHans ? hans : 'sans-serif';

  const hansLabel = isSlotConfigured(slots.hans) ? describeSlot('hans') : null;
  const hantLabel = isSlotConfigured(slots.hant) ? describeSlot('hant') : null;
  const enLabel = isSlotConfigured(slots.en) ? describeSlot('en') : null;
  const jaLabel = isSlotConfigured(slots.ja) ? describeSlot('ja') : null;
  const koLabel = isSlotConfigured(slots.ko) ? describeSlot('ko') : null;

  const setTag = (id: string, text: string) => {
    const el = document.getElementById(id);
    if (el) el.textContent = text;
  };
  setTag('hans-tag', hansLabel || '未设置, 使用系统字体');
  setTag('hant-tag', hantLabel || (hansLabel ? `回退 ${hansLabel}` : '未设置, 使用系统字体'));
  setTag('en-tag', enLabel || (hansLabel ? `回退 ${hansLabel}` : '未设置, 使用系统字体'));
  setTag(
    'ja-tag',
    jaLabel || (followHans ? `跟随 ${hansLabel ?? '中文简体'}` : '未设置, 保持系统日语字体'),
  );
  setTag(
    'ko-tag',
    koLabel || (followHans ? `跟随 ${hansLabel ?? '中文简体'}` : '未设置, 保持系统韩语字体'),
  );
  setTag('weight-tag', `使用 ${hansLabel ?? '系统字体'}`);

  const varSlot: FontSlot | null =
    slots.hans.mode === 'single' && slots.hans.isVariable ? slots.hans : null;
  setTag(
    'var-tag',
    `使用 ${hansLabel ?? '系统字体'}${varSlot?.wghtRange ? ` (可变字体 wght ${varSlot.wghtRange})` : ''}`,
  );

  const setFamily = (id: string, family: string, fallback: string) => {
    const el = document.getElementById(id);
    if (el) el.style.fontFamily = `'${family}', ${fallback}`;
  };
  setFamily('test-hans', hans, 'sans-serif');
  setFamily('test-hant', hant, `'${hans}', sans-serif`);
  setFamily('test-en', en, `'${hans}', sans-serif`);
  setFamily('test-ja', ja, 'sans-serif');
  setFamily('test-ko', ko, 'sans-serif');

  const fallbackChain = [...new Set([hans, hant, en, ja, ko])].map((f) => `'${f}'`).join(', ');
  const fullChain = `${fallbackChain}, sans-serif`;
  document.querySelectorAll<HTMLElement>('.test-w-text').forEach((el) => {
    el.style.fontFamily = fullChain;
  });
  const vp = document.getElementById('test-var-preview');
  if (vp) vp.style.fontFamily = fullChain;
  applyWght(400);

  const hasAny = available.length > 0 && isSlotConfigured(slots.hans);
  testStatusText.textContent = hasAny
    ? '字体已加载, 下方为预览效果 (按实际模式与 fallback 逻辑)'
    : '未找到已设置的字体 (FONTS 为空), 当前使用系统字体预览';
  testContent.hidden = false;
  testLoaded = true;
}

// 字重档位名称 (与字重测试区一致)
const WEIGHT_NAMES: Record<number, string> = {
  100: '淡体 Thin',
  200: '特细 ExtraLight',
  300: '细体 Light',
  400: '标准 Regular',
  500: '适中 Medium',
  600: '次粗 SemiBold',
  700: '粗体 Bold',
  800: '特粗 ExtraBold',
  900: '浓体 Black',
};

// 可变字体滑动条: 滑动中只更新数值显示, 停止 250ms 后才应用字重 (省性能)
const wghtSlider = document.getElementById('wght-slider') as any;
const wghtValue = document.getElementById('wght-value')!;
const varPreview = document.getElementById('test-var-preview') as HTMLElement | null;

let wghtTimer: number | undefined;
function applyWght(weight: number) {
  if (!varPreview) return;
  varPreview.style.fontVariationSettings = `'wght' ${weight}`;
  varPreview.style.fontWeight = String(Math.round(weight / 100) * 100);
}

function updateVarPreview(weight: number) {
  if (!varPreview) return;
  const key = Math.round(weight / 100) * 100;
  const name = WEIGHT_NAMES[key] ?? String(weight);
  varPreview.textContent = `${weight} - ${name}`;
}

wghtSlider?.addEventListener('input', (e: Event) => {
  const value = Number((e.target as any).value);
  wghtValue.textContent = String(value);
  updateVarPreview(value);
  window.clearTimeout(wghtTimer);
  wghtTimer = window.setTimeout(() => applyWght(value), 250);
});
// 松手时立即应用最终值, 避免防抖延迟
wghtSlider?.addEventListener('change', (e: Event) => {
  const value = Number((e.target as any).value);
  wghtValue.textContent = String(value);
  updateVarPreview(value);
  applyWght(value);
});

// 字号滑条: 直接应用 (12-40px), 设置 style 开销小无需防抖
const sizeSlider = document.getElementById('size-slider') as any;
const sizeValue = document.getElementById('size-value')!;
sizeSlider?.addEventListener('input', (e: Event) => {
  const value = Number((e.target as any).value);
  sizeValue.textContent = String(value);
  if (varPreview) varPreview.style.fontSize = `${value}px`;
});

// 点击可编辑测试卡片 (简体/繁体/英文) 修改测试文本
let editTargetId: string | null = null;
const editDialog = document.getElementById('edit-text-dialog') as any;
const editInput = document.getElementById('edit-text-input') as any;

document.querySelectorAll<HTMLElement>('.test-card-editable').forEach((card) => {
  card.addEventListener('click', () => {
    const targetId = card.dataset.editTarget;
    if (!targetId) return;
    const target = document.getElementById(targetId);
    if (!target) return;
    editTargetId = targetId;
    // trim: textContent 带着标签间的缩进与换行, 原样填入会在输入框里显示成空行 (issue #16)
    editInput.value = (target.textContent ?? '').trim();
    if (editDialog) editDialog.open = true;
  });
});

document.getElementById('edit-text-cancel')?.addEventListener('click', () => {
  if (editDialog) editDialog.open = false;
});
document.getElementById('edit-text-save')?.addEventListener('click', () => {
  if (editDialog) editDialog.open = false;
  if (!editTargetId) return;
  const target = document.getElementById(editTargetId);
  if (target) target.textContent = editInput.value;
});

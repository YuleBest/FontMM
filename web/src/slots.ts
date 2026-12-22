import { fontPicker } from './fontPicker';
import { exec, shellQuote } from './ksu';
import { readFontInfo } from './fontInfo';
import {
  ensureFontsCopy,
  getEnMultiSubsetSizes,
  getEnSubsetSizeText,
  readFollowHans,
  readSlotModes,
} from './fontFiles';
import {
  FONTS_DIR,
  MORE_LANGUAGE_SLOT_KEYS,
  MULTI_DIR,
  MULTI_SLOT_KEYS,
  MULTI_WEIGHTS,
  PRIMARY_SLOT_KEYS,
  SLOT_KEYS,
  TEST_FONT_DIR,
  UTILITY_SLOT_KEYS,
  WEIGHT_LABELS,
} from './constants';
import { nearestWeight } from './fontsXml';
import { applyBtn } from './dom';
import type {
  FontSlot,
  MultiSlotKey,
  MultiWeightEntry,
  SlotKey,
  SlotMode,
  WeightLevel,
} from './types';

export type { SlotKey };

function createEmptyMultiWeights(): Record<WeightLevel, MultiWeightEntry> {
  const out = {} as Record<WeightLevel, MultiWeightEntry>;
  for (const w of MULTI_WEIGHTS) {
    out[w] = { weight: w, path: null, fileName: '' };
  }
  return out;
}

export const slots: Record<SlotKey, FontSlot> = {
  hans: {
    key: 'hans',
    title: '中文简体',
    supportsMulti: true,
    mode: 'single',
    path: null,
    fileName: '',
    multiWeights: createEmptyMultiWeights(),
  },
  hant: {
    key: 'hant',
    title: '中文繁体',
    supportsMulti: true,
    mode: 'single',
    path: null,
    fileName: '',
    multiWeights: createEmptyMultiWeights(),
  },
  en: {
    key: 'en',
    title: '英文 & 数字',
    supportsMulti: true,
    mode: 'single',
    path: null,
    fileName: '',
    multiWeights: createEmptyMultiWeights(),
  },
  ja: {
    key: 'ja',
    title: '日语字体',
    supportsMulti: true,
    mode: 'single',
    path: null,
    fileName: '',
    multiWeights: createEmptyMultiWeights(),
  },
  ko: {
    key: 'ko',
    title: '韩语字体',
    supportsMulti: true,
    mode: 'single',
    path: null,
    fileName: '',
    multiWeights: createEmptyMultiWeights(),
  },
  mono: {
    key: 'mono',
    title: '等宽字体',
    supportsMulti: false,
    mode: 'single',
    path: null,
    fileName: '',
  },
  emoji: {
    key: 'emoji',
    title: 'Emoji 表情',
    supportsMulti: false,
    mode: 'single',
    path: null,
    fileName: '',
  },
};

const slotsEl = document.getElementById('slots')!;
// 字重覆写模式选择 (声明提前: renderSlots 首轮调用会访问)
const wghtModeSelect = document.getElementById('wght-mode-select') as any;
const wghtModeSub = document.getElementById('wght-mode-sub');

// 记住上次选择文件的目录, 多字重连续挑选同目录字体时无需重复层层翻找
let lastPickerDir = '/storage/emulated/0';
// “更多语言”区域默认折叠，重绘槽位时保持用户当前展开状态
let moreLanguagesExpanded = false;

// 应用流程进行中: renderSlots 据此禁用/启用应用按钮
export let applying = false;
export function setApplying(v: boolean): void {
  applying = v;
}

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function notifyFontsChanged(): void {
  document.dispatchEvent(new CustomEvent('fonts-changed'));
}

function rememberDir(filePath: string): void {
  const idx = filePath.lastIndexOf('/');
  if (idx > 0) lastPickerDir = filePath.slice(0, idx);
}

/** 返回某个多字重槽位已选的升序字重列表 */
export function getSelectedMultiWeights(slot: FontSlot): WeightLevel[] {
  if (!slot.multiWeights) return [];
  return MULTI_WEIGHTS.filter((w) => Boolean(slot.multiWeights?.[w]?.path));
}

/** 判断槽位在当前激活模式下是否已配置字体 */
export function isSlotConfigured(slot: FontSlot): boolean {
  if (slot.mode === 'multi') return getSelectedMultiWeights(slot).length > 0;
  return Boolean(slot.path);
}

/** 是否满足应用前提 (中文简体必须在当前模式下至少配好 1 份字体) */
export function canApply(): boolean {
  return isSlotConfigured(slots.hans);
}

// 高级配置: 日韩字体未选择时是否跟随中文简体
export let followHansEnabled = false;

export function isFollowHansEnabled(): boolean {
  return followHansEnabled;
}

export function setFollowHansEnabled(v: boolean): void {
  if (followHansEnabled === v) return;
  followHansEnabled = v;
  renderSlots();
}

function pickFontFor(key: SlotKey): void {
  fontPicker.show(lastPickerDir, (path, name) => {
    rememberDir(path);
    const slot = slots[key];
    slot.path = path;
    slot.fileName = name;
    notifyFontsChanged();
    renderSlots();
    void refreshSlotInfo(slot);
  });
}

function pickMultiFontFor(key: MultiSlotKey, weight: WeightLevel): void {
  fontPicker.show(lastPickerDir, (path, name) => {
    rememberDir(path);
    const slot = slots[key];
    if (!slot.multiWeights) slot.multiWeights = createEmptyMultiWeights();
    const entry = slot.multiWeights[weight];
    entry.path = path;
    entry.fileName = name;
    entry.sizeText = undefined;
    entry.subsetSizeText = undefined;
    notifyFontsChanged();
    renderSlots();
    void refreshMultiWeightInfo(slot, weight);
  });
}

function hansFallbackSummary(): string {
  if (slots.hans.mode === 'multi') {
    const count = getSelectedMultiWeights(slots.hans).length;
    return count > 0 ? `中文简体（多字重 ${count} 档）` : '中文简体';
  }
  return slots.hans.fileName || '中文简体';
}

// 未选择时的占位文案: 回退可视化 (WYSIWYG)
function slotPlaceholder(slot: FontSlot): string {
  if (slot.path) return slot.fileName;
  if (slot.key === 'hans') return '未选择字体文件';
  if (slot.key === 'ja' || slot.key === 'ko') {
    if (followHansEnabled) {
      const target = isSlotConfigured(slots.hans)
        ? `跟随：${hansFallbackSummary()}`
        : '跟随中文简体';
      return `未选择，${target}`;
    }
    return slot.key === 'ja' ? '未选择，保持系统日语字体' : '未选择，保持系统韩语字体';
  }
  if (isSlotConfigured(slots.hans)) {
    if (slot.key === 'mono') return '未选择，保持系统等宽字体';
    if (slot.key === 'emoji') return '未选择，保持系统 Emoji';
    return `默认使用：${hansFallbackSummary()}`;
  }
  return '未选择字体文件';
}

// 根据单字体模式是否存在可变字体决定是否启用字重覆写 (多字重槽位 / mono / emoji 不计入)
export function updateWghtModeDisabled(): void {
  const hasVar = MULTI_SLOT_KEYS.some(
    (k) => slots[k].mode === 'single' && Boolean(slots[k].path) && Boolean(slots[k].isVariable),
  );
  const hasAnyMulti = MULTI_SLOT_KEYS.some((k) => slots[k].mode === 'multi');

  if (wghtModeSelect) wghtModeSelect.disabled = !hasVar;
  if (wghtModeSub) {
    if (hasVar) {
      wghtModeSub.textContent = hasAnyMulti
        ? '单字体模式下的可变字体 wght 范围与实际字重等级不符时, 覆写对应家族配置 (多字重槽位不受影响)'
        : '可变字体 wght 范围与实际字重等级不符时, 按所选方式覆写对应语言家族配置';
    } else if (hasAnyMulti) {
      wghtModeSub.textContent = '多字重模式下各档位使用独立字体文件, 字重覆写已自动禁用';
    } else {
      wghtModeSub.textContent = '当前未选择可变字体 (中/日/韩/英文), 此功能不可用';
    }
  }
}

function renderModeToggle(slot: FontSlot): string {
  if (!slot.supportsMulti) {
    return `<md-icon class="slot-arrow">chevron_right</md-icon>`;
  }
  const singleActive = slot.mode === 'single' ? 'active' : '';
  const multiActive = slot.mode === 'multi' ? 'active' : '';
  return `
    <div class="slot-mode-toggle" role="group" aria-label="${slot.title}模式切换">
      <button type="button" class="slot-mode-btn ${singleActive}" data-key="${slot.key}" data-mode="single">可变字体</button>
      <button type="button" class="slot-mode-btn ${multiActive}" data-key="${slot.key}" data-mode="multi">多字重</button>
    </div>
  `;
}

function renderSingleBody(slot: FontSlot, required: boolean): string {
  const nameText = required ? '未选择字体，此项为必选项' : slotPlaceholder(slot);
  const ext = slot.path ? (slot.path.split('.').pop() ?? '').toUpperCase() : '';
  const sizeText = slot.subsetSizeText
    ? `${slot.sizeText || '…'} → ${slot.subsetSizeText}`
    : slot.sizeText || '…';
  const subsetBadge = slot.subsetSizeText
    ? `<span class="slot-meta-badge slot-meta-badge--subset" title="英文字体自带中文字形, 安装时已裁切为纯拉丁子集; 装入系统的是这个子集">已子集化</span>`
    : '';
  return `
    <div class="slot-file">
      ${
        slot.path
          ? `<md-icon-button class="slot-clear" data-key="${slot.key}" aria-label="取消选择">
               <md-icon>close</md-icon>
             </md-icon-button>`
          : ''
      }
      <div class="slot-file-text">
        <div class="slot-name ${!slot.path ? 'placeholder' : ''} ${required ? 'required' : ''}">${escapeHtml(nameText)}</div>
        ${
          slot.path
            ? `<div class="slot-meta"><span class="slot-meta-badge">${escapeHtml(sizeText)}</span>${ext ? `<span class="slot-meta-badge">${escapeHtml(ext)}</span>` : ''}${subsetBadge}${slot.isVariable ? `<span class="slot-meta-badge slot-meta-badge--variable">可变字体${slot.wghtRange ? ` ${escapeHtml(slot.wghtRange)}` : ''}</span>` : ''}</div>`
            : ''
        }
      </div>
      ${slot.supportsMulti ? `<md-icon class="slot-arrow slot-arrow--inline">chevron_right</md-icon>` : ''}
    </div>
  `;
}

function renderMultiBody(slot: FontSlot, required: boolean): string {
  const selected = getSelectedMultiWeights(slot);
  let bannerText = '';
  let bannerCls = 'slot-multi-summary';
  if (selected.length === 0) {
    if (slot.key === 'hans') {
      bannerText = required
        ? '请至少选择一个字重的字体文件（此项为必选项）'
        : '请点击下方档位选择字体，未选档位将自动匹配最接近字重';
      if (required) bannerCls += ' required';
    } else if (slot.key === 'ja' || slot.key === 'ko') {
      bannerText = followHansEnabled
        ? `未选任何字重，${isSlotConfigured(slots.hans) ? `跟随：${hansFallbackSummary()}` : '跟随中文简体'}`
        : '未选任何字重，保持系统字体';
    } else if (isSlotConfigured(slots.hans)) {
      bannerText = `未选任何字重，默认回退使用：${hansFallbackSummary()}`;
    } else {
      bannerText = '未选任何字重（可选），点击下方档位即可配置';
    }
  } else {
    bannerText = `已选 ${selected.length}/9 档 · 缺失档位自动就近匹配`;
  }

  const rows = MULTI_WEIGHTS.map((w) => {
    const entry = slot.multiWeights?.[w] ?? { weight: w, path: null, fileName: '' };
    const label = WEIGHT_LABELS[w] ?? '';
    const hasFile = Boolean(entry.path);
    let text = '';
    if (hasFile) {
      text = entry.fileName;
    } else if (selected.length > 0) {
      text = `未选（使用 ${nearestWeight(selected, w)}）`;
    } else if (slot.key === 'ja' || slot.key === 'ko') {
      text = followHansEnabled ? '跟随中文简体' : '保持系统字体';
    } else if (slot.key !== 'hans' && isSlotConfigured(slots.hans)) {
      text = '回退中文简体';
    } else {
      text = '点击选择字体';
    }

    const ext = entry.path ? (entry.path.split('.').pop() ?? '').toUpperCase() : '';
    const sizeText = entry.subsetSizeText
      ? `${entry.sizeText || '…'} → ${entry.subsetSizeText}`
      : entry.sizeText || '…';
    const subsetBadge = entry.subsetSizeText
      ? `<span class="slot-meta-badge slot-meta-badge--subset" title="英文字体自带中文字形, 安装时已裁切为纯拉丁子集">已子集化</span>`
      : '';

    return `
      <div class="slot-weight-row ${hasFile ? 'selected' : ''}" data-key="${slot.key}" data-weight="${w}">
        <div class="slot-weight-tag">
          <span class="slot-weight-num">${w}</span>
          <span class="slot-weight-label">${label}</span>
        </div>
        <div class="slot-weight-info">
          <div class="slot-weight-name ${hasFile ? '' : 'placeholder'}">${escapeHtml(text)}</div>
          ${
            hasFile
              ? `<div class="slot-meta"><span class="slot-meta-badge">${escapeHtml(sizeText)}</span>${ext ? `<span class="slot-meta-badge">${escapeHtml(ext)}</span>` : ''}${subsetBadge}</div>`
              : ''
          }
        </div>
        ${
          hasFile
            ? `<md-icon-button class="slot-weight-clear" data-key="${slot.key}" data-weight="${w}" aria-label="清除 ${w} 字重">
                 <md-icon>close</md-icon>
               </md-icon-button>`
            : `<md-icon class="slot-weight-arrow">chevron_right</md-icon>`
        }
      </div>
    `;
  }).join('');

  return `
    <div class="${bannerCls}">${escapeHtml(bannerText)}</div>
    <div class="slot-weight-list">${rows}</div>
  `;
}

export function renderSlots() {
  const anyOtherConfigured = Object.values(slots).some(
    (s) => s.key !== 'hans' && isSlotConfigured(s),
  );
  const renderSlotCard = (slot: FontSlot): string => {
    const configured = isSlotConfigured(slot);
    const required = slot.key === 'hans' && !configured && anyOtherConfigured;
    const body =
      slot.mode === 'multi' && slot.supportsMulti
        ? renderMultiBody(slot, required)
        : renderSingleBody(slot, required);

    return `
    <md-filled-card class="slot-card ${slot.key === 'hans' ? 'slot-hans' : ''} ${slot.mode === 'multi' ? 'is-multi' : ''} ${configured ? 'selected' : ''}" data-key="${slot.key}" data-mode="${slot.mode}">
      <div class="slot-header">
        <div class="slot-title-group">
          <span class="slot-title">${slot.title}</span>
        </div>
        ${renderModeToggle(slot)}
      </div>
      ${body}
    </md-filled-card>
  `;
  };

  const configuredMoreLanguages = MORE_LANGUAGE_SLOT_KEYS.filter((key) =>
    isSlotConfigured(slots[key]),
  ).length;
  const moreLanguagesSummary = configuredMoreLanguages
    ? `日语、韩语 · 已配置 ${configuredMoreLanguages} 项`
    : '日语、韩语';
  const moreLanguagesCard = `
    <md-filled-card class="more-languages-card ${moreLanguagesExpanded ? '' : 'collapsed'}" id="more-languages-card">
      <button type="button" class="more-languages-header" id="more-languages-toggle" aria-controls="more-languages-body" aria-expanded="${moreLanguagesExpanded ? 'true' : 'false'}">
        <div class="more-languages-title-group">
          <span class="more-languages-title">更多语言</span>
          <span class="more-languages-summary">${moreLanguagesSummary}</span>
        </div>
        <md-icon class="more-languages-arrow">expand_more</md-icon>
      </button>
      <div class="more-languages-body" id="more-languages-body" ${moreLanguagesExpanded ? '' : 'inert'}>
        <div class="more-languages-content">
          <div class="more-languages-slots">
            ${MORE_LANGUAGE_SLOT_KEYS.map((key) => renderSlotCard(slots[key])).join('\n')}
          </div>
        </div>
      </div>
    </md-filled-card>
  `;
  const primaryCards = PRIMARY_SLOT_KEYS.map((key) => renderSlotCard(slots[key])).join('\n');
  const utilityCards = UTILITY_SLOT_KEYS.map((key) => renderSlotCard(slots[key])).join('\n');
  slotsEl.innerHTML = `${primaryCards}\n${moreLanguagesCard}\n${utilityCards}`;

  // 绑定事件: 更多语言折叠区 (默认折叠)
  const moreLanguagesToggle = slotsEl.querySelector<HTMLButtonElement>('#more-languages-toggle');
  const moreLanguagesBody = slotsEl.querySelector<HTMLElement>('#more-languages-body');
  const moreLanguagesCardEl = slotsEl.querySelector<HTMLElement>('#more-languages-card');
  moreLanguagesToggle?.addEventListener('click', () => {
    moreLanguagesExpanded = !moreLanguagesExpanded;
    moreLanguagesCardEl?.classList.toggle('collapsed', !moreLanguagesExpanded);
    moreLanguagesBody?.toggleAttribute('inert', !moreLanguagesExpanded);
    moreLanguagesToggle.setAttribute('aria-expanded', String(moreLanguagesExpanded));
  });

  // 绑定事件: 模式切换按钮 (可变字体 / 多字重)
  slotsEl.querySelectorAll<HTMLButtonElement>('.slot-mode-btn').forEach((btn) => {
    btn.addEventListener('click', (e) => {
      e.stopPropagation();
      const key = btn.dataset.key as MultiSlotKey;
      const mode = btn.dataset.mode as SlotMode;
      const slot = slots[key];
      if (!slot || slot.mode === mode) return;
      slot.mode = mode;
      notifyFontsChanged();
      renderSlots();
    });
  });

  // 绑定事件: 单字体整卡点击选择
  slotsEl.querySelectorAll<HTMLElement>('.slot-card').forEach((card) => {
    card.addEventListener('click', () => {
      if (card.dataset.mode === 'multi') return;
      pickFontFor(card.dataset.key as SlotKey);
    });
  });

  // 绑定事件: 单字体清除
  slotsEl.querySelectorAll<HTMLElement>('.slot-clear').forEach((btn) => {
    btn.addEventListener('click', (e) => {
      e.stopPropagation();
      const slot = slots[btn.dataset.key as SlotKey];
      slot.path = null;
      slot.fileName = '';
      slot.sizeText = undefined;
      slot.isVariable = false;
      slot.wghtRange = undefined;
      slot.subsetSizeText = undefined;
      void exec(`rm -f ${shellQuote(`${TEST_FONT_DIR}/${slot.key}.ttf`)}`);
      notifyFontsChanged();
      renderSlots();
    });
  });

  // 绑定事件: 多字重行点击选择
  slotsEl.querySelectorAll<HTMLElement>('.slot-weight-row').forEach((row) => {
    row.addEventListener('click', (e) => {
      e.stopPropagation();
      const key = row.dataset.key as MultiSlotKey;
      const weight = Number(row.dataset.weight) as WeightLevel;
      pickMultiFontFor(key, weight);
    });
  });

  // 绑定事件: 多字重单档清除
  slotsEl.querySelectorAll<HTMLElement>('.slot-weight-clear').forEach((btn) => {
    btn.addEventListener('click', (e) => {
      e.stopPropagation();
      const key = btn.dataset.key as MultiSlotKey;
      const weight = Number(btn.dataset.weight) as WeightLevel;
      const entry = slots[key].multiWeights?.[weight];
      if (!entry) return;
      entry.path = null;
      entry.fileName = '';
      entry.sizeText = undefined;
      entry.subsetSizeText = undefined;
      void exec(`rm -f ${shellQuote(`${TEST_FONT_DIR}/multi-${key}-${weight}.ttf`)}`);
      notifyFontsChanged();
      renderSlots();
    });
  });

  if (applyBtn) {
    const onConfig = document.getElementById('config-view')?.classList.contains('active') ?? false;
    applyBtn.style.display = onConfig && canApply() ? '' : 'none';
    applyBtn.disabled = applying;
  }
  updateWghtModeDisabled();
  document.dispatchEvent(new CustomEvent('slots-rendered'));
}

export async function copyFont(src: string, dest: string) {
  const { errno, stderr } = await exec(`cp -f ${shellQuote(src)} ${shellQuote(dest)}`);
  if (errno !== 0) throw new Error(`复制失败: ${stderr}`);
}

// 选择用于覆写的 wght 范围: 从当前处于单字体模式的多字重槽位收集, 取跨度最小者; 无可变返回 null
export function pickWghtRange(): { min: number; max: number } | null {
  let best: { min: number; max: number } | null = null;
  let bestSpan = Infinity;
  for (const key of MULTI_SLOT_KEYS) {
    if (slots[key].mode !== 'single' || !slots[key].path) continue;
    const r = slots[key]?.wghtRange;
    if (!r) continue;
    const m = r.match(/^(\d+)-(\d+)$/);
    if (!m) continue;
    const min = Number(m[1]);
    const max = Number(m[2]);
    const span = max - min;
    if (span < bestSpan) {
      bestSpan = span;
      best = { min, max };
    }
  }
  return best;
}

// 选择单字体后: 复制到 fonts-test 供解析, 更新卡片显示的名称/大小
async function refreshSlotInfo(slot: FontSlot) {
  if (!slot.path) return;
  if (slot.key === 'en') slot.subsetSizeText = undefined;
  try {
    await exec(`cp -f ${shellQuote(slot.path)} ${shellQuote(`${TEST_FONT_DIR}/${slot.key}.ttf`)}`);
    const info = await readFontInfo(`${slot.key}.ttf`);
    if (info.name) slot.fileName = info.name;
    if (info.sizeText) slot.sizeText = info.sizeText;
    slot.isVariable = Boolean(info.isVariable);
    slot.wghtRange = info.wghtRange;
    renderSlots();
  } catch {
    // 忽略解析失败, 保持选择器返回的文件名
  }
}

// 选择多字重后: 复制到 fonts-test 供解析与测试预览, 更新该档位名称/大小
async function refreshMultiWeightInfo(slot: FontSlot, weight: WeightLevel) {
  const entry = slot.multiWeights?.[weight];
  if (!entry?.path) return;
  if (slot.key === 'en') entry.subsetSizeText = undefined;
  const testFile = `multi-${slot.key}-${weight}.ttf`;
  try {
    await exec(
      `mkdir -p ${shellQuote(TEST_FONT_DIR)} && cp -f ${shellQuote(entry.path)} ${shellQuote(`${TEST_FONT_DIR}/${testFile}`)}`,
    );
    const info = await readFontInfo(testFile);
    if (info.name) entry.fileName = info.name;
    if (info.sizeText) entry.sizeText = info.sizeText;
    renderSlots();
  } catch {
    // 忽略解析失败
  }
}

// 刷新英文槽位 (单字体及多字重各档) 的子集信息, 不负责重绘
export async function refreshEnSubset(): Promise<void> {
  slots.en.subsetSizeText = (await getEnSubsetSizeText()) ?? undefined;
  const enWeights = getSelectedMultiWeights(slots.en);
  const subMap = await getEnMultiSubsetSizes(enWeights);
  for (const w of MULTI_WEIGHTS) {
    const entry = slots.en.multiWeights?.[w];
    if (entry) entry.subsetSizeText = subMap[w];
  }
}

// 打开 WebUI 时: 复制 FONTS/ 到 fonts-test, 读取已有字体与模式配置填充卡片
async function loadExistingFonts() {
  const [available, modes, followHans] = await Promise.all([
    ensureFontsCopy(),
    readSlotModes(),
    readFollowHans(),
  ]);
  followHansEnabled = followHans;
  for (const key of SLOT_KEYS) {
    const slot = slots[key];
    if (slot.supportsMulti) {
      slot.mode = modes[key as MultiSlotKey];
    }
    const file = `${key}.ttf`;
    if (available.includes(file)) {
      const info = await readFontInfo(file);
      slot.path = `${FONTS_DIR}/${file}`;
      slot.fileName = info.name ?? file;
      if (info.sizeText) slot.sizeText = info.sizeText;
      slot.isVariable = Boolean(info.isVariable);
      slot.wghtRange = info.wghtRange;
    }
    if (slot.supportsMulti && slot.multiWeights) {
      for (const w of MULTI_WEIGHTS) {
        const mf = `multi-${key}-${w}.ttf`;
        if (!available.includes(mf)) continue;
        const info = await readFontInfo(mf);
        const entry = slot.multiWeights[w];
        entry.path = `${MULTI_DIR}/${key}/${w}.ttf`;
        entry.fileName = info.name ?? `${w}.ttf`;
        if (info.sizeText) entry.sizeText = info.sizeText;
      }
    }
  }
  await refreshEnSubset();
  notifyFontsChanged();
  renderSlots();
}

renderSlots();
void loadExistingFonts();

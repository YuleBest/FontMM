import { exec, shellQuote } from './ksu';
import {
  FONTS_DIR,
  MULTI_DIR,
  MULTI_SLOT_KEYS,
  MULTI_WEIGHTS,
  SLOT_KEYS,
  SLOT_MODES_FILE,
  TEST_FONT_DIR,
} from './constants';
import { formatSize } from './fontInfo';
import type { MultiSlotKey, SlotMode, WeightLevel } from './types';

// 复制 FONTS/ 到 webroot/fonts-test, 供页面加载与名称解析
// (WebView 无法直接访问模块外部目录, 符号链接在真机也不可靠, 直接复制)
//
// 只复制单字体槽位与多字重槽位的用户字体, 跳过 .en-subset.ttf / .subset-*.ttf 等中转文件。
// 结尾加 `:` 保证任一可选文件不存在时整体退出码仍为 0 (issue #11)。
const SLOT_FILES = SLOT_KEYS.map((key) => `${key}.ttf`);

export async function ensureFontsCopy(): Promise<string[]> {
  const multiCmds: string[] = [];
  for (const s of MULTI_SLOT_KEYS) {
    for (const w of MULTI_WEIGHTS) {
      multiCmds.push(
        `[ -f '${MULTI_DIR}/${s}/${w}.ttf' ] && cp -f '${MULTI_DIR}/${s}/${w}.ttf' '${TEST_FONT_DIR}/multi-${s}-${w}.ttf'`,
      );
    }
  }
  const copyCmd = [
    `rm -rf '${TEST_FONT_DIR}'`,
    `mkdir -p '${TEST_FONT_DIR}'`,
    ...SLOT_FILES.map(
      (f) => `[ -f '${FONTS_DIR}/${f}' ] && cp -f '${FONTS_DIR}/${f}' '${TEST_FONT_DIR}/${f}'`,
    ),
    ...multiCmds,
    ':', // 兜底: 保证整体退出码为 0
  ].join('\n');
  try {
    const { errno } = await exec(copyCmd);
    if (errno !== 0) return [];
  } catch {
    return [];
  }
  return listFontsDir();
}

// 列出 fonts-test/ 下的字体文件名 (不含目录前缀)
export async function listFontsDir(): Promise<string[]> {
  try {
    const { errno, stdout } = await exec(
      `find ${shellQuote(TEST_FONT_DIR)} -maxdepth 1 -mindepth 1 -type f`,
    );
    if (errno !== 0) return [];
    return stdout
      .split('\n')
      .map((s) => s.trim())
      .filter(Boolean)
      .map((p) => p.slice(p.lastIndexOf('/') + 1));
  } catch {
    return [];
  }
}

// 读取槽位模式配置 (FONTS/slot-modes.txt), 缺失时全部默认 'single'
export async function readSlotModes(): Promise<Record<MultiSlotKey, SlotMode>> {
  const modes: Record<MultiSlotKey, SlotMode> = {
    hans: 'single',
    hant: 'single',
    en: 'single',
    ja: 'single',
    ko: 'single',
  };
  try {
    const { errno, stdout } = await exec(`cat ${shellQuote(SLOT_MODES_FILE)} 2>/dev/null || true`);
    if (errno !== 0) return modes;
    for (const raw of stdout.split('\n')) {
      const line = raw.split('#')[0].trim();
      const idx = line.indexOf('=');
      if (idx <= 0) continue;
      const k = line.slice(0, idx).trim();
      const v = line.slice(idx + 1).trim();
      if (MULTI_SLOT_KEYS.includes(k as MultiSlotKey) && (v === 'single' || v === 'multi')) {
        modes[k as MultiSlotKey] = v;
      }
    }
  } catch {
    // 忽略读取失败
  }
  return modes;
}

// 写入槽位模式配置 (FONTS/slot-modes.txt)
export async function writeSlotModes(modes: Record<MultiSlotKey, SlotMode>): Promise<void> {
  const content = MULTI_SLOT_KEYS.map((key) => `${key}=${modes[key]}`).join('\n');
  await exec(
    `mkdir -p ${shellQuote(FONTS_DIR)} && printf '%s\\n' ${shellQuote(content)} > ${shellQuote(SLOT_MODES_FILE)}`,
  );
}

// 日韩字体未选时是否跟随中文简体 (FONTS/ja-ko-follow.txt: "1" 开启, "0" 关闭)
export const FOLLOW_HANS_FILE = `${FONTS_DIR}/ja-ko-follow.txt`;

export async function readFollowHans(): Promise<boolean> {
  try {
    const { errno, stdout } = await exec(`cat ${shellQuote(FOLLOW_HANS_FILE)} 2>/dev/null || true`);
    return errno === 0 && stdout.trim() === '1';
  } catch {
    return false;
  }
}

export async function writeFollowHans(enabled: boolean): Promise<void> {
  try {
    await exec(
      `mkdir -p ${shellQuote(FONTS_DIR)} && printf '%s\\n' '${enabled ? '1' : '0'}' > ${shellQuote(FOLLOW_HANS_FILE)}`,
    );
  } catch {
    // 忽略写入失败
  }
}

// 英文字体子集文件: apply.sh 子集化成功时写入 FONTS/.en-subset.ttf (issue #10),
// 安装到 system/fonts 的就是它, 大小通常比原字体小两个数量级 (issue #14)。
export const EN_SUBSET_FILE = `${FONTS_DIR}/.en-subset.ttf`;

// 读取英文单字体子集大小 (无子集返回 null)。
// 要求子集比 en.ttf 新 —— 换过英文字体但还没重新应用时, 旧子集不该继续展示。
export async function getEnSubsetSizeText(): Promise<string | null> {
  // dev 假数据: 真机没应用过就没有该文件, 徽标无从预览
  if (import.meta.env.DEV) return '218 KB';
  try {
    const subset = shellQuote(EN_SUBSET_FILE);
    const { errno, stdout } = await exec(
      `[ -f ${subset} ] && [ ${subset} -nt ${shellQuote(`${FONTS_DIR}/en.ttf`)} ] && wc -c < ${subset}`,
    );
    if (errno !== 0) return null;
    const bytes = Number(stdout.trim());
    return Number.isFinite(bytes) && bytes > 0 ? formatSize(bytes) : null;
  } catch {
    return null;
  }
}

// 读取英文多字重各档位的子集大小 (无子集时不包含该字重)
export async function getEnMultiSubsetSizes(
  weights: WeightLevel[],
): Promise<Partial<Record<WeightLevel, string>>> {
  const out: Partial<Record<WeightLevel, string>> = {};
  if (weights.length === 0) return out;
  if (import.meta.env.DEV) {
    for (const w of weights) out[w] = `${170 + Math.round(w / 20)} KB`;
    return out;
  }
  const checks = weights.map((w) => {
    const sub = shellQuote(`${MULTI_DIR}/en/.subset-${w}.ttf`);
    const orig = shellQuote(`${MULTI_DIR}/en/${w}.ttf`);
    return `if [ -f ${sub} ] && [ ${sub} -nt ${orig} ]; then echo "${w}:$(wc -c < ${sub})"; fi`;
  });
  try {
    const { errno, stdout } = await exec(checks.join('; '));
    if (errno !== 0) return out;
    for (const line of stdout.split('\n')) {
      const m = line.trim().match(/^(\d+):(\d+)$/);
      if (!m) continue;
      const w = Number(m[1]) as WeightLevel;
      const bytes = Number(m[2]);
      if (Number.isFinite(bytes) && bytes > 0) out[w] = formatSize(bytes);
    }
  } catch {
    // 忽略读取失败
  }
  return out;
}

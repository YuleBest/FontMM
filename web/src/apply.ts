import { exec, shellQuote, toast } from './ksu';
import {
  canApply,
  copyFont,
  isFollowHansEnabled,
  refreshEnSubset,
  renderSlots,
  setApplying,
  slots,
} from './slots';
import { getSelectedWghtMode, writeWghtMode } from './wght';
import { writeFollowHans, writeSlotModes } from './fontFiles';
import { applyBtn } from './dom';
import { FONTS_DIR, MULTI_DIR, MULTI_SLOT_KEYS, MULTI_WEIGHTS } from './constants';
import type { MultiSlotKey, SlotKey } from './types';

const logDialog = document.getElementById('log-dialog') as any;
const logContent = document.getElementById('log-content')!;

document.getElementById('log-close')?.addEventListener('click', () => {
  logDialog.open = false;
});

async function syncSingleSlot(key: SlotKey): Promise<void> {
  const slot = slots[key];
  const dest = `${FONTS_DIR}/${key}.ttf`;
  if (slot.path) {
    if (slot.path !== dest) await copyFont(slot.path, dest);
  } else {
    await exec(`rm -f ${shellQuote(dest)}`);
  }
}

async function syncMultiSlot(key: MultiSlotKey): Promise<void> {
  const slot = slots[key];
  const dir = `${MULTI_DIR}/${key}`;
  await exec(`mkdir -p ${shellQuote(dir)}`);
  for (const w of MULTI_WEIGHTS) {
    const entry = slot.multiWeights?.[w];
    const dest = `${dir}/${w}.ttf`;
    if (entry?.path) {
      if (entry.path !== dest) await copyFont(entry.path, dest);
    } else {
      const sub = key === 'en' ? ` ${shellQuote(`${dir}/.subset-${w}.ttf`)}` : '';
      await exec(`rm -f ${shellQuote(dest)}${sub}`);
    }
  }
}

async function apply() {
  if (!canApply()) return;
  setApplying(true);
  renderSlots();
  try {
    // 保存各槽位模式 (可变字体/多字重) 与字重覆写模式; 两种模式的字体文件互不删除
    await writeSlotModes({
      hans: slots.hans.mode,
      hant: slots.hant.mode,
      en: slots.en.mode,
      ja: slots.ja.mode,
      ko: slots.ko.mode,
    });
    await writeWghtMode(getSelectedWghtMode());
    await writeFollowHans(isFollowHansEnabled());

    for (const key of MULTI_SLOT_KEYS) {
      if (slots[key].mode === 'multi') {
        await syncMultiSlot(key);
      } else {
        await syncSingleSlot(key);
      }
    }
    await syncSingleSlot('mono');
    await syncSingleSlot('emoji');

    // apply.sh 会完成系统字体复制、英文单/多字重子集化以及 fontmm-wght -sync XML 同步
    const { errno, stdout, stderr } = await exec('sh /data/adb/modules/FontMM/apply.sh');
    if (errno !== 0) throw new Error(stderr || stdout || 'apply.sh 执行失败');

    if (logContent && logDialog) {
      logContent.textContent = stdout;
      logDialog.open = true;
    }
    toast('字体已应用，重启后生效');
    document.dispatchEvent(new CustomEvent('fonts-changed'));
  } catch (e) {
    toast(`应用失败: ${String(e)}`);
  } finally {
    setApplying(false);
    // 应用后刷新英文子集结果 (issue #14): 子集大小只有跑过 apply.sh 才知道
    await refreshEnSubset();
    renderSlots();
  }
}

applyBtn?.addEventListener('click', apply);

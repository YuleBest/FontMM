export type SlotKey = 'hans' | 'hant' | 'en' | 'ja' | 'ko' | 'mono' | 'emoji';
export type MultiSlotKey = 'hans' | 'hant' | 'en' | 'ja' | 'ko';
export type SlotMode = 'single' | 'multi';
export type WeightLevel = 100 | 200 | 300 | 400 | 500 | 600 | 700 | 800 | 900;

export interface MultiWeightEntry {
  weight: WeightLevel;
  path: string | null;
  fileName: string;
  sizeText?: string;
  /** 英文字体裁切后的子集大小 (如 "184 KB"), 仅 en 槽位子集有效时存在 */
  subsetSizeText?: string;
}

export interface FontSlot {
  key: SlotKey;
  title: string;
  /** 是否支持切换多字重模式 (仅 hans/hant/en/ja/ko) */
  supportsMulti?: boolean;
  /** 当前模式 ('single'=可变/单字体, 'multi'=多字重) */
  mode: SlotMode;
  /** 单字体模式选中文件路径 (与 multiWeights 各自保留, 切换模式不丢失) */
  path: string | null;
  fileName: string;
  /** 字体大小展示文本 (如 "12.5 MB"), 异步获取 */
  sizeText?: string;
  /** 是否为可变字体 (fvar 表存在), 异步获取 */
  isVariable?: boolean;
  /** wght 轴范围 (如 "100-900"), 可变字体时有 */
  wghtRange?: string;
  /** 英文字体裁切后的子集大小 (如 "218 KB"), 仅英文槽位且子集有效时存在 (issue #14) */
  subsetSizeText?: string;
  /** 多字重模式下各档位字体配置 */
  multiWeights?: Record<WeightLevel, MultiWeightEntry>;
}

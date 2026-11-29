// fontsXml.ts — 字重覆写 UI 辅助 (生成逻辑已迁移至 Go 程序 fontmm-wght)
// 仅保留 UI 渲染滑块默认值所需的函数

export const WEIGHTS = [100, 200, 300, 400, 500, 600, 700, 800, 900];

/** 平均分配: 计算 weight w 对应的 axis wght 值 (400 固定, 两端线性插值, 向下取整) */
export function averagedAxis(min: number, max: number, w: number): number {
  if (w === 400) return 400;
  if (w < 400) return Math.floor(min + ((400 - min) * (w - 100)) / 300);
  return Math.floor(400 + ((max - 400) * (w - 400)) / 500);
}

/**
 * 从已选字重列表中挑选最接近 target 的档位 (与 Go 引擎 NearestWeight 保持一致)。
 * 距离相等时: target >= 400 偏向更重档位, target < 400 偏向更轻档位。
 */
export function nearestWeight(available: number[], target: number): number {
  if (available.length === 0) return 400;
  let best = available[0];
  let bestDist = Math.abs(best - target);
  for (let i = 1; i < available.length; i++) {
    const w = available[i];
    const d = Math.abs(w - target);
    if (
      d < bestDist ||
      (d === bestDist && ((target >= 400 && w > best) || (target < 400 && w < best)))
    ) {
      best = w;
      bestDist = d;
    }
  }
  return best;
}

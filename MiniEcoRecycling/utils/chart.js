/**
 * Canvas 2D 迷你柱状图（零依赖）
 * ------------------------------------------------------------------
 * 为什么不用 ECharts：ec-canvas 会让小程序包体增 500KB 以上，而管理台只需要
 * 「按天一根柱 + 柱顶数值 + 底部日期」这一种图形。自己画 100 行就够，
 * 还省掉一次组件初始化。
 *
 * 调用方负责 dpr 缩放与 canvas.width/height 设置，这里只按 CSS 像素绘制。
 */

const TEAL = '#0f766e';
const TEAL_DARK = '#0b5c55';
const AXIS = '#e7ecea';
const LABEL = '#98a0a8';

/** 重量格式化：≥1000kg 用吨，避免柱顶出现 12000kg 这种长串 */
function fmtKg(v) {
  const n = Number(v) || 0;
  if (n <= 0) return '0';
  return n >= 1000 ? (n / 1000).toFixed(1) + 't' : Math.round(n) + 'kg';
}

/** 顶部圆角矩形：小程序 Canvas 2D 的 roundRect 在低版本基础库不一定有 */
function roundTopRect(ctx, x, y, w, h, r) {
  const rr = Math.min(r, w / 2, h);
  ctx.beginPath();
  ctx.moveTo(x, y + h);
  ctx.lineTo(x, y + rr);
  ctx.quadraticCurveTo(x, y, x + rr, y);
  ctx.lineTo(x + w - rr, y);
  ctx.quadraticCurveTo(x + w, y, x + w, y + rr);
  ctx.lineTo(x + w, y + h);
  ctx.closePath();
}

/**
 * 画重量趋势柱状图。
 *
 * items: [{ date, label, kg, trips }]，按日期升序、缺失天已由后端补零。
 * 返回是否有任何非零数据，供页面决定要不要显示空状态文案。
 */
function drawTrend(ctx, width, height, items) {
  const list = items || [];
  ctx.clearRect(0, 0, width, height);
  if (!list.length || width <= 0 || height <= 0) return false;

  const padL = 8;
  const padR = 8;
  const padT = 30;
  const padB = 32;
  const plotW = width - padL - padR;
  const plotH = height - padT - padB;

  let max = 0;
  list.forEach((it) => {
    if ((it.kg || 0) > max) max = it.kg || 0;
  });
  const top = max > 0 ? max : 1;

  // 基线：没有它时全零的一天看起来像图画错了
  ctx.strokeStyle = AXIS;
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(padL, padT + plotH + 0.5);
  ctx.lineTo(padL + plotW, padT + plotH + 0.5);
  ctx.stroke();

  const n = list.length;
  const slot = plotW / n;
  const barW = Math.min(28, slot * 0.5);
  // 30 根柱时每根都标日期会糊成一片，按固定间隔抽稀
  const labelEvery = n <= 7 ? 1 : Math.ceil(n / 6);
  let hasData = false;

  list.forEach((it, i) => {
    const kg = it.kg || 0;
    const bh = (kg / top) * plotH;
    const x = padL + slot * i + (slot - barW) / 2;
    const y = padT + plotH - bh;

    if (bh > 0.5) {
      hasData = true;
      ctx.fillStyle = TEAL;
      roundTopRect(ctx, x, y, barW, bh, 6);
      ctx.fill();

      // 数值只在柱数不多时标，否则 30 个标签会互相压住
      if (n <= 7) {
        ctx.fillStyle = TEAL_DARK;
        ctx.font = '10px sans-serif';
        ctx.textAlign = 'center';
        ctx.fillText(fmtKg(kg), x + barW / 2, y - 6);
      }
    }

    if (i % labelEvery === 0) {
      ctx.fillStyle = LABEL;
      ctx.font = '10px sans-serif';
      ctx.textAlign = 'center';
      ctx.fillText(it.label || '', padL + slot * i + slot / 2, padT + plotH + 18);
    }
  });

  return hasData;
}

module.exports = { drawTrend, fmtKg };

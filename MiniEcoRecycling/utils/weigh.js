/**
 * 称重仿真核心协议（纯 JS，无 wx 依赖）
 * ------------------------------------------------------------------
 * 与 wx-iot-control/core/weigh.ts 保持同一套报文口径：
 *   EMS  : "US/ST,NT,<8 位右对齐重量> kg\r\n"
 *   DS10 : 0x02 + 符号(+/-) + 6 位数字重量 + 1 位小数字符 + 2 位大写 hex XOR 校验(ASCII) + 0x03
 * 状态机按时间采样，输出 7 个阶段：前轮上磅 → 持续上磅 → 动态波动 →
 * 车辆停稳（可手动/超时驶出）→ 下车离磅 → 最终稳定（0kg）。
 */

const TARGET_WEIGHT_MIN = 1000;
const TARGET_WEIGHT_MAX = 100000;
const SPEED_MIN = 1;
const SPEED_MAX = 15;
const INTERVALS = [200, 500, 1000];
const WEIGHT_STEPS = [2, 5, 10, 20];

const phaseLabels = {
  idle: '待机',
  front_axle: '前轮上磅',
  ramp_up: '持续上磅',
  oscillation: '动态波动',
  settled_with_driver: '车辆停稳',
  ramp_down: '下车离磅',
  final_stable: '最终稳定',
};

function clamp(value, min, max) {
  return Math.min(max, Math.max(min, value));
}

function round(value, places) {
  const factor = Math.pow(10, places);
  return Math.round(value * factor) / factor;
}

function smooth(p) {
  return p * p * (3 - 2 * p);
}

function encode(text) {
  const part = encodeURIComponent(text);
  const bytes = [];
  for (let i = 0; i < part.length; i++) {
    if (part[i] === '%') {
      bytes.push(parseInt(part.slice(i + 1, i + 3), 16));
      i += 2;
    } else {
      bytes.push(part.charCodeAt(i));
    }
  }
  return new Uint8Array(bytes);
}

function hexOf(bytes) {
  return Array.from(bytes, (b) => b.toString(16).toUpperCase().padStart(2, '0')).join(' ');
}

// DS10 的 6 位重量区最多容纳 999999；目标或动态波动超出时自动退回整数位，避免截断。
function ds10Decimals(options, magnitude) {
  if (!options.allowDecimal) return 0;
  let places = 1;
  while (places > 0 && Math.round(Math.abs(magnitude) * Math.pow(10, places)) > 999999) places--;
  return places;
}

function normalizeWeight(value, options) {
  const base = Number.isFinite(value) ? Math.max(0, value) : 0;
  if (options.allowDecimal) return round(base, 1);
  const step = Number.isFinite(options.weightStepKg) && options.weightStepKg > 0 ? options.weightStepKg : 5;
  return Math.round(base / step) * step;
}

function buildFrame(status, value, options) {
  const weight = normalizeWeight(value, options);
  if (options.protocol === 'ds10') {
    const places = ds10Decimals(options, Math.max(Math.abs(options.targetWeight), Math.abs(weight)));
    const sign = weight < 0 ? '-' : '+';
    const scaled = Math.round(Math.abs(weight) * Math.pow(10, places));
    const digits = String(scaled).padStart(6, '0').slice(-6);
    const source = sign + digits + String(places);
    let checksum = 0;
    for (let i = 0; i < source.length; i++) checksum ^= source.charCodeAt(i);
    const checksumText =
      ((checksum >> 4) & 0x0f).toString(16).toUpperCase() + (checksum & 0x0f).toString(16).toUpperCase();
    const text = '\u0002' + source + checksumText + '\u0003';
    const bytes = encode(text);
    return {
      weight,
      status,
      encoding: 'hex',
      preview: 'ASCII: \\x02' + source + checksumText + '\\x03',
      hex: 'HEX: ' + hexOf(bytes),
      text,
      bytes,
    };
  }
  const textWeight = options.allowDecimal ? round(weight, 1).toFixed(1) : String(Math.round(weight));
  const padded = textWeight.padStart(8, ' ');
  const text = status + ',NT,' + padded + ' kg\r\n';
  const bytes = encode(text);
  return {
    weight,
    status,
    encoding: 'plain',
    preview: 'ASCII: ' + status + ',NT,' + padded + ' kg\\r\\n',
    hex: 'HEX: ' + hexOf(bytes),
    text,
    bytes,
  };
}

function encodeFrame(phase, value, options) {
  const stable = phase === 'settled_with_driver' || phase === 'final_stable';
  const status = stable ? 'ST' : 'US';
  const frame = buildFrame(status, value, options);
  frame.phase = phase;
  frame.stable = stable;
  return frame;
}

// 空闲时展示「车辆停稳」目标报文，便于发帧前核对协议格式。
function previewFrame(options) {
  return encodeFrame('settled_with_driver', options.targetWeight, options);
}

function timingFor(speedKmh) {
  const factor = 6 / clamp(speedKmh, SPEED_MIN, SPEED_MAX);
  return {
    frontMs: Math.max(300, Math.round(1200 * factor)),
    rampUpMs: Math.max(600, Math.round(2600 * factor)),
    oscillationMs: Math.max(300, Math.round(1400 * factor)),
    settledHoldMs: Math.max(1200, Math.round(6000 * factor)),
    rampDownMs: Math.max(500, Math.round(2200 * factor)),
  };
}

/** 按时间采样的确定性状态机：上磅→持续上磅→波动→停稳（超时自动驶出）→下磅→空秤。 */
class WeighSimulation {
  constructor(options, now) {
    this.options = options;
    this.cycleStart = now;
    this.exitAt = null;
    this.timing = timingFor(options.speedKmh);
  }

  restart(now) {
    this.cycleStart = now;
    this.exitAt = null;
  }

  requestExit(now) {
    const current = this.sample(now);
    if (current.phase !== 'settled_with_driver' || this.exitAt !== null) return false;
    this.exitAt = now;
    return true;
  }

  sample(now) {
    const options = this.options;
    const elapsed = Math.max(0, now - this.cycleStart);
    const timing = this.timing;
    const frontMs = timing.frontMs;
    const rampUpMs = timing.rampUpMs;
    const oscillationMs = timing.oscillationMs;
    const settledStart = frontMs + rampUpMs + oscillationMs;
    const autoExit = settledStart + timing.settledHoldMs;
    const exitAt = this.exitAt === null ? autoExit : this.exitAt;
    const target = options.targetWeight;

    const make = (phase, ratio, exitWaiting, finalStable) => ({
      phase,
      weight: normalizeWeight(target * ratio, options),
      stable: phase === 'settled_with_driver' || phase === 'final_stable',
      exitWaiting: !!exitWaiting,
      finalStable: !!finalStable,
      elapsedMs: elapsed,
    });

    if (elapsed < exitAt) {
      if (elapsed < frontMs) {
        const p = frontMs > 0 ? elapsed / frontMs : 1;
        return make('front_axle', 0.34 * smooth(p) + 0.008 * Math.sin(p * Math.PI * 3) * (1 - p), false, false);
      }
      if (elapsed < frontMs + rampUpMs) {
        const p = rampUpMs > 0 ? (elapsed - frontMs) / rampUpMs : 1;
        return make(
          'ramp_up',
          0.34 + 0.66 * smooth(p) + 0.015 * Math.sin(p * Math.PI * 4) * (1 - p),
          false,
          false
        );
      }
      if (elapsed < settledStart) {
        const p = oscillationMs > 0 ? (elapsed - frontMs - rampUpMs) / oscillationMs : 1;
        return make('oscillation', 1 + 0.02 * Math.sin(p * Math.PI * 4) * (1 - p), false, false);
      }
      return make('settled_with_driver', 1, true, false);
    }
    const after = elapsed - exitAt;
    if (after < timing.rampDownMs) {
      const p = timing.rampDownMs > 0 ? after / timing.rampDownMs : 1;
      const ratio = Math.max(0, 1 - smooth(p) + 0.02 * Math.sin(p * Math.PI * 3) * (1 - p));
      return make('ramp_down', ratio, false, false);
    }
    return make('final_stable', 0, false, true);
  }
}

module.exports = {
  TARGET_WEIGHT_MIN,
  TARGET_WEIGHT_MAX,
  SPEED_MIN,
  SPEED_MAX,
  INTERVALS,
  WEIGHT_STEPS,
  phaseLabels,
  encode,
  normalizeWeight,
  encodeFrame,
  previewFrame,
  timingFor,
  WeighSimulation,
};

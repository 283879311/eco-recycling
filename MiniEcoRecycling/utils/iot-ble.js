/**
 * iothub ESP32 近场蓝牙客户端（管理台称重仿真专用）
 * ------------------------------------------------------------------
 * 只做称重仿真需要的最小闭环，不涉及 ThingsBoard / MQTT：
 *   1. 扫描 NUS 服务（6E400001-...）附近的 iothub 设备并连接
 *   2. 通过 CMD 特征（0004 写 / 0005 通知）读取设备身份、用设备管理员
 *      账号密码登录，再发 config.get / uart.runtime / data.loopback 等命令
 *   3. 通过 DATA 特征（0002 写 / 0003 通知）把称重报文按 20 字节分片
 *      串行写入设备，由固件按 data_pipe 路由转发到 UART1
 *
 * 协议口径与 wx-iot-control/miniprogram/core/ble.ts 一致：
 *   - 命令帧为一行 JSON（\n 结尾），响应为 JSON 对象，可能跨多条通知
 *   - 两次命令间隔至少 210ms；单条命令一次只允许在途一条
 *   - 蓝牙断开/手机关蓝牙后自动复位会话，页面通过 onState 感知
 */
const SERVICE = '6E400001-B5A3-F393-E0A9-E50E24DCCA9E';
const DATA_RX = '6E400002-B5A3-F393-E0A9-E50E24DCCA9E';
const DATA_TX = '6E400003-B5A3-F393-E0A9-E50E24DCCA9E';
const RX = '6E400004-B5A3-F393-E0A9-E50E24DCCA9E';
const TX = '6E400005-B5A3-F393-E0A9-E50E24DCCA9E';

function delay(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function upper(v) {
  return String(v || '').toUpperCase();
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

/**
 * 微信蓝牙接口的常见失败（errMsg 关键字优先，errCode 兜底）：
 *   - 蓝牙属于隐私接口：小程序后台《用户隐私保护指引》未声明蓝牙用途、或用户
 *     还没同意隐私导引时，真机上 openBluetoothAdapter / startBluetoothDevicesDiscovery
 *     直接 fail（开发者工具通常不校验，表现为「工具正常、真机报错」）。
 *   - 安卓扫描 BLE 还依赖系统定位与微信定位权限。
 */
const ERR_RULES = [
  { test: /privacy permission is not authorized|privacy.*not authorized/i, text: '请先同意《用户隐私保护指引》中的蓝牙用途后重试' },
  { test: /scope is not declared|not declared in the privacy|api is not authorized|api.*not declared/i, text: '小程序未在《用户隐私保护指引》中声明蓝牙用途，请联系管理员到公众平台补充后重试' },
  { test: /location.*(denied|permission|off|disable|switch)|LOCATIONSWITCHOFF/i, text: '安卓扫描蓝牙需要开启手机定位并允许微信使用定位，请开启后重试' },
  { test: /system.*(permission|denied)|auth deny|auth denied|authorize no response/i, text: '手机系统未允许微信使用蓝牙，请在系统设置中允许后重试' },
  { test: /bluetooth.*(off|not available|disabled|not open)|adapter.*(off|unavailable)/i, text: '请打开手机蓝牙后重试' },
];

function bleError(e) {
  const code = e && e.errCode;
  const msg = String((e && (e.errMsg || e.message)) || '');
  for (let i = 0; i < ERR_RULES.length; i++) {
    if (ERR_RULES[i].test.test(msg)) return ERR_RULES[i].text;
  }
  if (code === 10001) return '请打开手机蓝牙后重试';
  if (code === 10000) return '蓝牙未初始化，请重试';
  if (code === 10002) return '未找到该蓝牙设备，请重新扫描';
  if (code === 10003) return '连接失败，请确认设备已通电且在附近';
  if (code === 10004 || code === 10005) return '设备服务不完整，请确认设备固件为 iothub 1.3 及以上';
  if (code === 10006) return '蓝牙连接已断开，请重新连接';
  if (code === 10007) return '设备特征不支持该操作';
  if (code === 10009) return '当前手机系统不支持低功耗蓝牙';
  if (code === 10012) return '连接超时，请确认设备已通电且在附近';
  if (code === 10013) return '找不到设备，请确认设备通电并在附近后重新扫描';
  const detail = msg.replace(/^[^:]*:fail:?\s*/i, '').trim();
  if (detail) return '蓝牙操作失败：' + detail.slice(0, 60);
  return '蓝牙操作失败' + (code ? '（错误码 ' + code + '）' : '') + '，请检查蓝牙权限和设备连接';
}

/**
 * 主动走一次微信隐私授权：用户还没同意《用户隐私保护指引》时弹官方授权框，
 * 同意后蓝牙接口才能用。低版本基础库没有这两个接口时直接跳过，由后续调用照常报错。
 */
function ensurePrivacy() {
  return new Promise((resolve, reject) => {
    if (typeof wx.getPrivacySetting !== 'function') {
      resolve();
      return;
    }
    wx.getPrivacySetting({
      success(res) {
        if (!res || !res.needAuthorization || typeof wx.requirePrivacyAuthorize !== 'function') {
          resolve();
          return;
        }
        wx.requirePrivacyAuthorize({
          success() {
            resolve();
          },
          fail(e) {
            reject(new Error(bleError(e)));
          },
        });
      },
      // 查询本身失败不挡路，交给真正的蓝牙调用报错
      fail() {
        resolve();
      },
    });
  });
}

function call(operation, args) {
  return new Promise((resolve, reject) => {
    const option = Object.assign({}, args || {}, {
      success: resolve,
      fail: (e) => reject(new Error(bleError(e))),
    });
    wx[operation](option);
  });
}

/** 字节流按 JSON 对象边界重组，中文字符可能跨多条通知 */
class Frames {
  constructor() {
    this.data = [];
    this.depth = 0;
    this.quoted = false;
    this.escaped = false;
  }

  reset() {
    this.data = [];
    this.depth = 0;
    this.quoted = false;
    this.escaped = false;
  }

  push(chunk, consume) {
    for (let i = 0; i < chunk.length; i++) {
      const b = chunk[i];
      if (!this.depth && b !== 123) continue;
      this.data.push(b);
      if (this.data.length > 65536) {
        this.reset();
        throw new Error('响应过长，请重新查询');
      }
      if (this.quoted) {
        if (this.escaped) this.escaped = false;
        else if (b === 92) this.escaped = true;
        else if (b === 34) this.quoted = false;
      } else if (b === 34) {
        this.quoted = true;
      } else if (b === 123) {
        this.depth++;
      } else if (b === 125 && --this.depth === 0) {
        const text = this.data
          .map((n) => '%' + ('0' + n.toString(16)).slice(-2))
          .join('');
        this.reset();
        consume(JSON.parse(decodeURIComponent(text)));
      }
    }
  }
}

class IotBle {
  constructor() {
    this.handle = '';
    this.info = null;
    this.epoch = 0;
    this.seq = 0;
    this.last = 0;
    this.token = '';
    this.expiry = 0;
    this.reader = new Frames();
    this.pending = null;
    this.dataWrite = false;
    this.dataNoResponse = false;
    this.dataNotifiable = false;
    this.dataSubscribed = false;
    this.dataTail = Promise.resolve();
    this.installed = false;
    this.scanning = false;
    this.scanSeq = 0;
    this.found = null;
    this.stopTask = Promise.resolve();
    this.noResponse = false;
    // 页面注入的回调：onState('connected'|'disconnected'|'expired') / onData(Uint8Array)
    this.onState = null;
    this.onData = null;
  }

  get connected() {
    return !!this.handle;
  }

  get authenticated() {
    return !!this.token && this.expiry > Date.now();
  }

  get expiresInMs() {
    return Math.max(0, this.expiry - Date.now());
  }

  get dataAvailable() {
    return !!this.handle && this.dataWrite && this.dataNotifiable;
  }

  get dataListening() {
    return this.dataSubscribed;
  }

  emitState(state) {
    if (typeof this.onState === 'function') this.onState(state);
  }

  async open() {
    await ensurePrivacy();
    await call('openBluetoothAdapter');
    // 蓝牙总开关未开时 openBluetoothAdapter 多数机型会直接 fail，个别机型走到这里才发现
    if (typeof wx.getBluetoothAdapterState === 'function') {
      const state = await call('getBluetoothAdapterState').catch(() => null);
      if (state && state.available === false) throw new Error('请打开手机蓝牙后重试');
    }
    if (this.installed) return;
    this.installed = true;
    wx.onBluetoothDeviceFound((event) => {
      if (!this.scanning || !this.found) return;
      const devices = (event && event.devices) || [];
      for (let i = 0; i < devices.length; i++) {
        const dev = devices[i];
        if (!dev.deviceId) continue;
        this.found({
          handle: dev.deviceId,
          hint: String(dev.deviceId).replace(/[^0-9A-Za-z]/g, '').slice(-6).toUpperCase(),
          name: dev.localName || dev.name || '附近的物联设备',
          rssi: typeof dev.RSSI === 'number' ? dev.RSSI : 0,
        });
      }
    });
    // 手机关蓝牙时可能只上报适配器不可用。reset 清空 handle，后续断链事件不再重复处理。
    if (wx.onBluetoothAdapterStateChange) {
      wx.onBluetoothAdapterStateChange((event) => {
        if (!event.available && this.handle) this.reset();
      });
    }
    wx.onBLEConnectionStateChange((event) => {
      if (event.deviceId === this.handle && !event.connected) this.reset();
    });
    wx.onBLECharacteristicValueChange((event) => {
      if (event.deviceId !== this.handle || upper(event.serviceId) !== SERVICE) return;
      const characteristic = upper(event.characteristicId);
      if (characteristic === DATA_TX) {
        if (this.dataSubscribed && typeof this.onData === 'function') {
          this.onData(new Uint8Array(event.value));
        }
        return;
      }
      if (characteristic !== TX || !this.pending) return;
      try {
        this.reader.push(new Uint8Array(event.value), (message) => {
          const p = this.pending;
          if (!p || p.id !== message.id) return;
          if (message.ok === true) {
            p.finish(undefined, message.data);
            return;
          }
          const code = message.error && message.error.code;
          if (code === 'unauthorized') {
            this.token = '';
            this.expiry = 0;
            this.emitState('expired');
            const invalid = message.error && message.error.message === 'invalid_credentials';
            p.finish(new Error(invalid ? '设备管理员账号或密码不正确' : '设备登录已失效，请重新登录'));
          } else if (code === 'rate_limited') {
            p.finish(new Error('操作过快，请稍后重试'));
          } else if (code === 'domain_not_supported') {
            p.finish(new Error('设备不支持此配置项，请确认固件版本'));
          } else {
            p.finish(new Error('设备拒绝请求 · ' + (code || '未知错误')));
          }
        });
      } catch (e) {
        if (this.pending) this.pending.finish(new Error('设备响应不完整，请重新查询'));
      }
    });
  }

  async scan(found) {
    const seq = ++this.scanSeq;
    await this.stopTask;
    if (seq !== this.scanSeq) return;
    await this.open();
    if (seq !== this.scanSeq) return;
    this.found = found;
    this.scanning = true;
    try {
      await call('startBluetoothDevicesDiscovery', {
        services: [SERVICE],
        allowDuplicatesKey: false,
      });
      if (seq !== this.scanSeq && !this.scanning) await this.stopScan();
    } catch (err) {
      if (seq === this.scanSeq) this.scanning = false;
      throw err;
    }
  }

  stopScan() {
    ++this.scanSeq;
    this.found = null;
    if (this.scanning) {
      this.scanning = false;
      this.stopTask = call('stopBluetoothDevicesDiscovery').then(
        () => {},
        () => {}
      );
    }
    return this.stopTask;
  }

  reset() {
    ++this.epoch;
    this.handle = '';
    this.info = null;
    this.token = '';
    this.expiry = 0;
    this.last = 0;
    this.dataWrite = false;
    this.dataNoResponse = false;
    this.dataNotifiable = false;
    this.dataSubscribed = false;
    this.dataTail = Promise.resolve();
    if (this.pending) this.pending.finish(new Error('蓝牙已断开，请重新连接'));
    this.reader.reset();
    this.emitState('disconnected');
  }

  async close() {
    const deviceId = this.handle;
    this.reset();
    if (deviceId) {
      await call('closeBLEConnection', { deviceId }).catch(() => {});
    }
  }

  guard(epoch) {
    if (epoch !== this.epoch || !this.handle) throw new Error('蓝牙会话已结束');
  }

  async connect(deviceId) {
    await this.stopScan();
    if (this.handle) await this.close();
    await this.open();
    await delay(300);
    const e = ++this.epoch;
    this.handle = deviceId;
    try {
      await call('createBLEConnection', { deviceId, timeout: 12000 });
      this.guard(e);
      const serviceResult = await call('getBLEDeviceServices', { deviceId });
      this.guard(e);
      const services = (serviceResult && serviceResult.services) || [];
      if (!services.some((s) => upper(s.uuid) === SERVICE)) throw new Error('该设备不是 iothub 物联设备');
      const param = { deviceId, serviceId: SERVICE };
      const charResult = await call('getBLEDeviceCharacteristics', param);
      this.guard(e);
      const characteristics = (charResult && charResult.characteristics) || [];
      const props = (key) => {
        const hit = characteristics.find((c) => upper(c.uuid) === key);
        return hit && hit.properties;
      };
      const rx = props(RX);
      const tx = props(TX);
      if (!((rx && (rx.write || rx.writeNoResponse)) && tx && (tx.notify || tx.indicate))) {
        throw new Error('设备命令通道不可用，请确认固件已开启近场控制');
      }
      this.noResponse = !rx.write && !!rx.writeNoResponse;
      const dataRx = props(DATA_RX);
      const dataTx = props(DATA_TX);
      this.dataWrite = !!(dataRx && (dataRx.write || dataRx.writeNoResponse));
      this.dataNoResponse = !(dataRx && dataRx.write) && !!(dataRx && dataRx.writeNoResponse);
      this.dataNotifiable = !!(dataTx && (dataTx.notify || dataTx.indicate));
      this.dataSubscribed = false;
      await call('notifyBLECharacteristicValueChange', Object.assign({}, param, { characteristicId: TX, state: true }));
      this.guard(e);
      await delay(150);
      this.guard(e);
      const info = await this.request('device.info', {}, false);
      if (e === this.epoch) {
        this.info = info || null;
        this.emitState('connected');
      }
      return info;
    } catch (err) {
      if (this.epoch === e) await this.close();
      throw err;
    }
  }

  async enableData() {
    if (!this.handle) throw new Error('请先连接蓝牙');
    if (!this.dataWrite || !this.dataNotifiable) throw new Error('设备不支持 BLE 数据通道');
    if (this.dataSubscribed) return;
    const e = this.epoch;
    await call('notifyBLECharacteristicValueChange', {
      deviceId: this.handle,
      serviceId: SERVICE,
      characteristicId: DATA_TX,
      state: true,
    });
    this.guard(e);
    this.dataSubscribed = true;
  }

  sendData(bytes) {
    if (!this.handle) return Promise.reject(new Error('蓝牙未连接'));
    if (!this.dataWrite) return Promise.reject(new Error('设备不支持 BLE 数据发送'));
    if (!bytes.length) return Promise.resolve(0);
    const e = this.epoch;
    const task = this.dataTail.then(async () => {
      for (let i = 0; i < bytes.length; i += 20) {
        this.guard(e);
        const chunk = bytes.slice(i, i + 20);
        const option = {
          deviceId: this.handle,
          serviceId: SERVICE,
          characteristicId: DATA_RX,
          value: chunk.buffer,
        };
        if (this.dataNoResponse) option.writeType = 'writeNoResponse';
        await call('writeBLECharacteristicValue', option);
        if (i + 20 < bytes.length) await delay(10);
      }
      this.guard(e);
      return bytes.length;
    });
    this.dataTail = task.then(
      () => undefined,
      () => undefined
    );
    return task;
  }

  async login(username, password) {
    const e = this.epoch;
    const data = await this.request('auth.login', { username, password }, false);
    this.guard(e);
    if (!data || !data.token || !(data.expires_in > 0)) throw new Error('设备登录响应无效');
    this.token = data.token;
    this.expiry = Date.now() + data.expires_in * 1000;
  }

  async request(cmd, args, auth, timeoutMs) {
    const e = this.epoch;
    const useAuth = auth !== false;
    const timeout = typeof timeoutMs === 'number' ? timeoutMs : cmd === 'network.scan' ? 30000 : 20000;
    await delay(Math.max(0, 210 - (Date.now() - this.last)));
    this.guard(e);
    if (this.pending) throw new Error('上一条操作尚未完成，请稍候');
    if (useAuth && !this.authenticated) throw new Error('请先登录设备');
    const id = 'eco-' + Date.now().toString(36) + '-' + ++this.seq;
    const payload = { version: '1.0', id, cmd, args: args || {} };
    if (useAuth) payload.token = this.token;
    const data = encode(JSON.stringify(payload) + '\n');
    if (data.length > 512) throw new Error('命令内容过长');
    this.reader.reset();
    let done = false;
    let sent = false;
    const result = new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        if (!this.pending || this.pending.id !== id) return;
        this.pending.finish(new Error('设备响应超时，请稍后重试'));
        if (!sent && this.epoch === e) void this.close();
      }, timeout);
      this.pending = {
        id,
        finish: (err, value) => {
          if (done) return;
          done = true;
          clearTimeout(timer);
          this.pending = null;
          if (err) reject(err);
          else resolve(value);
        },
      };
    });
    const write = async () => {
      for (let i = 0; i < data.length && !done; i += 20) {
        this.guard(e);
        this.last = Date.now();
        const option = {
          deviceId: this.handle,
          serviceId: SERVICE,
          characteristicId: RX,
          value: data.slice(i, i + 20).buffer,
        };
        if (this.noResponse) option.writeType = 'writeNoResponse';
        await call('writeBLECharacteristicValue', option);
        if (i + 20 < data.length && !done) await delay(20);
      }
      sent = true;
    };
    write().catch((err) => {
      if (!this.pending || this.pending.id !== id) return;
      this.pending.finish(err);
      // 写入中断可能在固件端留下半行。重新连接后才允许继续发送命令。
      if (this.epoch === e) void this.close();
    });
    const value = await result;
    this.guard(e);
    return value;
  }

  /** 复位整个会话：停止扫描、断开连接、清空页面回调（页面卸载时调用） */
  async release() {
    await this.stopScan();
    const deviceId = this.handle;
    this.onState = null;
    this.onData = null;
    this.reset();
    if (deviceId) {
      await call('closeBLEConnection', { deviceId }).catch(() => {});
    }
  }
}

// 小程序内同一时刻只有管理台称重仿真使用蓝牙，模块级单例即可。
const ble = new IotBle();
ble.IotBle = IotBle;
ble.encode = encode;

module.exports = ble;

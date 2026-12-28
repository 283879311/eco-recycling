/**
 * 管理台 · 称重仿真（仅管理角色可用）
 * ------------------------------------------------------------------
 * 通过手机蓝牙近场连接 iothub ESP32，把地磅仿真报文从 DATA 特征写入
 * 设备，由固件按 data_pipe 路由转发到 UART1（EMS 文本 / DS10 12 字节）。
 *
 * 链路：手机 BLE DATA 写(0002) → 设备 → UART1 → 地磅仪表
 *       UART1 回传 → 设备 → BLE DATA 通知(0003) → 页面「接收监视」
 *
 * 只做 BLE → UART1 近场仿真，不涉及 ThingsBoard / MQTT；MQTT 方式后续实施。
 * 页面隐藏或蓝牙断开时立即停止发送。
 */
const staff = require('../../../api/staff.js');
const { getToken } = require('../../../utils/request.js');
const { messageOf } = require('../../../utils/errors.js');
const ble = require('../../../utils/iot-ble.js');
const {
  TARGET_WEIGHT_MIN,
  TARGET_WEIGHT_MAX,
  SPEED_MIN,
  SPEED_MAX,
  INTERVALS,
  WEIGHT_STEPS,
  phaseLabels,
  encodeFrame,
  previewFrame,
  WeighSimulation,
} = require('../../../utils/weigh.js');

// 与 pages/index/index.js 同一口径：三个管理角色才允许进入管理台。
const MANAGER_ROLES = ['station_chief', 'station_admin', 'admin'];
const protocols = ['ems', 'ds10'];
const maxRows = 20;

function bytesHex(bytes) {
  return Array.from(bytes, (b) => b.toString(16).toUpperCase().padStart(2, '0')).join(' ');
}

function bytesText(bytes) {
  let out = '';
  for (let i = 0; i < bytes.length; i++) {
    const b = bytes[i];
    if (b === 13) out += '\\r';
    else if (b === 10) out += '\\n';
    else if (b === 2) out += '\\x02';
    else if (b === 3) out += '\\x03';
    else out += b >= 32 && b < 127 ? String.fromCharCode(b) : '.';
  }
  return out;
}

Page({
  data: {
    // 身份
    roleOk: false,
    checkingRole: true,
    // 设备连接
    linked: false,
    loggedIn: false,
    deviceName: '',
    deviceId: '',
    deviceSub: '',
    username: 'admin',
    password: '',
    scanning: false,
    list: [],
    // 数据链路
    dataReady: false,
    loaded: false,
    routeOk: false,
    loopback: false,
    mqttMirror: false,
    routeBits: '尚未读取',
    uartText: '',
    uartTx: 0,
    uartOk: false,
    // 仿真参数
    protocolLabels: ['EMS 文本', 'DS10 12 字节'],
    intervalLabels: ['0.2 秒', '0.5 秒', '1 秒'],
    stepLabels: ['2 kg', '5 kg', '10 kg', '20 kg'],
    target: '12000',
    speed: '6',
    protocolIndex: 1,
    intervalIndex: 2,
    stepIndex: 1,
    allowDecimal: false,
    intervalText: '1 秒',
    protocolText: 'DS10 12 字节',
    stepText: '5 kg',
    previewPreview: '-',
    previewHex: '-',
    // 运行控制
    busy: false,
    message: '',
    running: false,
    phase: 'idle',
    phaseText: '待机',
    weightText: '-',
    targetActive: '',
    sendCount: 0,
    lastPreview: '-',
    lastHex: '-',
    exitWaiting: false,
    finalStable: false,
    canRestart: false,
    // 接收监视
    rxRows: [],
  },

  // 非渲染状态（Page 实例属性）
  session: 0,
  roleVerified: false,
  rxSeq: 0,
  scanTimer: null,
  timer: null,
  sim: null,
  activeOptions: null,
  nextTickAt: 0,
  flight: null,

  onShow() {
    if (!getToken()) {
      wx.reLaunch({ url: '/pages/index/index' });
      return;
    }
    ble.onState = (state) => this.handleBleState(state);
    ble.onData = (bytes) => this.appendRx(bytes);
    if (this.roleVerified) {
      this.syncSession();
      return;
    }
    this.checkRole();
  },

  onHide() {
    this.leave();
  },

  onUnload() {
    this.leave();
    this.roleVerified = false;
    void ble.release();
  },

  leave() {
    this.session++;
    if (this.scanTimer) {
      clearTimeout(this.scanTimer);
      this.scanTimer = null;
    }
    if (this.data.scanning) {
      this.setData({ scanning: false });
      void ble.stopScan();
    }
    this.halt('');
  },

  /** 仅管理角色可进入；回收员直接送回工作台 */
  checkRole() {
    const epoch = this.session;
    staff.me().then(
      (me) => {
        if (epoch !== this.session) return;
        const roleKey = (me && me.roleKey) || '';
        if (MANAGER_ROLES.indexOf(roleKey) < 0) {
          wx.showToast({ icon: 'none', title: '仅管理员可使用称重仿真' });
          setTimeout(() => {
            wx.reLaunch({ url: '/pages/workbench/workbench' });
          }, 600);
          return;
        }
        this.roleVerified = true;
        this.setData({ roleOk: true, checkingRole: false });
        this.syncSession();
      },
      (err) => {
        if (epoch !== this.session) return;
        if (err && err.code === 401) {
          wx.reLaunch({ url: '/pages/index/index' });
          return;
        }
        this.setData({ checkingRole: false, message: messageOf(err) });
      }
    );
  },

  /** 从模块级 BLE 会话恢复页面状态（返回页面 / 切回前台时） */
  syncSession() {
    const linked = ble.connected;
    const loggedIn = linked && ble.authenticated;
    const patch = {
      linked,
      loggedIn,
      dataReady: linked && ble.dataAvailable,
      scanning: false,
    };
    const info = ble.info || {};
    if (linked && !this.data.deviceName && info.device_id) {
      patch.deviceName = info.device_id;
      patch.deviceId = info.device_id;
      patch.deviceSub = info.firmware ? '固件 ' + info.firmware : '';
    }
    this.setData(patch);
    if (linked && loggedIn) void this.refresh();
    if (!linked) this.setData({ loaded: false });
  },

  handleBleState(state) {
    if (state === 'connected') {
      this.syncSession();
      return;
    }
    if (state === 'expired') {
      this.halt('设备登录已失效，请重新登录');
      this.setData({ loggedIn: false, dataReady: false, loaded: false });
      return;
    }
    // disconnected
    this.halt(this.data.loggedIn || this.data.running ? '蓝牙已断开，已停止发送' : '');
    this.setData({
      linked: false,
      loggedIn: false,
      dataReady: false,
      loaded: false,
      scanning: false,
      password: '',
      deviceName: '',
      deviceId: '',
      deviceSub: '',
    });
  },

  onUsernameInput(e) {
    this.setData({ username: e.detail.value });
  },

  onPasswordInput(e) {
    this.setData({ password: e.detail.value });
  },

  // ---------- 扫描 / 连接 / 登录 ----------

  async scan() {
    if (this.data.scanning || this.data.busy || this.data.linked) return;
    const epoch = this.session;
    this.setData({ list: [], scanning: true, message: '' });
    try {
      await ble.scan((item) => {
        if (epoch !== this.session || !this.data.scanning) return;
        const rest = this.data.list.filter((d) => d.handle !== item.handle);
        this.setData({ list: [...rest, item].sort((a, b) => b.rssi - a.rssi) });
      });
      if (epoch !== this.session) return;
      this.scanTimer = setTimeout(() => {
        this.scanTimer = null;
        if (epoch !== this.session) return;
        void this.stopScan();
        if (!this.data.list.length) {
          this.setData({ message: '未发现设备。请确认设备已通电、未被其他手机连接；安卓手机还需开启系统定位并允许微信使用定位。' });
        }
      }, 8000);
    } catch (err) {
      if (epoch === this.session) {
        this.stopScan();
        this.setData({ message: messageOf(err) });
      }
    }
  },

  stopScan() {
    if (this.scanTimer) {
      clearTimeout(this.scanTimer);
      this.scanTimer = null;
    }
    if (this.data.scanning) this.setData({ scanning: false });
    return ble.stopScan().catch(() => {});
  },

  onStopScan() {
    void this.stopScan();
  },

  async selectDevice(e) {
    if (this.data.busy || this.data.linked) return;
    const id = e.currentTarget.dataset.id;
    const item = this.data.list.find((d) => d.handle === id);
    if (!item) return;
    const epoch = ++this.session;
    this.setData({ busy: true, message: '正在连接并读取设备身份…' });
    try {
      await this.stopScan();
      if (epoch !== this.session) return;
      const info = await ble.connect(item.handle);
      if (epoch !== this.session) {
        void ble.close();
        return;
      }
      if (!info || !info.device_id) throw new Error('设备身份信息不完整');
      this.setData({
        linked: true,
        loggedIn: false,
        dataReady: ble.dataAvailable,
        deviceName: item.name || info.device_id,
        deviceId: info.device_id,
        deviceSub: info.firmware ? '固件 ' + info.firmware : '',
        list: [],
        password: '',
        message: '',
      });
    } catch (err) {
      if (epoch === this.session) this.setData({ message: messageOf(err) });
    } finally {
      if (epoch === this.session) this.setData({ busy: false });
    }
  },

  async login() {
    if (this.data.busy || !this.data.linked) return;
    const username = String(this.data.username || '').trim();
    const password = String(this.data.password || '');
    if (!username || !password) {
      this.setData({ message: '请输入设备管理员账号和密码' });
      return;
    }
    const epoch = this.session;
    this.setData({ busy: true, message: '正在登录设备…' });
    try {
      await ble.login(username, password);
      if (epoch !== this.session) return;
      this.setData({ loggedIn: true, password: '', message: '' });
      await this.loadDevice();
    } catch (err) {
      if (epoch === this.session) this.setData({ message: messageOf(err), password: '' });
    } finally {
      if (epoch === this.session) this.setData({ busy: false });
    }
  },

  async disconnect() {
    if (this.data.busy || this.data.running) return;
    this.halt('');
    this.session++;
    try {
      await ble.close();
    } catch (e) {
      // 已断开时忽略关闭失败
    }
    this.setData({
      busy: false,
      linked: false,
      loggedIn: false,
      dataReady: false,
      loaded: false,
      scanning: false,
      list: [],
      deviceName: '',
      deviceId: '',
      deviceSub: '',
      password: '',
      message: '',
    });
  },

  // ---------- 数据链路 ----------

  routeState(dp) {
    const saved = Number(dp && dp.saved && dp.saved.data_route_ble) || 0;
    const effective = Number(dp && dp.effective && dp.effective.data_route_ble) || 0;
    const loopback = !!(dp && dp.loopback);
    const routeOk = !loopback && !!(effective & 1);
    const mqttMirror = !!(effective & 4);
    const bits =
      'BLE→UART1 ' +
      (routeOk ? '已启用' : '未启用') +
      ' · BLE→MQTT ' +
      (mqttMirror ? '开' : '关') +
      (loopback ? ' · 回环中' : '');
    return { routeOk, loopback, mqttMirror, routeBits: bits, savedBleMask: saved };
  },

  async readPipe() {
    const reply = await ble.request('config.get', { domains: ['datapipe'] }, true);
    const dp = reply && reply.datapipe;
    if (!dp) throw new Error('设备没有返回数据路由配置');
    return dp;
  },

  async loadDevice() {
    if (!this.data.linked || !ble.authenticated) return;
    const epoch = this.session;
    const dp = await this.readPipe();
    if (epoch !== this.session) return;
    const rt = await ble.request('uart.runtime', {}, true);
    if (epoch !== this.session) return;
    const state = this.routeState(dp);
    const active = rt && rt.active;
    const uartText = active ? `${active.baudrate} baud · ${active.frame || ''}` : '串口驱动未就绪';
    const uartOk = !!(active && rt.runtime_available !== false && rt.driver_installed !== false);
    this.setData({
      routeOk: state.routeOk,
      loopback: state.loopback,
      mqttMirror: state.mqttMirror,
      routeBits: state.routeBits,
      uartText,
      uartTx: Number(rt && rt.tx_sequence) || 0,
      uartOk,
      dataReady: ble.dataAvailable,
      loaded: true,
    });
  },

  async refresh() {
    if (this.data.busy || this.data.running || !this.data.loggedIn) return;
    const epoch = this.session;
    this.setData({ busy: true, message: '正在读取数据路由与串口状态…' });
    try {
      await this.loadDevice();
      if (epoch === this.session) this.setData({ message: '' });
    } catch (err) {
      if (epoch === this.session) this.setData({ message: messageOf(err) });
    } finally {
      if (epoch === this.session) this.setData({ busy: false });
    }
  },

  fixRoute() {
    if (this.data.busy || this.data.running || !this.data.loggedIn) return;
    wx.showModal({
      title: '开启 BLE→UART1',
      content: '将开启 BLE→UART1 并退出回环，保留其他方向不变。',
      confirmText: '确认开启',
      success: (res) => {
        if (res.confirm) void this.doFixRoute();
      },
    });
  },

  async doFixRoute() {
    const epoch = this.session;
    this.setData({ busy: true, message: '正在更新数据路由…' });
    try {
      let dp = await this.readPipe();
      if (epoch !== this.session) return;
      if (dp.loopback) {
        const reply = await ble.request('data.loopback', { enabled: false }, true, 10000);
        if (!reply || reply.loopback !== false) throw new Error('设备未确认退出回环');
        if (epoch !== this.session) return;
        dp = await this.readPipe();
        if (epoch !== this.session) return;
      }
      const saved = Number(dp && dp.saved && dp.saved.data_route_ble) || 0;
      const reply = await ble.request('config.set', { patch: { data_route_ble: (saved | 1) & 7 } }, true);
      if (epoch !== this.session) return;
      if (!reply || reply.saved !== true) throw new Error('设备未确认保存，请刷新重试');
      await this.loadDevice();
      if (epoch === this.session) this.setData({ message: 'BLE→UART1 已开启' });
    } catch (err) {
      if (epoch === this.session) this.setData({ message: messageOf(err) });
    } finally {
      if (epoch === this.session) this.setData({ busy: false });
    }
  },

  // ---------- 仿真参数 ----------

  edit(e) {
    const field = e.currentTarget.dataset.field;
    if (field !== 'target' && field !== 'speed') return;
    this.setData({ [field]: String(e.detail.value) });
    this.refreshPreview();
  },

  pickProtocol(e) {
    const index = Number(e.detail.value);
    this.setData({
      protocolIndex: index,
      protocolText: this.data.protocolLabels[index] || 'EMS 文本',
    });
    this.refreshPreview();
  },

  pickInterval(e) {
    const index = Number(e.detail.value);
    this.setData({
      intervalIndex: index,
      intervalText: this.data.intervalLabels[index] || '1 秒',
    });
  },

  pickStep(e) {
    const index = Number(e.detail.value);
    this.setData({ stepIndex: index, stepText: this.data.stepLabels[index] || '5 kg' });
    this.refreshPreview();
  },

  toggleDecimal(e) {
    this.setData({ allowDecimal: !!e.detail.value });
    this.refreshPreview();
  },

  options() {
    const raw = String(this.data.target).trim();
    if (!/^\d+$/.test(raw)) return null;
    const target = Number(raw);
    if (!Number.isInteger(target) || target < TARGET_WEIGHT_MIN || target > TARGET_WEIGHT_MAX) return null;
    const speed = Number(this.data.speed);
    if (!Number.isFinite(speed) || speed < SPEED_MIN || speed > SPEED_MAX) return null;
    return {
      protocol: protocols[Number(this.data.protocolIndex)] || 'ems',
      targetWeight: target,
      speedKmh: speed,
      intervalMs: INTERVALS[Number(this.data.intervalIndex)] || 1000,
      allowDecimal: !!this.data.allowDecimal,
      weightStepKg: WEIGHT_STEPS[Number(this.data.stepIndex)] || 5,
    };
  },

  refreshPreview() {
    const options = this.options();
    if (!options) {
      this.setData({ previewPreview: '-', previewHex: '-' });
      return;
    }
    try {
      const frame = previewFrame(options);
      this.setData({ previewPreview: frame.preview, previewHex: frame.hex });
    } catch (e) {
      this.setData({ previewPreview: '-', previewHex: '-' });
    }
  },

  // ---------- 运行控制 ----------

  sched() {
    if (!this.sim || !this.activeOptions) return;
    const wait = Math.max(0, this.nextTickAt - Date.now());
    this.timer = setTimeout(() => {
      this.timer = null;
      void this.tick();
    }, wait);
  },

  async tick() {
    const sim = this.sim;
    const options = this.activeOptions;
    if (!sim || !options || !this.data.running) return;
    const sample = sim.sample(Date.now());
    let frame;
    try {
      frame = encodeFrame(sample.phase, sample.weight, options);
    } catch (err) {
      this.halt('生成报文失败：' + messageOf(err));
      return;
    }
    this.setData({
      phase: sample.phase,
      phaseText: phaseLabels[sample.phase] || '',
      weightText: frame.weight + ' kg',
      exitWaiting: sample.exitWaiting,
      finalStable: sample.finalStable,
      canRestart: sample.finalStable,
    });
    const flight = ble.sendData(frame.bytes);
    this.flight = flight;
    try {
      await flight;
    } catch (err) {
      if (this.sim === sim && this.flight === flight) this.halt('发送失败：' + messageOf(err));
      return;
    } finally {
      if (this.flight === flight) this.flight = null;
    }
    if (this.sim !== sim) return;
    this.nextTickAt += options.intervalMs;
    if (this.nextTickAt < Date.now() - options.intervalMs) this.nextTickAt = Date.now() + options.intervalMs;
    this.setData({
      sendCount: this.data.sendCount + 1,
      lastPreview: frame.preview,
      lastHex: frame.hex,
    });
    this.sched();
  },

  async start() {
    if (this.data.busy) return;
    if (this.data.running && !this.data.canRestart) return;
    const options = this.options();
    if (!options) {
      this.setData({ message: '请输入 1000-100000 的整数目标重量，车速 1-15 km/h' });
      return;
    }
    if (!this.data.linked || !this.data.loggedIn || !ble.dataAvailable) {
      this.setData({ message: '请先连接并登录设备，且确认设备支持数据通道' });
      return;
    }
    const epoch = this.session;
    this.setData({ busy: true, message: '' });
    try {
      if (!this.data.running) {
        await ble.enableData();
        if (epoch !== this.session) return;
        const dp = await this.readPipe();
        if (epoch !== this.session) return;
        const state = this.routeState(dp);
        this.setData({
          routeOk: state.routeOk,
          loopback: state.loopback,
          mqttMirror: state.mqttMirror,
          routeBits: state.routeBits,
        });
        if (!state.routeOk) {
          this.setData({
            busy: false,
            message: state.loopback ? '设备处于回环状态，请先退出回环' : 'BLE→UART1 未启用，请先开启路由',
          });
          return;
        }
        const now = Date.now();
        this.sim = new WeighSimulation(options, now);
        this.activeOptions = options;
        this.nextTickAt = now;
        this.setData({
          running: true,
          busy: false,
          sendCount: 0,
          lastPreview: '-',
          lastHex: '-',
          targetActive: options.targetWeight + ' kg',
          phase: 'front_axle',
          phaseText: phaseLabels.front_axle,
          weightText: '0 kg',
          exitWaiting: false,
          finalStable: false,
          canRestart: false,
          message: '',
        });
        await this.tick();
        return;
      }
      // 已运行且已到最终稳定：再次上磅
      if (!this.sim) throw new Error('仿真会话已结束，请重新开始');
      const now = Date.now();
      this.sim.restart(now);
      this.activeOptions = options;
      this.nextTickAt = now;
      this.setData({
        busy: false,
        sendCount: 0,
        lastPreview: '-',
        lastHex: '-',
        targetActive: options.targetWeight + ' kg',
        phase: 'front_axle',
        phaseText: phaseLabels.front_axle,
        weightText: '0 kg',
        exitWaiting: false,
        finalStable: false,
        canRestart: false,
        message: '',
      });
      await this.tick();
    } catch (err) {
      if (epoch === this.session) this.setData({ busy: false, message: messageOf(err) });
      if (!this.sim) this.setData({ running: false });
    }
  },

  exitVehicle() {
    if (!this.sim || !this.data.running || !this.data.exitWaiting) return;
    if (this.sim.requestExit(Date.now())) {
      this.setData({ exitWaiting: false, message: '车辆驶出中…' });
    }
  },

  async refreshRuntime() {
    if (!this.data.linked || !this.data.loggedIn) return;
    const epoch = this.session;
    try {
      const rt = await ble.request('uart.runtime', {}, true);
      if (epoch !== this.session || !rt) return;
      const active = rt.active;
      const uartText = active ? `${active.baudrate} baud · ${active.frame || ''}` : '串口驱动未就绪';
      this.setData({
        uartText,
        uartTx: Number(rt.tx_sequence) || 0,
        uartOk: !!(active && rt.runtime_available !== false && rt.driver_installed !== false),
      });
    } catch (e) {
      // 刷新计数失败不打断页面
    }
  },

  stop() {
    if (!this.data.running && !this.sim) return;
    const flight = this.flight;
    const epoch = this.session;
    this.halt('已停止发送');
    if (flight) {
      flight.then(
        () => {
          if (epoch === this.session) void this.refreshRuntime();
        },
        () => {}
      );
    } else if (this.data.loggedIn) {
      void this.refreshRuntime();
    }
  },

  halt(message) {
    if (this.timer) {
      clearTimeout(this.timer);
      this.timer = null;
    }
    const wasActive =
      !!this.sim ||
      this.data.running ||
      this.data.busy ||
      this.data.phase !== 'idle' ||
      this.data.exitWaiting ||
      this.data.finalStable ||
      this.data.canRestart;
    this.sim = null;
    this.activeOptions = null;
    this.nextTickAt = 0;
    if (wasActive) {
      const patch = {
        running: false,
        busy: false,
        phase: 'idle',
        phaseText: '待机',
        weightText: '-',
        exitWaiting: false,
        finalStable: false,
        canRestart: false,
      };
      if (message) patch.message = message;
      this.setData(patch);
    } else if (message) {
      this.setData({ message });
    }
  },

  // ---------- 接收监视 ----------

  appendRx(bytes) {
    const time = new Date().toTimeString().slice(0, 8);
    const row = {
      id: ++this.rxSeq,
      time,
      text: bytesText(bytes),
      hex: bytesHex(bytes),
    };
    this.setData({ rxRows: [row, ...this.data.rxRows].slice(0, maxRows) });
  },

  clearRx() {
    this.setData({ rxRows: [] });
  },
});

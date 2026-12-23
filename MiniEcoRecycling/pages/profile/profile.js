/**
 * 个人中心：查看自身资料 + 补姓名 / 手机号 / 用户昵称
 * ------------------------------------------------------------------
 * 首次登录（?first=1）必填「姓名 + 手机号」：
 *   - 姓名是审核、选取员工、对账的正式字段。微信账号刚建出来只有 wx_+openid 和
 *     员工编号，管理员在后台认不出人，所以让本人在第一次登录时补一次；补完
 *     就归后台维护——再改会被服务端拒绝，不是只靠前端禁用输入框。
 *   - 手机号是联系方式，也是登录标识之一，必填且必须唯一。
 *   - 用户昵称纯展示，选填，不拦流程。
 *
 * 为什么昵称要让回收人员自己点一下：微信自 2022-10-25 起不再把昵称交给小程序
 * （getUserInfo / getUserProfile 统一返回匿名数据），唯一还能拿到真实昵称的
 * 入口是 input type="nickname" 的「使用微信昵称」建议项。这个建议项只在输入
 * 框上弹，普通 Modal 弹不出来，所以只能由页面上的输入框承接。
 *
 * 展示口径与后端 personNameExpr 一致：姓名 → 用户昵称 → 员工编号 → 未填姓名。
 */
const staff = require('../../api/staff.js');
const { messageOf } = require('../../utils/errors.js');
const { getToken, clearToken } = require('../../utils/request.js');

const AUDIT_TEXT = { 0: '待审核', 1: '已通过', 2: '已驳回' };
const AUDIT_TAG = { 0: 'tag-self', 1: 'tag-active', 2: 'tag-reject' };
const PHONE_RE = /^1[3-9]\d{9}$/;

Page({
  data: {
    loading: true,
    saving: false,

    /** 姓名（nick_name）。有值即锁定，只读 */
    realName: '',
    /** 姓名已登记 → 输入框禁用，服务端也会拒绝改动 */
    nameLocked: false,
    /** 手机号（phone） */
    phone: '',
    /** 用户昵称（wx_nick_name），选填 */
    wxNickName: '',
    /**
     * 框里的昵称服务端还没有：值来自「上次输入没保存」的本机草稿，或用户刚改过。
     * 标题旁据此标一个「未保存」，避免回收人员以为后台已经存了这个名字。
     */
    nickUnsaved: false,
    /** 三个字段任一有改动才允许保存，避免无意义请求 */
    dirty: false,
    /** 首次登录自动聚焦姓名：这一步的目标就是让人把姓名填上 */
    autoFocusName: false,

    /** first：必填态（?first=1），由登录页在资料不全时送进来 */
    first: false,

    staffNo: '',
    auditStatus: 1,
    auditRemark: '',
    auditText: '',
    auditTagClass: '',
    /** 后台此刻会显示的名字，给回收人员一个直观确认 */
    displayName: '',
    /** 当前账号是否已绑定微信（个人中心展示自助绑定入口） */
    wxBound: false,
    /** 正在绑定微信，防止重复点击 */
    bindingWx: false,
  },

  onLoad(options) {
    const first = !!(options && options.first === '1');
    this._first = first;
    if (!getToken()) {
      wx.reLaunch({ url: '/pages/index/index' });
      return;
    }
    this.setData({ first });
    this.loadProfile();
  },

  onReady() {
    // 自动聚焦不能在 onLoad 里给：那时首帧还没渲染，部分机型不会弹键盘。
    if (!this._first) return;
    setTimeout(() => this.setData({ autoFocusName: true }), 250);
  },

  onShow() {
    // 从别处返回时刷新一次：管理员可能刚在后台补了姓名或手机号
    if (!this.data.loading) this.loadProfile();
  },

  loadProfile() {
    this.setData({ loading: true });
    staff.me()
      .then((d) => {
        // request.js 对非 raw 请求直接 resolve body.data，这里拿到的就是资料本体
        const data = d || {};
        const auditStatus = typeof data.auditStatus === 'number' ? data.auditStatus : 1;
        // 服务端已保存的值，用来判断「有没有改动」和「要不要提交这一项」
        this._savedRealName = data.nickName || '';
        this._savedPhone = data.phone || '';
        this._savedNick = data.wxNickName || '';
        this._userId = data.userId || 0;
        // 昵称只有两个来源：服务端保存过的，或本机上「上次填了没点保存」的草稿。
        // 微信不会把昵称交给小程序，所以回收人员进页面时框里能看到的，只能是这两个之一——
        // 服务端为空就用草稿顶上，让「我的微信昵称」真的显示在框里，而不是只剩一行说明。
        const draft = this._savedNick ? '' : this.readNickDraft();
        const wxNickName = this._savedNick || draft;
        this.setData({
          loading: false,
          realName: this._savedRealName,
          nameLocked: !!this._savedRealName,
          phone: this._savedPhone,
          wxNickName,
          nickUnsaved: !!wxNickName.trim() && wxNickName.trim() !== this._savedNick,
          dirty: this.computeDirty(this._savedRealName, this._savedPhone, wxNickName),
          auditStatus,
          staffNo: data.staffNo || '',
          auditRemark: data.auditRemark || '',
          auditText: AUDIT_TEXT[auditStatus] || '',
          auditTagClass: AUDIT_TAG[auditStatus] || '',
          displayName: this.pickDisplayName(data),
          wxBound: !!data.wxBound,
        });
      })
      .catch((err) => {
        this.setData({ loading: false });
        wx.showToast({ title: messageOf(err, '资料加载失败'), icon: 'none' });
      });
  },

  /**
   * 后台展示名口径，与后端 personNameExpr 保持一致：
   * 姓名 → 用户昵称 → 员工编号 → 未填姓名。
   * 三处都必须同口径，否则回收人员会看到「我这里填了昵称，后台还是编号」。
   */
  pickDisplayName(d) {
    return d.nickName || d.wxNickName || d.staffNo || '未填姓名';
  },

  savedRealName() {
    return this._savedRealName || '';
  },

  savedPhone() {
    return this._savedPhone || '';
  },

  savedNick() {
    return this._savedNick || '';
  },

  /**
   * 自助绑定当前微信：管理账号 / 后台建号先用账号密码登录到这里，
   * 绑定后即可用微信一键登录本账号（不再误建待审核回收员影子号）。
   */
  bindWechat() {
    if (this.data.bindingWx) return;
    this.setData({ bindingWx: true });
    wx.login({
      success: (res) => {
        if (!res || !res.code) {
          this.setData({ bindingWx: false });
          wx.showToast({ icon: 'none', title: '微信授权失败，请重试' });
          return;
        }
        staff.bindMyWechat(res.code).then(
          (d) => {
            this.setData({ bindingWx: false, wxBound: !!(d && d.wxBound) });
            wx.showToast({ icon: 'success', title: '微信绑定成功' });
          },
          (err) => {
            this.setData({ bindingWx: false });
            wx.showToast({ icon: 'none', title: messageOf(err, '绑定失败') });
          }
        );
      },
      fail: () => {
        this.setData({ bindingWx: false });
        wx.showToast({ icon: 'none', title: '微信授权失败，请重试' });
      },
    });
  },

  /**
   * 昵称草稿的键按用户区分：同一台手机换账号登录时不会把上一个人的昵称顶出来。
   * 草稿只在本机、只用于「进页面就能看到自己上次填的名字」，不参与任何提交判断。
   */
  nickDraftKey() {
    return 'nickDraft:' + (this._userId || 0);
  },

  readNickDraft() {
    const v = wx.getStorageSync(this.nickDraftKey());
    return typeof v === 'string' ? v.trim() : '';
  },

  /** 空值直接删键，否则下次进页面会从空串又「恢复」出一格空内容 */
  writeNickDraft(value) {
    const v = String(value || '').trim();
    if (!v) {
      wx.removeStorageSync(this.nickDraftKey());
      return;
    }
    wx.setStorageSync(this.nickDraftKey(), v);
  },

  /** 三个字段里是否至少有一个与已保存值不同 */
  computeDirty(realName, phone, wxNickName) {
    return String(realName || '').trim() !== this.savedRealName()
      || String(phone || '').trim() !== this.savedPhone()
      || String(wxNickName || '').trim() !== this.savedNick();
  },

  onRealNameInput(e) {
    const realName = e.detail.value || '';
    this.setData({
      realName,
      dirty: this.computeDirty(realName, this.data.phone, this.data.wxNickName),
    });
  },

  onPhoneInput(e) {
    const phone = e.detail.value || '';
    this.setData({
      phone,
      dirty: this.computeDirty(this.data.realName, phone, this.data.wxNickName),
    });
  },

  onNickInput(e) {
    const wxNickName = e.detail.value || '';
    this.setData({
      wxNickName,
      nickUnsaved: !!wxNickName.trim() && wxNickName.trim() !== this.savedNick(),
      dirty: this.computeDirty(this.data.realName, this.data.phone, wxNickName),
    });
  },

  /**
   * 微信「使用微信昵称」是在失焦之后才把建议值塞进输入框的，
   * 这里按当前值再同步一次，保证保存按钮的可用状态跟得上。
   */
  onNickBlur() {
    const wxNickName = this.data.wxNickName || '';
    this.setData({
      nickUnsaved: !!wxNickName.trim() && wxNickName.trim() !== this.savedNick(),
      dirty: this.computeDirty(this.data.realName, this.data.phone, wxNickName),
    });
    // 空值也要走一次：writeNickDraft 内部会删键，避免清空后草稿还留着
    this.writeNickDraft(wxNickName);
  },

  /**
   * 切后台、被系统回收前把昵称落到本机：微信只在失焦后才把建议值塞进输入框，
   * 有些机型返回键直接退出、不触发 blur，靠这里兜住。不在 input 里逐字写：
   * 同步写缓存是同步 IO，打字时每键一次没必要。
   */
  onHide() {
    if (this.data.wxNickName) this.writeNickDraft(this.data.wxNickName);
  },

  save() {
    const realName = (this.data.realName || '').trim();
    const phone = (this.data.phone || '').trim();
    const wxNickName = (this.data.wxNickName || '').trim();

    // 服务端同样会校验，这里先拦一次只是不让回收人员白等一个往返
    if (!this.data.nameLocked && !realName) {
      wx.showToast({ title: '请填写姓名', icon: 'none' });
      return;
    }
    if (!phone) {
      wx.showToast({ title: '请填写手机号', icon: 'none' });
      return;
    }
    if (!PHONE_RE.test(phone)) {
      wx.showToast({ title: '手机号应为 1 开头的 11 位数字', icon: 'none' });
      return;
    }
    if (!this.data.dirty) return;

    // 只提交有变化的项。姓名已登记就不再提交——服务端会拒绝改动它，
    // 带上只会让「改个昵称」被误判成篡改姓名。
    const payload = {};
    if (!this.data.nameLocked && realName !== this.savedRealName()) payload.realName = realName;
    if (this._first || phone !== this.savedPhone()) payload.phone = phone;
    if (wxNickName !== this.savedNick()) payload.wxNickName = wxNickName;

    this.setData({ saving: true });
    staff.updateProfile(payload)
      .then((d) => {
        const data = d || {};
        this._savedRealName = data.nickName || '';
        this._savedPhone = data.phone || '';
        this._savedNick = data.wxNickName || '';
        // 昵称这一项真的提交过，草稿就完成了使命；没提交（比如只改了手机号）则保留，
        // 免得把「填了但这次没动」的名字丢了。
        if (Object.prototype.hasOwnProperty.call(payload, 'wxNickName')) {
          this.writeNickDraft('');
        }
        this.setData({
          saving: false,
          realName: this._savedRealName,
          nameLocked: !!this._savedRealName,
          phone: this._savedPhone,
          wxNickName: this._savedNick,
          nickUnsaved: false,
          displayName: this.pickDisplayName(data),
          dirty: false,
        });
        if (this._first) {
          wx.showToast({ title: '资料已保存', icon: 'success', duration: 900 });
          // 留一点时间让提示看得见，再接着走审核页或首页
          setTimeout(() => this.finishFirst(), 900);
          return;
        }
        wx.showToast({ title: '已保存', icon: 'success' });
      })
      .catch((err) => {
        this.setData({ saving: false });
        wx.showToast({ title: messageOf(err, '保存失败'), icon: 'none' });
      });
  },

  /** 补完资料后接回正常流程：已通过回首页，未通过去审核等待页 */
  finishFirst() {
    const status = typeof this.data.auditStatus === 'number' ? this.data.auditStatus : 1;
    if (status === 1) {
      wx.reLaunch({ url: '/pages/index/index' });
      return;
    }
    const remark = encodeURIComponent(this.data.auditRemark || '');
    wx.redirectTo({ url: '/pages/audit/audit?status=' + status + '&remark=' + remark });
  },

  goPrivacy() {
    wx.navigateTo({ url: '/pages/privacy/privacy' });
  },

  goHome() {
    const pages = getCurrentPages();
    if (pages.length > 1) {
      wx.navigateBack();
      return;
    }
    wx.reLaunch({ url: '/pages/index/index' });
  },

  doLogout() {
    wx.showModal({
      title: '退出登录',
      content: '退出后需要重新微信登录，确定吗？',
      success: (res) => {
        if (!res.confirm) return;
        staff.logout();
        clearToken();
        wx.reLaunch({ url: '/pages/index/index' });
      },
    });
  },
});

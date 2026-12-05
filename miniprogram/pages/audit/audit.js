/**
 * 账号审核状态页
 * ------------------------------------------------------------------
 * 微信一键登录后，首次登录由服务端直接建号（待审核），用户不填任何资料，
 * 所以这一页是新人唯一的落脚点，只有两种状态：
 *   0 待审核：只能等，提供「刷新状态」而不是让用户去撞业务接口拿 403；
 *   2 已驳回：展示管理员填的原因，让申请人知道要补什么。
 *
 * 页面上会显示员工编号（YG007）：注册时没收集姓名，申请人只能靠这个号
 * 告诉管理员「我是谁」，否则后台面对一条无名申请无法确认该通过哪一个。
 *
 * 这是待审核账号唯一能调通 /app/driver/me 的地方，其它业务接口都会被
 * RequireApproved 中间件拦掉，所以这一页必须能独立刷新。
 */
const driver = require('../../api/driver.js');
const { messageOf } = require('../../utils/errors.js');

const STATUS_TEXT = { 0: '审核中', 2: '审核未通过' };

Page({
  data: {
    status: 0,
    statusText: '审核中',
    remark: '',
    staffNo: '',
    checking: false,
  },

  onLoad(options) {
    const status = Number((options && options.status) || 0);
    const remark = decodeURIComponent((options && options.remark) || '');
    this.setData({
      status,
      statusText: STATUS_TEXT[status] || '审核中',
      remark,
    });
  },

  // 从别的页面返回时自动查一次：管理员刚通过的话不用手动点刷新
  onShow() {
    this.refresh();
  },

  refresh() {
    if (this.data.checking) return Promise.resolve();
    this.setData({ checking: true });
    return driver.me().then(
      (me) => {
        this.setData({ checking: false });
        if (!me) return;
        if (me.auditStatus === 1) {
          // 审核通过：整体重启回首页，避免用户从审核页返回到一堆空卡片
          wx.reLaunch({ url: '/pages/index/index' });
          return;
        }
        this.setData({
          status: me.auditStatus,
          statusText: STATUS_TEXT[me.auditStatus] || '审核中',
          remark: me.auditRemark || '',
          staffNo: me.staffNo || '',
        });
      },
      (err) => {
        this.setData({ checking: false });
        // token 失效（被停用或已删除）就回首页重登，不要卡在一个刷不动的页面
        if (err && err.code === 401) {
          wx.reLaunch({ url: '/pages/index/index' });
          return;
        }
        wx.showToast({ icon: 'none', title: messageOf(err) });
      }
    );
  },

  doLogout() {
    driver.logout();
    wx.reLaunch({ url: '/pages/index/index' });
  },
});

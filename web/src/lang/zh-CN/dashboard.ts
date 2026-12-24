/**
 * 后台首页业务看板文案。所有数值由 /api/v1/biz-stat/dashboard 实时统计，
 * 口径为回收单与回场结算记录，不含金额、积分、访问量等非业务指标。
 */
export default {
  metricHelp: '指标实时统计自回收单与回场结算记录',
  orders: {
    title: '回收单总数',
    today: '今日新增',
    week: '近 7 日新增'
  },
  netWeight: {
    title: '累计货物净重',
    today: '今日净重'
  },
  grossWeight: {
    title: '累计总毛重',
    settled: '已结算车次',
    avgNet: '平均净重'
  },
  active: {
    title: '在办回收单',
    pendingAudit: '待审核回收员'
  },
  tabs: {
    netWeight: '净重趋势',
    trips: '车次趋势'
  },
  charts: {
    netWeightTrend: '近 12 个月净重趋势 (kg)',
    tripsTrend: '近 12 个月车次趋势',
    staffRanking: '回收员净重排行'
  },
  emptyHint: '暂无回收数据，产生回场结算后指标与图表将自动更新。',
  panel: {
    newUsers: '新用户',
    messages: '消息',
    amount: '金额',
    volume: '销量'
  }
}

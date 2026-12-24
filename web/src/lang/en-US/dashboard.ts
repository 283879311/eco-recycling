/**
 * Business dashboard labels. Values come from GET /api/v1/biz-stat/dashboard:
 * recycling orders and weighbridge settlements only (no sales, visits or payments).
 */
export default {
  metricHelp: 'Computed live from recycling orders and yard settlement records',
  orders: {
    title: 'Total Recycling Orders',
    today: 'Today',
    week: 'Last 7 days'
  },
  netWeight: {
    title: 'Total Net Weight',
    today: 'Today'
  },
  grossWeight: {
    title: 'Total Gross Weight',
    settled: 'Settled Trips',
    avgNet: 'Avg. Net Weight'
  },
  active: {
    title: 'Active Orders',
    pendingAudit: 'Staff Pending Review'
  },
  tabs: {
    netWeight: 'Net Weight Trend',
    trips: 'Trip Trend'
  },
  charts: {
    netWeightTrend: 'Net Weight in Last 12 Months (kg)',
    tripsTrend: 'Trips in Last 12 Months',
    staffRanking: 'Top Staff by Net Weight'
  },
  emptyHint: 'No recycling data yet. Metrics and charts update once a trip is settled.',
  panel: {
    newUsers: 'New Users',
    messages: 'Messages',
    amount: 'Amount',
    volume: 'Sales Volume'
  }
}

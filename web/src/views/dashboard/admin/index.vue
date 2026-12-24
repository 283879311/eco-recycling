<template>
  <div class="dashboard-editor-container">
    <el-row :gutter="12">
      <el-col :sm="24" :xs="24" :md="6" :xl="6" :lg="6" :style="{ marginBottom: '12px' }">
        <chart-card :title="$t('dashboard.orders.title')" :total="overview.orderTotal" :loading="loading" color="#0f766e">
          <template #icon><i class="ri-file-list-3-line" /></template>
          <template #action>
            <el-tooltip class="item" effect="dark" :content="$t('dashboard.metricHelp')" placement="top-start">
              <i class="ri-error-warning-line" />
            </el-tooltip>
          </template>
          <template #footer>
            {{ $t('dashboard.orders.today') }} <span>{{ overview.todayOrders }}</span>
            &nbsp;·&nbsp;
            {{ $t('dashboard.orders.week') }} <span>{{ overview.weekOrders }}</span>
          </template>
        </chart-card>
      </el-col>

      <el-col :sm="24" :xs="24" :md="6" :xl="6" :lg="6" :style="{ marginBottom: '12px' }">
        <chart-card :title="$t('dashboard.netWeight.title')" :total="formatKg(overview.netWeightTotal)" :loading="loading" color="#52c41a">
          <template #icon><i class="ri-scales-3-line" /></template>
          <template #action>
            <el-tooltip class="item" effect="dark" :content="$t('dashboard.metricHelp')" placement="top-start">
              <i class="ri-error-warning-line" />
            </el-tooltip>
          </template>
          <template #footer>
            {{ $t('dashboard.netWeight.today') }} <span>{{ formatKg(overview.todayNetWeight) }}</span>
          </template>
        </chart-card>
      </el-col>

      <el-col :sm="24" :xs="24" :md="6" :xl="6" :lg="6" :style="{ marginBottom: '12px' }">
        <chart-card :title="$t('dashboard.grossWeight.title')" :total="formatKg(overview.grossWeightTotal)" :loading="loading" color="#fa8c16">
          <template #icon><i class="ri-truck-line" /></template>
          <template #action>
            <el-tooltip class="item" effect="dark" :content="$t('dashboard.metricHelp')" placement="top-start">
              <i class="ri-error-warning-line" />
            </el-tooltip>
          </template>
          <template #footer>
            {{ $t('dashboard.grossWeight.settled') }} <span>{{ overview.settledTrips }}</span>
            &nbsp;·&nbsp;
            {{ $t('dashboard.grossWeight.avgNet') }} <span>{{ formatKg(overview.avgNetWeight) }}</span>
          </template>
        </chart-card>
      </el-col>

      <el-col :sm="24" :xs="24" :md="6" :xl="6" :lg="6" :style="{ marginBottom: '12px' }">
        <chart-card :title="$t('dashboard.active.title')" :total="overview.activeOrders" :loading="loading" color="#722ed1">
          <template #icon><i class="ri-time-line" /></template>
          <template #action>
            <el-tooltip class="item" effect="dark" :content="$t('dashboard.metricHelp')" placement="top-start">
              <i class="ri-error-warning-line" />
            </el-tooltip>
          </template>
          <template #footer>
            {{ $t('dashboard.active.pendingAudit') }} <span>{{ overview.pendingAuditStaff }}</span>
          </template>
        </chart-card>
      </el-col>
    </el-row>

    <div v-if="!loading && overview.orderTotal === 0" class="empty-hint">
      {{ $t('dashboard.emptyHint') }}
    </div>

    <el-card :bordered="false" :body-style="{ padding: '0' }">
      <div class="salesCard">
        <el-tabs>
          <el-tab-pane :label="$t('dashboard.tabs.netWeight')">
            <el-row>
              <el-col :xl="16" :lg="12" :md="12" :sm="24" :xs="24">
                <bar :list="barData" :title="$t('dashboard.charts.netWeightTrend')" />
              </el-col>
              <el-col :xl="8" :lg="12" :md="12" :sm="24" :xs="24">
                <rank-list :title="$t('dashboard.charts.staffRanking')" :list="rankList" />
              </el-col>
            </el-row>
          </el-tab-pane>
          <el-tab-pane :label="$t('dashboard.tabs.trips')">
            <el-row>
              <el-col :xl="16" :lg="12" :md="12" :sm="24" :xs="24">
                <bar :list="barTripsData" :title="$t('dashboard.charts.tripsTrend')" />
              </el-col>
              <el-col :xl="8" :lg="12" :md="12" :sm="24" :xs="24">
                <rank-list :title="$t('dashboard.charts.staffRanking')" :list="rankList" />
              </el-col>
            </el-row>
          </el-tab-pane>
        </el-tabs>
      </div>
    </el-card>
  </div>
</template>

<script>
import ChartCard from '@/components/ChartCard'
import RankList from '@/components/RankList/index'
import Bar from '@/components/Bar.vue'
import { getBizDashboard } from '@/api/bizOrder'

const emptyOverview = () => ({
  orderTotal: 0,
  todayOrders: 0,
  weekOrders: 0,
  netWeightTotal: 0,
  todayNetWeight: 0,
  grossWeightTotal: 0,
  settledTrips: 0,
  avgNetWeight: 0,
  activeOrders: 0,
  pendingAuditStaff: 0,
  monthlyTrend: [],
  ranking: []
})

export default {
  name: 'DashboardAdmin',
  components: { ChartCard, RankList, Bar },
  data() {
    return { loading: false, overview: emptyOverview() }
  },
  computed: {
    barData() {
      return this.overview.monthlyTrend.map(i => ({ x: i.month, y: Number(i.netWeight) || 0 }))
    },
    barTripsData() {
      return this.overview.monthlyTrend.map(i => ({ x: i.month, y: Number(i.trips) || 0 }))
    },
    rankList() {
      return this.overview.ranking.map(i => ({ name: i.name, total: this.formatKg(i.netWeight) }))
    }
  },
  mounted() {
    this.load()
  },
  methods: {
    formatKg(value) {
      const n = Number(value)
      if (!Number.isFinite(n)) return '0 kg'
      return n.toLocaleString(undefined, { maximumFractionDigits: 2 }) + ' kg'
    },
    async load() {
      this.loading = true
      try {
        const res = await getBizDashboard()
        const data = (res && res.data) || {}
        this.overview = {
          ...emptyOverview(),
          ...data,
          monthlyTrend: Array.isArray(data.monthlyTrend) ? data.monthlyTrend : [],
          ranking: Array.isArray(data.ranking) ? data.ranking : []
        }
      } catch (e) {
        this.overview = emptyOverview()
      } finally {
        this.loading = false
      }
    }
  }
}
</script>

<style lang="scss" scoped>
.dashboard-editor-container {
  padding: 12px;
  background-color: var(--ga-bg-body);
  position: relative;
}

.empty-hint {
  margin-bottom: 12px;
  padding: 10px 16px;
  border-radius: 8px;
  background-color: var(--ga-bg-hover);
  color: var(--ga-text-2);
  font-size: 13px;
}

:deep(.el-tabs__item) {
  padding-left: 16px !important;
  height: 50px;
  line-height: 50px;
}

@media (max-width: 1024px) {
  .chart-wrapper {
    padding: 8px;
  }
}
</style>

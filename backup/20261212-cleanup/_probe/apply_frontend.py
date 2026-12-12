from pathlib import Path
import sys

BASE = Path('/home/hp/go-admin/web/src')

def patch(rel, old, new, label):
    p = BASE / rel
    s = p.read_text(encoding='utf-8')
    n = s.count(old)
    if n != 1:
        print('FAIL %s: occurrences=%d' % (label, n))
        sys.exit(1)
    p.write_text(s.replace(old, new, 1), encoding='utf-8')
    print('OK ' + label)

# ---- api/bizOrder.ts ----
patch('api/bizOrder.ts',
'''/** 录单表单（对应 Go dto.CreateOrderReq） */
export interface BizOrderForm {
  driverId?: number
''',
'''/** 录单/编辑表单（对应 Go dto.CreateOrderReq / dto.UpdateOrderReq） */
export interface BizOrderForm {
  id?: number
  driverId?: number
''', 'api: form id')

api_anchor = r'''// 手动改状态：四个状态（10/20/30/90）自由互改
export function updateOrderStatus(id: number, status: number) {
  return request<ApiResponse<null>>({
    url: `/api/v1/biz-order/${id}/status`,
    method: 'put',
    data: { status }
  })
}
'''
api_new = api_anchor + r'''
/** 编辑回收单：详情取回溯接口的 order，提交走 PUT /:id */
export function getBizOrder(id: Id) {
  return request<ApiResponse<BizTraceResp>>({
    url: `/api/v1/biz-order/${id}`,
    method: 'get'
  })
}

export function updateBizOrder(id: number, data: BizOrderForm) {
  return request<ApiResponse<null>>({
    url: `/api/v1/biz-order/${id}`,
    method: 'put',
    data
  })
}

/** 硬删除：仅全局管理员可用，ids 逗号分隔走 query */
export function delBizOrder(ids: Id[]) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-order',
    method: 'delete',
    params: { ids: ids.join(',') }
  })
}
'''
patch('api/bizOrder.ts', api_anchor, api_new, 'api: get/update/del')

# ---- views/biz/order/form.vue ----
patch('views/biz/order/form.vue',
'''        <el-radio :value="10">{{ $t('biz.order.createStatusPending') }}</el-radio>
''',
'''        <el-radio :value="10">{{ $t('biz.order.createStatusPending') }}</el-radio>
        <el-radio v-if="form.isEdit" :value="20">{{ $t('biz.order.statusActive') }}</el-radio>
''', 'form: edit status option')

patch('views/biz/order/form.vue',
'''import { computed, ref, watch } from 'vue'
''',
'''import { computed, nextTick, ref, watch } from 'vue'
''', 'form: nextTick import')

patch('views/biz/order/form.vue',
'''import { addBizOrder, listDriverOptions, uploadOrderImage } from '@/api/bizOrder'
''',
'''import { addBizOrder, getBizOrder, listDriverOptions, updateBizOrder, uploadOrderImage } from '@/api/bizOrder'
''', 'form: api imports')

patch('views/biz/order/form.vue',
'''import type { GoodsCategoryNode } from '@/api/bizCategory'
''',
'''import type { GoodsCategoryNode } from '@/api/bizCategory'
import type { ApiResponse } from '@/types/api'
''', 'form: response type import')

patch('views/biz/order/form.vue',
'''const goodsIds = ref<number[]>([])
''',
'''const goodsIds = ref<number[]>([])
// 编辑回填期间禁止把 goodsIds 反写回 goodsDesc，否则未匹配到分类树的文本会丢失。
let hydrating = false
''', 'form: hydrating flag')

patch('views/biz/order/form.vue',
'''watch(goodsIds, (ids) => {
  form.model.goodsDesc = (ids || [])
''',
'''watch(goodsIds, (ids) => {
  if (hydrating) return
  form.model.goodsDesc = (ids || [])
''', 'form: guard goods watch')

form_anchor = r'''const form = useForm<BizOrderForm, number>({
  defaultModel: () => ({
    driverId: undefined,
    source: undefined,
    status: 10,
    planAddress: undefined,
    planLng: undefined,
    planLat: undefined,
    appointTime: undefined,
    goodsDesc: undefined,
    remark: undefined,
    totalWeight: undefined
  }),
  rules,
  api: { add: addBizOrder },
  title: { create: computed(() => t('biz.order.createTitle')) },
  onSuccess: () => emit('success')
})
'''
form_new = form_anchor + r'''
// 详情里的 order 是完整模型；只挑表单可编辑字段回填，图片从 JSON 数组还原成上传项。
const toForm = (o: Record<string, unknown>): BizOrderForm => {
  let imgs: string[] = []
  if (typeof o.images === 'string' && o.images) {
    try {
      const arr = JSON.parse(o.images)
      if (Array.isArray(arr)) imgs = arr.filter((u): u is string => typeof u === 'string')
    } catch {
      imgs = []
    }
  }
  return {
    id: typeof o.id === 'number' ? o.id : undefined,
    driverId: typeof o.driverId === 'number' ? o.driverId : undefined,
    source: typeof o.source === 'number' ? o.source : undefined,
    status: typeof o.status === 'number' ? o.status : 10,
    planAddress: typeof o.planAddress === 'string' ? o.planAddress : undefined,
    planLng: typeof o.planLng === 'number' ? o.planLng : undefined,
    planLat: typeof o.planLat === 'number' ? o.planLat : undefined,
    appointTime: typeof o.appointTime === 'string' ? o.appointTime : undefined,
    goodsDesc: typeof o.goodsDesc === 'string' ? o.goodsDesc : undefined,
    remark: typeof o.remark === 'string' ? o.remark : undefined,
    images: imgs,
    totalWeight: typeof o.totalWeight === 'number' ? o.totalWeight : undefined
  }
}

// 货物描述是「、」连接的名称，按当前分类树反查成节点 id 才能回填多选。
const findGoodsIds = (desc?: string): number[] => {
  const ids: number[] = []
  for (const name of (desc || '').split('、').filter(Boolean)) {
    let found: number | undefined
    const walk = (nodes: GoodsCategoryNode[]) => {
      for (const n of nodes || []) {
        if (n.name === name && n.id !== undefined) {
          found = n.id
          return
        }
        if (n.children?.length) walk(n.children)
        if (found !== undefined) return
      }
    }
    walk(categoryTree.value)
    if (found !== undefined) ids.push(found)
  }
  return ids
}

const openEdit = async(row: BizOrderItem) => {
  if (row.id === undefined) return
  hydrating = true
  await form.openEdit(row.id)
  imageFileList.value = (form.model.images || []).map((url) => ({
    name: url.split('/').pop() || 'photo',
    url
  })) as UploadFile[]
  await nextTick()
  goodsIds.value = findGoodsIds(form.model.goodsDesc)
  await nextTick()
  hydrating = false
}
'''
patch('views/biz/order/form.vue', form_anchor, form_new, 'form: edit helpers')

patch('views/biz/order/form.vue',
'''  api: { add: addBizOrder },
  title: { create: computed(() => t('biz.order.createTitle')) },
''',
'''  idKey: 'id',
  api: {
    get: async(id: number) => {
      const res = await getBizOrder(id)
      return { data: toForm((res.data?.order || {}) as Record<string, unknown>) } as unknown as ApiResponse<BizOrderForm>
    },
    add: addBizOrder,
    update: (model: BizOrderForm) => updateBizOrder(model.id as number, model)
  },
  title: {
    create: computed(() => t('biz.order.createTitle')),
    edit: computed(() => t('biz.order.editTitle'))
  },
''', 'form: useForm edit wiring')

expose_anchor = r'''defineExpose({
  open: () => {
'''
expose_new = r'''defineExpose({
  openEdit,
  open: () => {
'''
patch('views/biz/order/form.vue', expose_anchor, expose_new, 'form: expose openEdit')

# form.vue needs BizOrderItem type
patch('views/biz/order/form.vue',
'''import type { BizOrderForm, DriverOption } from '@/api/bizOrder'
''',
'''import type { BizOrderForm, BizOrderItem, DriverOption } from '@/api/bizOrder'
''', 'form: row type import')

# ---- views/biz/order/index.vue ----
patch('views/biz/order/index.vue',
'''    <ProTable :table="table" row-key="id" :search-expanded="true">
''',
'''    <ProTable ref="tableRef" :table="table" selection row-key="id" :search-expanded="true" :actions-width="160">
''', 'index: selection')

toolbar_anchor = r'''      <template #toolbar>
        <el-button v-permisaction="['admin:bizOrder:add']" type="primary" @click="formRef?.open()">
          {{ $t('common.add') }}
        </el-button>
      </template>
'''
toolbar_new = r'''      <template #toolbar>
        <el-button v-permisaction="['admin:bizOrder:add']" type="primary" @click="formRef?.open()">
          {{ $t('common.add') }}
        </el-button>
        <el-button @click="selectAll">{{ $t('biz.order.selectAll') }}</el-button>
        <el-button @click="selectNone">{{ $t('biz.order.selectNone') }}</el-button>
        <el-button
          v-permission="['admin']"
          type="danger"
          plain
          :disabled="table.multiple"
          :loading="removing"
          @click="remove(table.selectedIds)"
        >
          {{ $t('common.delete') }}
        </el-button>
      </template>
'''
patch('views/biz/order/index.vue', toolbar_anchor, toolbar_new, 'index: toolbar buttons')

actions_anchor = r'''      <template #actions="{ row }">
        <el-button v-permisaction="['admin:bizOrder:query']" link type="primary" @click="openTrace(row)">
          {{ $t('biz.order.viewDetail') }}
        </el-button>
        <el-button v-permisaction="['admin:bizOrder:add']" link type="primary" @click="supplyRef?.open(row)">
          {{ $t('biz.order.supply') }}
        </el-button>
      </template>
'''
actions_new = r'''      <template #actions="{ row }">
        <el-button v-permisaction="['admin:bizOrder:query']" link type="primary" @click="openTrace(row)">
          {{ $t('biz.order.viewDetail') }}
        </el-button>
        <el-button v-permisaction="['admin:bizOrder:add']" link type="primary" @click="formRef?.openEdit(row)">
          {{ $t('common.edit') }}
        </el-button>
        <el-dropdown trigger="click" @command="(cmd: string) => onRowCommand(cmd, row)">
          <el-button link type="primary">{{ $t('common.actions') }}</el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="supply">{{ $t('biz.order.supply') }}</el-dropdown-item>
              <el-dropdown-item v-permission="['admin']" command="delete" divided>{{ $t('common.delete') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </template>
'''
patch('views/biz/order/index.vue', actions_anchor, actions_new, 'index: row actions')

patch('views/biz/order/index.vue',
'''import { useTable } from '@/composables'
''',
'''import { useRemove, useTable } from '@/composables'
''', 'index: useRemove import')

patch('views/biz/order/index.vue',
'''import { listBizOrder, updateOrderStatus } from '@/api/bizOrder'
''',
'''import { delBizOrder, listBizOrder, updateOrderStatus } from '@/api/bizOrder'
''', 'index: del api import')

patch('views/biz/order/index.vue',
'''const formRef = ref<{ open: () => void }>()
''',
'''const formRef = ref<{ open: () => void, openEdit: (row: BizOrderItem) => Promise<void> }>()

// 全选/全不选只作用于当前页：ProTable 暴露 toggleRowSelection，逐行切换即可。
const tableRef = ref<{ toggleRowSelection: (row: BizOrderItem, selected?: boolean) => void }>()
const selectAll = () => { table.rows.forEach((row) => tableRef.value?.toggleRowSelection(row, true)) }
const selectNone = () => { table.rows.forEach((row) => tableRef.value?.toggleRowSelection(row, false)) }

const { remove, removing } = useRemove({
  api: (ids) => delBizOrder(ids),
  onSuccess: () => table.getList()
})

const onRowCommand = (cmd: string, row: BizOrderItem) => {
  if (cmd === 'supply') supplyRef?.open(row)
  if (cmd === 'delete') void remove(row.id)
}
''', 'index: selection/delete logic')

# ---- language packs ----
patch('lang/zh-CN/biz.ts',
'''    createTitle: '后台录单',
''',
'''    editTitle: '编辑回收单',
    selectAll: '全选',
    selectNone: '全不选',
    createTitle: '后台录单',
''', 'i18n zh')

patch('lang/en-US/biz.ts',
'''    createTitle: 'Create order',
''',
'''    editTitle: 'Edit recycle order',
    selectAll: 'Select all',
    selectNone: 'Select none',
    createTitle: 'Create order',
''', 'i18n en')

print('FRONTEND PATCH DONE')

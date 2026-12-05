<template>
  <ProTable
    :table="table"
    :paginated="false"
    :card="false"
    row-key="id"
    default-expand-all
    :tree-props="{ children: 'children' }"
    :actions-width="132"
    :row-class-name="rowClassName"
    :indent="56"
  >
    <!--
      搜索项按重要性排序：折叠时保留的是前面几个。
      分类名最常用，服务类型、计算方式、状态在后。
    -->
    <template #search>
      <el-form-item :label="$t('biz.category.name')">
        <el-input
          v-model="table.query.name"
          :placeholder="$t('biz.category.namePlaceholder')"
          clearable
        />
      </el-form-item>
      <el-form-item :label="$t('biz.category.serviceType')">
        <el-select
          v-model="table.query.serviceTypeId"
          :placeholder="$t('biz.category.serviceTypePlaceholder')"
          clearable
        >
          <el-option
            v-for="item in serviceTypes"
            :key="item.id"
            :label="item.name"
            :value="item.id"
          />
        </el-select>
      </el-form-item>
      <el-form-item :label="$t('biz.category.calcType')">
        <el-select
          v-model="table.query.type"
          :placeholder="$t('biz.category.calcTypePlaceholder')"
          clearable
        >
          <el-option :label="$t('biz.category.calcPointsPerKg')" :value="1" />
          <el-option :label="$t('biz.category.calcPointsPerTime')" :value="2" />
          <el-option :label="$t('biz.category.calcMoneyPerKg')" :value="3" />
          <el-option :label="$t('biz.category.calcMoneyPerTime')" :value="4" />
        </el-select>
      </el-form-item>
      <el-form-item :label="$t('biz.category.status')">
        <el-select
          v-model="table.query.status"
          :placeholder="$t('biz.category.statusPlaceholder')"
          clearable
        >
          <el-option :label="$t('biz.category.statusEnabled')" :value="1" />
          <el-option :label="$t('biz.category.statusDisabled')" :value="0" />
        </el-select>
      </el-form-item>
    </template>

    <template #toolbar>
      <el-button v-permisaction="['admin:bizGoodsCategory:add']" type="primary" @click="openCreate()">
        {{ $t('common.add') }}
      </el-button>
      <!-- 依赖选中才可用，所以用 plain：禁用填充按钮看起来像渲染坏了 -->
      <el-button
        v-permisaction="['admin:bizGoodsCategory:remove']"
        type="danger"
        plain
        :disabled="table.multiple"
        @click="remove(table.selectedIds)"
      >
        {{ $t('common.delete') }}
      </el-button>
      <el-button @click="openServiceTypes">
        {{ $t('biz.category.serviceTypeManage') }}
      </el-button>
    </template>

    <el-table-column :label="$t('biz.category.name')" prop="name" min-width="150" show-overflow-tooltip>
      <template #default="{ row }">
        <span class="cat-name" :class="{ 'cat-name--lv1': (row.lev ?? 1) <= 1 }">
          <el-icon v-if="(row.lev ?? 1) <= 1" class="cat-name__icon"><Folder /></el-icon>
          {{ row.name }}
        </span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.category.id')" prop="id" width="70" />
    <el-table-column :label="$t('biz.category.serviceType')" prop="serviceTypeName" min-width="100">
      <template #default="{ row }">
        <span>{{ row.serviceTypeName || $t('biz.category.serviceTypeUnset') }}</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.category.calcType')" prop="type" min-width="100">
      <template #default="{ row }">
        <el-tag :type="calcTag(row.type)" effect="plain">{{ calcLabel(row.type) }}</el-tag>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.category.jifen')" prop="jifen" min-width="80" align="right" />
    <el-table-column :label="$t('biz.category.price')" prop="price" min-width="90" align="right" />
    <el-table-column :label="$t('biz.category.isModify')" prop="isModify" min-width="100">
      <template #default="{ row }">
        <el-tag :type="row.isModify === 1 ? 'success' : 'info'" effect="plain">
          {{ row.isModify === 1 ? $t('biz.category.allowModify') : $t('biz.category.denyModify') }}
        </el-tag>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.category.status')" prop="status" width="90">
      <template #default="{ row }">
        <el-switch
          :model-value="row.status === 1"
          @change="(value: string | number | boolean) => onToggleStatus(row, value)"
        />
      </template>
    </el-table-column>

    <template #actions="{ row }">
      <el-button
        v-permisaction="['admin:bizGoodsCategory:add']"
        link
        type="primary"
        @click="openEdit(row)"
      >
        {{ $t('common.edit') }}
      </el-button>
      <!--
        三个按钮会让固定的操作列变成全表最宽的一列，而它又是固定的，
        于是它盖住相邻列而不是滚过去。第二个直接按钮之外的动作进菜单。
      -->
      <el-button
        v-permisaction="['admin:bizGoodsCategory:add']"
        link
        type="primary"
        :disabled="(row.lev ?? 1) >= MAX_LEV"
        @click="openCreate({ pid: row.id })"
      >
        {{ $t('biz.category.addChild') }}
      </el-button>
      <el-dropdown trigger="click" @command="(command: string) => onCommand(command, row)">
        <el-button link type="primary" class="row-icon-action" :title="$t('biz.category.moreActions')">
          <el-icon><MoreFilled /></el-icon>
        </el-button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item command="delete" divided>{{ $t('common.delete') }}</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </template>
  </ProTable>

  <!-- 分类编辑 -->
  <el-dialog
    v-model="form.visible"
    :title="form.title"
    width="720px"
    :close-on-click-modal="false"
    @closed="form.reset"
  >
    <el-form
      :ref="form.bindFormRef"
      v-loading="form.loading"
      :model="form.model"
      :rules="form.rules"
      label-width="96px"
    >
      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.category.name')" prop="name">
            <el-input v-model="form.model.name" :placeholder="$t('biz.category.namePlaceholder')" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.category.parent')" prop="pid">
            <el-tree-select
              v-model="form.model.pid"
              :data="parent.options"
              :props="{ label: 'name', children: 'children', disabled: 'disabled' }"
              node-key="id"
              :placeholder="$t('biz.category.parentPlaceholder')"
              check-strictly
              :render-after-expand="false"
              style="width: 100%"
            />
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.category.serviceType')" prop="serviceTypeId">
            <el-select
              v-model="form.model.serviceTypeId"
              :placeholder="$t('biz.category.serviceTypePlaceholder')"
              clearable
            >
              <el-option
                v-for="item in serviceTypes"
                :key="item.id"
                :label="item.name"
                :value="item.id"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.category.calcType')" prop="type">
            <el-select v-model="form.model.type" :placeholder="$t('biz.category.calcTypePlaceholder')">
              <el-option :label="$t('biz.category.calcPointsPerKg')" :value="1" />
              <el-option :label="$t('biz.category.calcPointsPerTime')" :value="2" />
              <el-option :label="$t('biz.category.calcMoneyPerKg')" :value="3" />
              <el-option :label="$t('biz.category.calcMoneyPerTime')" :value="4" />
            </el-select>
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.category.jifen')" prop="jifen">
            <el-input-number v-model="form.model.jifen" :min="0" :precision="2" controls-position="right" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.category.price')" prop="price">
            <el-input-number v-model="form.model.price" :min="0" :precision="2" controls-position="right" />
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.category.isModify')" prop="isModify">
            <el-radio-group v-model="form.model.isModify">
              <el-radio :value="1">{{ $t('biz.category.allowModify') }}</el-radio>
              <el-radio :value="2">{{ $t('biz.category.denyModify') }}</el-radio>
            </el-radio-group>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.category.sort')" prop="sort">
            <el-input-number v-model="form.model.sort" :min="0" :precision="0" controls-position="right" />
          </el-form-item>
        </el-col>
      </el-row>

      <el-form-item :label="$t('biz.category.status')" prop="status">
        <el-radio-group v-model="form.model.status">
          <el-radio :value="1">{{ $t('biz.category.statusEnabled') }}</el-radio>
          <el-radio :value="0">{{ $t('biz.category.statusDisabled') }}</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item :label="$t('biz.category.image')" prop="image">
        <el-input v-model="form.model.image" :placeholder="$t('biz.category.imagePlaceholder')" />
      </el-form-item>

      <el-form-item :label="$t('biz.category.remark')" prop="remark">
        <el-input v-model="form.model.remark" type="textarea" :rows="2" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="form.close">{{ $t('common.dialogCancel') }}</el-button>
      <el-button type="primary" :loading="form.submitting" @click="form.submit">
        {{ $t('common.dialogConfirm') }}
      </el-button>
    </template>
  </el-dialog>

  <!-- 服务类型管理：类型名是运营自己维护的，可增删改 -->
  <el-dialog
    v-model="serviceTypeVisible"
    :title="$t('biz.category.serviceTypeManage')"
    width="640px"
    @closed="resetServiceTypeForm"
  >
    <div class="service-type__bar">
      <el-input
        v-model="serviceTypeForm.name"
        :placeholder="$t('biz.category.serviceTypeNamePlaceholder')"
        style="width: 240px"
      />
      <el-input-number v-model="serviceTypeForm.sort" :min="0" :precision="0" controls-position="right" />
      <el-button type="primary" :loading="serviceTypeSubmitting" @click="submitServiceType">
        {{ $t('common.add') }}
      </el-button>
    </div>

    <el-table v-loading="serviceTypeLoading" :data="serviceTypes" size="small" style="width: 100%">
      <el-table-column :label="$t('biz.category.serviceTypeName')" min-width="220">
        <template #default="{ row }">
          <el-input
            v-if="serviceTypeEditingId === row.id"
            v-model="serviceTypeForm.name"
            size="small"
          />
          <span v-else>{{ row.name }}</span>
        </template>
      </el-table-column>
      <el-table-column :label="$t('biz.category.sort')" prop="sort" width="90" align="right" />
      <el-table-column :label="$t('biz.category.status')" prop="status" width="90">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'" effect="plain">
            {{ row.status === 1 ? $t('biz.category.statusEnabled') : $t('biz.category.statusDisabled') }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column :label="$t('common.actions')" width="150">
        <template #default="{ row }">
          <template v-if="serviceTypeEditingId === row.id">
            <el-button link type="primary" @click="submitServiceTypeEdit(row)">
              {{ $t('common.confirm') }}
            </el-button>
            <el-button link @click="serviceTypeEditingId = null">{{ $t('common.cancel') }}</el-button>
          </template>
          <template v-else>
            <el-button link type="primary" @click="startEditServiceType(row)">
              {{ $t('common.edit') }}
            </el-button>
            <el-button link type="danger" @click="removeServiceType(row.id)">
              {{ $t('common.delete') }}
            </el-button>
          </template>
        </template>
      </el-table-column>
    </el-table>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { FormRules } from 'element-plus'

import ProTable from '@/components/ProTable/index.vue'
import { useTable, useForm, useRemove, useTreePicker } from '@/composables'

import {
  GOODS_CALC_TYPE,
  GOODS_IS_MODIFY,
  addGoodsCategory,
  addGoodsServiceType,
  delGoodsCategory,
  delGoodsServiceType,
  listGoodsCategoryTree,
  listGoodsServiceType,
  updateGoodsCategory,
  updateGoodsServiceType
} from '@/api/bizCategory'
import type {
  GoodsCategoryForm,
  GoodsCategoryNode,
  GoodsCategoryQuery,
  GoodsServiceTypeItem
} from '@/api/bizCategory'
import type { Id } from '@/types/api'

// name 必须与 sys_menu.menu_name 一致（9043 BizCategoryManage），否则 keep-alive 缓存失效。
defineOptions({ name: 'BizCategoryManage' })

const { t } = useI18n()

/** 分类树最多两级（一级大类、二级具体品类），与后端 dto.GoodsCategoryMaxLev 同一个口径。 */
const MAX_LEV = 2

/** 一级行加底色加粗，和二级区分开；二级维持普通缩进。 */
const rowClassName = ({ row }: { row: GoodsCategoryNode }) =>
  (row.lev ?? 1) <= 1 ? 'cat-row-lv1' : 'cat-row-lv2'

/** 弹窗表单模型：一行分类，字段与后端 dto.BizGoodsCategoryControl 对齐。 */
interface CategoryForm {
  id?: number
  name: string
  pid: number
  image: string
  serviceTypeId: number | null
  type: number
  jifen: number
  price: number
  isModify: number
  status: number
  sort: number
  remark: string
}

const table = useTable<GoodsCategoryNode, GoodsCategoryQuery>({
  api: listGoodsCategoryTree,
  idKey: 'id',
  // 树一次返回整棵，不分页
  paginated: false,
  defaultQuery: () => ({
    name: undefined,
    serviceTypeId: undefined,
    type: undefined,
    status: undefined
  })
})

// ── 服务类型 ────────────────────────────────────────────────────────
// 服务类型不是固定枚举：运营自己增删改，所以页面要能维护它们。

const serviceTypes = ref<GoodsServiceTypeItem[]>([])
const serviceTypeVisible = ref(false)
const serviceTypeLoading = ref(false)
const serviceTypeSubmitting = ref(false)
const serviceTypeEditingId = ref<number | null>(null)
const serviceTypeForm = reactive({ name: '', sort: 0 })

const loadServiceTypes = async() => {
  serviceTypeLoading.value = true
  try {
    const res = await listGoodsServiceType()
    serviceTypes.value = res.data ?? []
  } catch {
    // 拦截器已经报过错了，这里只把列表置空，避免留着上一份数据
    serviceTypes.value = []
  } finally {
    serviceTypeLoading.value = false
  }
}

const openServiceTypes = async() => {
  serviceTypeVisible.value = true
  await loadServiceTypes()
}

const resetServiceTypeForm = () => {
  serviceTypeForm.name = ''
  serviceTypeForm.sort = 0
  serviceTypeEditingId.value = null
}

/** 新增服务类型（弹窗顶部那一栏）。 */
const submitServiceType = async() => {
  const name = serviceTypeForm.name.trim()
  if (!name) return
  serviceTypeSubmitting.value = true
  try {
    await addGoodsServiceType({ name, sort: serviceTypeForm.sort })
    resetServiceTypeForm()
    await loadServiceTypes()
  } catch {
    // 拦截器已提示
  } finally {
    serviceTypeSubmitting.value = false
  }
}

const startEditServiceType = (row: GoodsServiceTypeItem) => {
  serviceTypeEditingId.value = row.id ?? null
  serviceTypeForm.name = row.name ?? ''
  serviceTypeForm.sort = row.sort ?? 0
}

/** 保存正在编辑的服务类型。 */
const submitServiceTypeEdit = async(row: GoodsServiceTypeItem) => {
  const name = serviceTypeForm.name.trim()
  if (!name || row.id === undefined) return
  serviceTypeSubmitting.value = true
  try {
    await updateGoodsServiceType(row.id, { name, sort: serviceTypeForm.sort })
    serviceTypeEditingId.value = null
    await loadServiceTypes()
  } catch {
    // 拦截器已提示
  } finally {
    serviceTypeSubmitting.value = false
  }
}

const { remove: removeServiceType } = useRemove({
  api: async(ids: Id[]) => {
    for (const id of ids) {
      await delGoodsServiceType(id)
    }
  },
  onSuccess: () => loadServiceTypes()
})

// ── 上级分类选择 ────────────────────────────────────────────────────

/**
 * 给树节点打上「不可选」标记。
 *
 * 两种节点不能被选为上级：已经在第二级（再往下就超过层级上限），
 * 以及正在编辑的那一项和它的子孙（选了就成环）。
 */
const markDisabled = (
  nodes: GoodsCategoryNode[],
  selfId?: number
): (GoodsCategoryNode & { disabled?: boolean })[] => {
  const walk = (
    list: GoodsCategoryNode[],
    insideSelf: boolean
  ): (GoodsCategoryNode & { disabled?: boolean })[] =>
    list.map(node => {
      const isSelf = selfId !== undefined && node.id === selfId
      const disabled = insideSelf || isSelf || (node.lev ?? 1) >= MAX_LEV
      return {
        ...node,
        disabled,
        children: node.children?.length
          ? walk(node.children, insideSelf || isSelf)
          : node.children
      }
    })
  return walk(nodes, false)
}

// ── 计算方式 / 是否允许修改的文案 ───────────────────────────────────
const calcLabel = (type?: number) => {
  if (type === GOODS_CALC_TYPE.POINTS_PER_KG) return t('biz.category.calcPointsPerKg')
  if (type === GOODS_CALC_TYPE.POINTS_PER_TIME) return t('biz.category.calcPointsPerTime')
  if (type === GOODS_CALC_TYPE.MONEY_PER_TIME) return t('biz.category.calcMoneyPerTime')
  return t('biz.category.calcMoneyPerKg')
}

const calcTag = (type?: number) => {
  if (type === GOODS_CALC_TYPE.POINTS_PER_KG || type === GOODS_CALC_TYPE.POINTS_PER_TIME) {
    return 'warning'
  }
  return 'success'
}

// ── 分类表单 ───────────────────────────────────────────────────────

const rules = computed<FormRules>(() => ({
  name: [{ required: true, message: t('biz.category.nameRequired'), trigger: 'blur' }]
}))

/** 后端返回的一个节点 -> 表单模型。空值一律补成表单能用的初值。 */
const toForm = (row?: GoodsCategoryNode): CategoryForm => ({
  id: row?.id,
  name: row?.name ?? '',
  pid: row?.pid ?? 0,
  image: row?.image ?? '',
  serviceTypeId: row?.serviceTypeId ?? null,
  // 默认金额/kg，与后端 DTO 的兜底一致
  type: row?.type ?? GOODS_CALC_TYPE.MONEY_PER_KG,
  jifen: row?.jifen ?? 0,
  price: row?.price ?? 0,
  isModify: row?.isModify ?? GOODS_IS_MODIFY.ALLOW,
  status: row?.status ?? 1,
  sort: row?.sort ?? 0,
  remark: row?.remark ?? ''
})

const buildPayload = (): GoodsCategoryForm => ({
  id: form.model.id,
  name: form.model.name.trim(),
  pid: form.model.pid ?? 0,
  image: form.model.image.trim(),
  serviceTypeId: form.model.serviceTypeId ?? null,
  type: form.model.type,
  jifen: form.model.jifen ?? 0,
  price: form.model.price ?? 0,
  isModify: form.model.isModify,
  status: form.model.status,
  sort: form.model.sort ?? 0,
  remark: form.model.remark.trim()
})

const form = useForm<CategoryForm, number>({
  defaultModel: () => ({
    id: undefined,
    name: '',
    pid: 0,
    image: '',
    serviceTypeId: null,
    type: GOODS_CALC_TYPE.MONEY_PER_KG,
    jifen: 0,
    price: 0,
    isModify: GOODS_IS_MODIFY.ALLOW,
    status: 1,
    sort: 0,
    remark: ''
  }),
  idKey: 'id',
  rules,
  api: {
    add: () => addGoodsCategory(buildPayload()),
    // id 必须在 body 里：路径参数不参与主键判定
    update: (model: CategoryForm) => updateGoodsCategory(model.id as number, buildPayload())
  },
  title: {
    create: computed(() => t('biz.category.categoryCreate')),
    edit: computed(() => t('biz.category.categoryEdit'))
  },
  successMessage: (_model, isEdit) =>
    isEdit ? t('biz.category.updateSuccess') : t('biz.category.createSuccess'),
  onSuccess: () => {
    // 树变了，上级选择器里的那份也得跟着换
    parent.invalidate()
    return table.getList()
  }
})

const parent = useTreePicker<GoodsCategoryNode & { disabled?: boolean }>({
  api: async() => {
    const res = await listGoodsCategoryTree({})
    return { ...res, data: markDisabled(res.data ?? [], form.model.id) }
  },
  idKey: 'id',
  labelKey: 'name',
  rootLabel: computed(() => t('biz.category.topLevel')),
  rootId: 0
})

/**
 * 打开新增弹窗。
 *
 * 上级选择器的树要按当前表单的上级重新算一遍（新增时没有自己，
 * 编辑时要禁掉自己和子孙），所以先 invalidate 再 ensure。
 */
const openCreate = (patch?: Partial<CategoryForm>) => {
  form.openCreate(patch)
  parent.invalidate()
  void parent.ensure()
}

const openEdit = (row: GoodsCategoryNode) => {
  form.openEdit(toForm(row))
  parent.invalidate()
  void parent.ensure()
}

const { remove } = useRemove({
  api: delGoodsCategory,
  onSuccess: () => {
    parent.invalidate()
    return table.getList()
  }
})

const onCommand = (command: string, row: GoodsCategoryNode) => {
  if (command === 'delete' && row.id !== undefined) {
    void remove(row.id)
  }
}

/** 状态开关：只改状态，其余字段照原样带回去。 */
const onToggleStatus = async(row: GoodsCategoryNode, value: string | number | boolean) => {
  if (row.id === undefined) return
  await updateGoodsCategory(row.id, {
    ...toForm(row),
    status: value ? 1 : 0
  })
  table.getList()
}

onMounted(() => {
  void loadServiceTypes()
})
</script>

<style scoped>
.service-type__bar {
  display: flex;
  gap: 12px;
  margin-bottom: 12px;
}

/* 一级行：整行淡底色 + 名称加粗，一眼分出层级 */
:deep(.el-table .cat-row-lv1 td.el-table__cell) {
  background-color: var(--el-fill-color-light);
}

:deep(.el-table .cat-row-lv1 .cell) {
  font-weight: 600;
}

.cat-name {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.cat-name__icon {
  color: var(--el-color-primary);
}
</style>

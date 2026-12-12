import pathlib

# ---------- 1. BizOrderForm 补坐标字段 ----------
p = pathlib.Path("src/api/bizOrder.ts")
s = p.read_text(encoding="utf-8")
old = """export interface BizOrderForm {
  driverId?: number
  source?: number
  planAddress?: string
  appointTime?: string
  goodsDesc?: string
  remark?: string
}"""
new = """export interface BizOrderForm {
  driverId?: number
  source?: number
  planAddress?: string
  /** 选小区后回填；不选则为空，由司机现场定位 */
  planLng?: number
  planLat?: number
  appointTime?: string
  goodsDesc?: string
  remark?: string
}"""
assert old in s, "BizOrderForm 未匹配"
p.write_text(s.replace(old, new, 1), encoding="utf-8")
print("bizOrder.ts 已补 planLng/planLat")

# ---------- 2. 录单表单加小区下拉 ----------
p = pathlib.Path("src/views/biz/order/form.vue")
s = p.read_text(encoding="utf-8")

anchor = """      <el-form-item :label="$t('biz.order.planAddress')" prop="planAddress">"""
insert = """      <el-form-item :label="$t('biz.order.community')">
        <el-select
          v-model="communityId"
          filterable
          clearable
          :placeholder="$t('biz.order.communityPlaceholder')"
        >
          <el-option
            v-for="item in communityList"
            :key="item.id"
            :label="item.district ? item.district + ' / ' + item.name : item.name"
            :value="item.id"
          />
        </el-select>
      </el-form-item>
"""
assert anchor in s, "planAddress 表单项未匹配"
s = s.replace(anchor, insert + anchor, 1)

old_imports = """import { addBizOrder, listDriverOptions } from '@/api/bizOrder'
import type { BizOrderForm, DriverOption } from '@/api/bizOrder'"""
new_imports = """import { addBizOrder, listDriverOptions } from '@/api/bizOrder'
import { communityOptions } from '@/api/bizSetting'
import type { BizOrderForm, DriverOption } from '@/api/bizOrder'
import type { CommunityOption } from '@/api/bizSetting'"""
assert old_imports in s
s = s.replace(old_imports, new_imports, 1)

old_state = "const driverOptions = ref<DriverOption[]>([])"
new_state = """const driverOptions = ref<DriverOption[]>([])
const communityList = ref<CommunityOption[]>([])
const communityId = ref<number>()"""
assert old_state in s
s = s.replace(old_state, new_state, 1)

old_model = """    planAddress: undefined,
    appointTime: undefined,"""
new_model = """    planAddress: undefined,
    planLng: undefined,
    planLat: undefined,
    appointTime: undefined,"""
assert old_model in s
s = s.replace(old_model, new_model, 1)

old_expose = "defineExpose({ open: () => form.openCreate() })"
new_expose = """// 小区只用于回填计划地址与坐标：选中后写进 planAddress / planLng / planLat，
// 司机仍可在现场改成实际点位，单据语义不变。
const onCommunityChange = (id?: number) => {
  const hit = communityList.value.find((item) => item.id === id)
  if (!hit) return
  form.model.planAddress = [hit.district, hit.address || hit.name].filter(Boolean).join(' ')
  form.model.planLng = hit.lng
  form.model.planLat = hit.lat
}

const loadCommunities = () => {
  communityOptions().then((res) => {
    communityList.value = res.data || []
  }, () => {
    communityList.value = []
  })
}

defineExpose({
  open: () => {
    communityId.value = undefined
    loadCommunities()
    form.openCreate()
  }
})"""
assert old_expose in s
s = s.replace(old_expose, new_expose, 1)

# 下拉 change 绑定
s = s.replace('          v-model="communityId"\n          filterable',
              '          v-model="communityId"\n          filterable\n          @change="onCommunityChange"', 1)

p.write_text(s, encoding="utf-8")
print("form.vue 已加小区下拉")

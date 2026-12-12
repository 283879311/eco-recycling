# -*- coding: utf-8 -*-
"""删除作业回溯「订单信息」里的「现场图片」整行。

该行展示的是 biz_order.images（后台录单时上传的那批），与时间线里
同一批点位照片重复；而且绝大多数订单这一格都是「-」，占一整行高度
却没有任何信息量。时间线里的点位照片保留（那是司机上报时的实拍）。
"""
import io
import sys

P = "/home/hp/go-admin/web/src/views/biz/trace/index.vue"
s = io.open(P, encoding="utf-8").read()
orig = s

# 1) 模板：整行删掉
BLOCK = """        <el-descriptions-item :label="$t('biz.order.images')" :span="3">
          <div v-if="orderImages.length" class="order-images">
            <el-image
              v-for="(img, i) in orderImages"
              :key="i"
              :src="img"
              :preview-src-list="orderImages"
              :initial-index="i"
              fit="cover"
              preview-teleported
              lazy
              class="order-images__thumb"
            />
            <span class="order-images__count">{{ $t('biz.trace.photoCount', { n: orderImages.length }) }}</span>
          </div>
          <span v-else>-</span>
        </el-descriptions-item>
"""
if BLOCK not in s:
    print("NO MATCH template block")
    sys.exit(1)
s = s.replace(BLOCK, "", 1)

# 2) 解析函数
PARSE = """// 订单现场图片：落库为 JSON 数组字符串；解析失败或为空都按无图处理。
const parseImages = (raw?: unknown): string[] => {
  if (typeof raw !== 'string') return []
  try {
    const arr = JSON.parse(raw)
    return Array.isArray(arr) ? arr.filter((u) => typeof u === 'string' && u.startsWith('/static/uploadfile/')) : []
  } catch {
    return []
  }
}

"""
if PARSE not in s:
    print("NO MATCH parseImages")
    sys.exit(1)
s = s.replace(PARSE, "", 1)

# 3) computed
COMPUTED = """// 订单主表的现场图片（后台录单时上传的那批），时间线上的点位照片另在下方展示。
const orderImages = computed<string[]>(() => parseImages(trace.value?.order?.images))

"""
if COMPUTED not in s:
    print("NO MATCH orderImages")
    sys.exit(1)
s = s.replace(COMPUTED, "", 1)

# 4) 样式
CSS = """
.order-images {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  align-items: center;
}
.order-images__thumb {
  width: 56px;
  height: 56px;
  border-radius: 4px;
}
.order-images__count {
  color: #86909c;
  font-size: 12px;
}
"""
if CSS not in s:
    print("NO MATCH css")
    sys.exit(1)
s = s.replace(CSS, "", 1)

assert s != orig
io.open(P, "w", encoding="utf-8").write(s)
print("ok, 减少 %d 行" % (orig.count("\n") - s.count("\n")))

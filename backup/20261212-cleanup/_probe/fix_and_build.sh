#!/bin/bash
set -e
export PATH=/home/hp/miniconda3/envs/goadminui/bin:/home/hp/.local/bin:$PATH
cd /home/hp/go-admin/web
sed -i 's/^        <el-radio v-if="form.isEdit"/          <el-radio v-if="form.isEdit"/' src/views/biz/order/form.vue
echo "== lint (order/form.vue + summary) =="
pnpm run lint 2>&1 | grep -E 'order/form.vue|problems' || true
echo "== build =="
NAPI_RS_FORCE_WASI=1 pnpm run build:prod > /tmp/wb-batchAA-order-crud/build.log 2>&1
tail -3 /tmp/wb-batchAA-order-crud/build.log

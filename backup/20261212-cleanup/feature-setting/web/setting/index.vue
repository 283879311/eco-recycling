<template>
  <PageContainer>
    <!-- 站点员工已拆成独立菜单（9040 /biz/staff），这里只剩站点档案 -->
    <CommunityPanel />
  </PageContainer>
</template>

<script setup lang="ts">
import PageContainer from '@/components/PageContainer/index.vue'
import CommunityPanel from './community.vue'

// name 必须与 sys_menu.menu_name 一致（9035 BizSetting），否则 keep-alive 缓存失效。
defineOptions({ name: 'BizSetting' })
</script>

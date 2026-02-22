<template>
  <div class="stats-page">
    <el-card>
      <template #header>
        <span>访问统计</span>
      </template>

      <el-form :inline="true">
        <el-form-item label="选择短链">
          <el-select v-model="selectedLinkId" placeholder="请选择短链" @change="fetchStats" style="width: 300px">
            <el-option
              v-for="link in links"
              :key="link.id"
              :label="link.title || link.code"
              :value="link.id"
            />
          </el-select>
        </el-form-item>
      </el-form>

      <el-row :gutter="20" v-if="selectedLinkId">
        <el-col :span="8">
          <el-statistic title="总访问量" :value="stats.total_visits" />
        </el-col>
        <el-col :span="8">
          <el-statistic title="今日访问" :value="stats.today_visits" />
        </el-col>
      </el-row>

      <el-table :data="stats.recent_logs" style="margin-top: 20px" v-if="selectedLinkId">
        <el-table-column prop="ip_address" label="IP地址" width="150" />
        <el-table-column prop="browser" label="浏览器" width="120" />
        <el-table-column prop="os" label="操作系统" width="120" />
        <el-table-column prop="device_type" label="设备类型" width="100" />
        <el-table-column prop="referer" label="来源" show-overflow-tooltip />
        <el-table-column prop="visited_at" label="访问时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.visited_at) }}
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { statsApi } from '@/api/stats'
import { shortLinkApi } from '@/api/shortlink'
import type { ShortLink, LinkStatsResponse } from '@/types'

const links = ref<ShortLink[]>([])
const selectedLinkId = ref<number | null>(null)
const stats = ref<LinkStatsResponse>({
  total_visits: 0,
  today_visits: 0,
  recent_logs: [],
})

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleString('zh-CN')
}

async function fetchLinks() {
  const res = await shortLinkApi.list({ page: 1, page_size: 100 })
  links.value = res.list
}

async function fetchStats() {
  if (!selectedLinkId.value) return
  stats.value = await statsApi.getLinkStats(selectedLinkId.value)
}

onMounted(async () => {
  await fetchLinks()
})
</script>

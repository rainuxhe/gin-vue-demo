<template>
  <div class="stats-page">
    <el-card>
      <template #header>
        <span>访问统计</span>
      </template>

      <div style="display: flex; justify-content: flex-end; margin-bottom: 16px;">
        <el-button type="primary" @click="fetchStats" :loading="loading">刷新</el-button>
      </div>

      <el-table :data="linkStats" v-loading="loading">
        <el-table-column prop="code" label="短链代码" width="150">
          <template #default="{ row }">
            <el-link :href="getShortUrl(row)" target="_blank" type="primary">
              {{ getShortUrl(row) }}
            </el-link>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="标题" />
        <el-table-column prop="target_url" label="目标URL" show-overflow-tooltip />
        <el-table-column prop="visit_count" label="访问量" width="100" sortable />
        <el-table-column prop="group_name" label="用户组" width="120" />
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="fetchStats"
        style="margin-top: 20px; justify-content: flex-end"
      />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { statsApi } from '@/api/stats'
import { domainApi } from '@/api/domain'
import type { LinkVisitStats, Domain } from '@/types'

const loading = ref(false)
const linkStats = ref<LinkVisitStats[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const domains = ref<Domain[]>([])

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleString('zh-CN')
}

async function fetchDomains() {
  try {
    const domainList = (await domainApi.list() as unknown) as any[]
    domains.value = domainList.filter(domain => domain.is_active)
  } catch (error) {
    console.error('获取域名列表失败:', error)
    // 如果获取失败，使用默认值
    domains.value = []
  }
}

function getShortUrl(link: LinkVisitStats): string {
  // 如果有域名信息，使用域名
  if (link.domain_id && link.domain_name) {
    return `${link.domain_name}/${link.code}`
  }
  // 尝试使用默认域名
  const defaultDomainObj = domains.value.find(d => d.is_default)
  if (defaultDomainObj) {
    return `${defaultDomainObj.domain}/${link.code}`
  }
  // 如果既没有指定域名也没有默认域名，使用第一个可用域名
  if (domains.value.length > 0) {
    return `${domains.value[0].domain}/${link.code}`
  }
  // 最后的兜底方案：使用当前页面域名
  return `${window.location.host}/${link.code}`
}

async function fetchStats() {
  loading.value = true
  try {
    const res = await statsApi.getAllLinksStats({ page: page.value, page_size: pageSize })
    linkStats.value = res.list
    total.value = res.total
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await fetchDomains()
  await fetchStats()
})
</script>
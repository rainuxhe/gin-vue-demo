<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-icon links">
            <el-icon :size="32"><Link /></el-icon>
          </div>
          <div class="stat-info">
            <div class="stat-value">{{ stats.total_links }}</div>
            <div class="stat-label">短链总数</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-icon visits">
            <el-icon :size="32"><View /></el-icon>
          </div>
          <div class="stat-info">
            <div class="stat-value">{{ stats.total_visits }}</div>
            <div class="stat-label">总访问量</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-icon today">
            <el-icon :size="32"><Calendar /></el-icon>
          </div>
          <div class="stat-info">
            <div class="stat-value">{{ stats.today_visits }}</div>
            <div class="stat-label">今日访问</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-icon users">
            <el-icon :size="32"><User /></el-icon>
          </div>
          <div class="stat-info">
            <div class="stat-value">{{ stats.total_users }}</div>
            <div class="stat-label">用户总数</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card class="recent-links" style="margin-top: 20px">
      <template #header>
        <span>最近创建的短链</span>
      </template>
      <el-table :data="recentLinks" v-loading="loading">
        <el-table-column prop="code" label="短链代码" width="150" />
        <el-table-column prop="title" label="标题" />
        <el-table-column prop="target_url" label="目标URL" show-overflow-tooltip />
        <el-table-column prop="visit_count" label="访问量" width="100" />
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Link, View, Calendar, User } from '@element-plus/icons-vue'
import { statsApi } from '@/api/stats'
import { shortLinkApi } from '@/api/shortlink'
import type { OverviewResponse, ShortLink } from '@/types'

const loading = ref(false)
const stats = ref<OverviewResponse>({
  total_links: 0,
  total_visits: 0,
  today_visits: 0,
  total_users: 0,
  total_groups: 0,
})
const recentLinks = ref<ShortLink[]>([])

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleString('zh-CN')
}

onMounted(async () => {
  loading.value = true
  try {
    const [overviewRes, linksRes] = await Promise.all([
      statsApi.getOverview(),
      shortLinkApi.list({ page: 1, page_size: 10 }),
    ])
    stats.value = overviewRes
    recentLinks.value = linksRes.list
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.stat-card {
  display: flex;
  align-items: center;
  padding: 20px;
}

.stat-card :deep(.el-card__body) {
  display: flex;
  align-items: center;
  width: 100%;
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
}

.stat-icon.links {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.stat-icon.visits {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
}

.stat-icon.today {
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
}

.stat-icon.users {
  background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
}

.stat-info {
  margin-left: 20px;
}

.stat-value {
  font-size: 28px;
  font-weight: 600;
  color: #333;
}

.stat-label {
  font-size: 14px;
  color: #999;
  margin-top: 5px;
}
</style>

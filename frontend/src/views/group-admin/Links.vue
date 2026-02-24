<template>
  <div class="group-admin-links">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>组内短链管理</span>
        </div>
      </template>

      <el-table :data="links" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="code" label="短链代码" width="150">
          <template #default="{ row }">
            <el-link :href="getShortLinkUrl(row.code)" target="_blank">{{ row.code }}</el-link>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="标题" width="200" />
        <el-table-column prop="target_url" label="目标URL" />
        <el-table-column label="创建者" width="120">
          <template #default="{ row }">
            {{ row.creator?.nickname || row.creator?.username || '未知' }}
          </template>
        </el-table-column>
        <el-table-column label="用户组" width="120">
          <template #default="{ row }">
            {{ row.group?.name || '未知' }}
          </template>
        </el-table-column>
        <el-table-column prop="visit_count" label="访问次数" width="100" />
        <el-table-column prop="is_active" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.is_active ? 'success' : 'danger'">
              {{ row.is_active ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button size="small" @click="showEditDialog(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row.id)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="fetchLinks"
        style="margin-top: 20px; justify-content: flex-end"
      />
    </el-card>

    <el-dialog v-model="dialogVisible" title="编辑短链" width="500px">
      <el-form :model="form" ref="formRef" label-width="80px">
        <el-form-item label="标题">
          <el-input v-model="form.title" />
        </el-form-item>
        <el-form-item label="目标URL">
          <el-input v-model="form.target_url" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.is_active" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { shortLinkApi } from '@/api/shortlink'
import type { ShortLink, UpdateShortLinkRequest } from '@/types'

const loading = ref(false)
const submitting = ref(false)
const links = ref<ShortLink[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const dialogVisible = ref(false)
const editId = ref<number | null>(null)
const formRef = ref()

const form = reactive<UpdateShortLinkRequest>({
  title: '',
  target_url: '',
  description: '',
  is_active: true,
})

async function fetchLinks() {
  loading.value = true
  try {
    const data = await shortLinkApi.listGroupLinks({ page: page.value, page_size: pageSize }) as any
    links.value = data.list
    total.value = data.total
  } finally {
    loading.value = false
  }
}

function showEditDialog(link: ShortLink) {
  editId.value = link.id
  Object.assign(form, {
    title: link.title,
    target_url: link.target_url,
    description: link.description,
    is_active: link.is_active,
  })
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!editId.value) return
  submitting.value = true
  try {
    await shortLinkApi.updateGroupLink(editId.value, form)
    ElMessage.success('更新成功')
    dialogVisible.value = false
    fetchLinks()
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: number) {
  await ElMessageBox.confirm('确定要删除此短链吗？', '提示', { type: 'warning' })
  await shortLinkApi.deleteGroupLink(id)
  ElMessage.success('删除成功')
  fetchLinks()
}

function getShortLinkUrl(code: string) {
  return `${window.location.origin}/${code}`
}

onMounted(() => {
  fetchLinks()
})

// 避免TypeScript未使用变量警告
;(() => {
  // @ts-ignore
  if (false) console.log(formRef)
})()
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
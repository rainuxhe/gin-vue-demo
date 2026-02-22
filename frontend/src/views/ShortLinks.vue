<template>
  <div class="short-links">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>短链管理</span>
          <el-button type="primary" @click="showCreateDialog">创建短链</el-button>
        </div>
      </template>

      <el-table :data="links" v-loading="loading">
        <el-table-column prop="code" label="短链代码" width="150" />
        <el-table-column label="短链地址" width="250">
          <template #default="{ row }">
            <el-link :href="'/' + row.code" target="_blank" type="primary">
              {{ defaultDomain }}/{{ row.code }}
            </el-link>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="标题" />
        <el-table-column prop="target_url" label="目标URL" show-overflow-tooltip />
        <el-table-column prop="visit_count" label="访问量" width="100" />
        <el-table-column prop="is_active" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.is_active ? 'success' : 'danger'">
              {{ row.is_active ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button size="small" @click="copyLink(row.code)">复制</el-button>
            <el-button size="small" @click="showEditDialog(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row.id)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑短链' : '创建短链'" width="500px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="目标URL" prop="target_url">
          <el-input v-model="form.target_url" placeholder="请输入目标URL" />
        </el-form-item>
        <el-form-item label="短链代码" prop="code">
          <el-input v-model="form.code" placeholder="留空自动生成" />
        </el-form-item>
        <el-form-item label="标题" prop="title">
          <el-input v-model="form.title" placeholder="可选" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="form.description" type="textarea" placeholder="可选" />
        </el-form-item>
        <el-form-item v-if="isEdit" label="状态" prop="is_active">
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
import type { ShortLink } from '@/types'

const loading = ref(false)
const submitting = ref(false)
const links = ref<ShortLink[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)
const formRef = ref()
const defaultDomain = window.location.host

const form = reactive({
  target_url: '',
  code: '',
  title: '',
  description: '',
  is_active: true,
})

const rules = {
  target_url: [
    { required: true, message: '请输入目标URL', trigger: 'blur' },
    { type: 'url', message: '请输入有效的URL', trigger: 'blur' },
  ],
}

async function fetchLinks() {
  loading.value = true
  try {
    const res = await shortLinkApi.list({ page: page.value, page_size: pageSize })
    links.value = res.list
    total.value = res.total
  } finally {
    loading.value = false
  }
}

function showCreateDialog() {
  isEdit.value = false
  editId.value = null
  Object.assign(form, {
    target_url: '',
    code: '',
    title: '',
    description: '',
    is_active: true,
  })
  dialogVisible.value = true
}

function showEditDialog(link: ShortLink) {
  isEdit.value = true
  editId.value = link.id
  Object.assign(form, {
    target_url: link.target_url,
    code: link.code,
    title: link.title,
    description: link.description,
    is_active: link.is_active,
  })
  dialogVisible.value = true
}

async function handleSubmit() {
  await formRef.value.validate()
  submitting.value = true
  try {
    if (isEdit.value && editId.value) {
      await shortLinkApi.update(editId.value, {
        target_url: form.target_url,
        title: form.title,
        description: form.description,
        is_active: form.is_active,
      })
      ElMessage.success('更新成功')
    } else {
      await shortLinkApi.create({
        target_url: form.target_url,
        code: form.code || undefined,
        title: form.title || undefined,
        description: form.description || undefined,
      })
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchLinks()
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: number) {
  await ElMessageBox.confirm('确定要删除此短链吗？', '提示', { type: 'warning' })
  await shortLinkApi.delete(id)
  ElMessage.success('删除成功')
  fetchLinks()
}

function copyLink(code: string) {
  navigator.clipboard.writeText(`${window.location.origin}/${code}`)
  ElMessage.success('已复制到剪贴板')
}

onMounted(() => {
  fetchLinks()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

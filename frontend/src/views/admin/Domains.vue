<template>
  <div class="admin-domains">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>域名管理</span>
          <el-button type="primary" @click="showCreateDialog">添加域名</el-button>
        </div>
      </template>

      <el-table :data="domains" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="domain" label="域名" />
        <el-table-column prop="is_default" label="默认域名" width="100">
          <template #default="{ row }">
            <el-tag :type="row.is_default ? 'success' : 'info'">
              {{ row.is_default ? '是' : '否' }}
            </el-tag>
          </template>
        </el-table-column>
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
            <el-button size="small" type="danger" @click="handleDelete(row.id)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑域名' : '添加域名'" width="500px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="域名" prop="domain">
          <el-input v-model="form.domain" placeholder="example.com" />
        </el-form-item>
        <el-form-item label="默认域名">
          <el-switch v-model="form.is_default" />
        </el-form-item>
        <el-form-item v-if="isEdit" label="状态">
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
import { domainApi } from '@/api/domain'
import type { Domain } from '@/types'

const loading = ref(false)
const submitting = ref(false)
const domains = ref<Domain[]>([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)
const formRef = ref()

const form = reactive({
  domain: '',
  is_default: false,
  is_active: true,
})

const rules = {
  domain: [{ required: true, message: '请输入域名', trigger: 'blur' }],
}

async function fetchDomains() {
  loading.value = true
  try {
    const data = (await domainApi.list() as unknown) as any[]
    domains.value = data
  } finally {
    loading.value = false
  }
}

function showCreateDialog() {
  isEdit.value = false
  editId.value = null
  Object.assign(form, { domain: '', is_default: false, is_active: true })
  dialogVisible.value = true
}

function showEditDialog(domain: Domain) {
  isEdit.value = true
  editId.value = domain.id
  Object.assign(form, {
    domain: domain.domain,
    is_default: domain.is_default,
    is_active: domain.is_active,
  })
  dialogVisible.value = true
}

async function handleSubmit() {
  await formRef.value.validate()
  submitting.value = true
  try {
    if (isEdit.value && editId.value) {
      await domainApi.update(editId.value, {
        domain: form.domain,
        is_default: form.is_default,
        is_active: form.is_active,
      })
      ElMessage.success('更新成功')
    } else {
      await domainApi.create({
        domain: form.domain,
        is_default: form.is_default,
      })
      ElMessage.success('添加成功')
    }
    dialogVisible.value = false
    fetchDomains()
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: number) {
  await ElMessageBox.confirm('确定要删除此域名吗？', '提示', { type: 'warning' })
  await domainApi.delete(id)
  ElMessage.success('删除成功')
  fetchDomains()
}

onMounted(() => {
  fetchDomains()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

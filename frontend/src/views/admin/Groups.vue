<template>
  <div class="admin-groups">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>用户组管理</span>
          <el-button type="primary" @click="showCreateDialog">创建用户组</el-button>
        </div>
      </template>

      <el-table :data="groups" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="名称" width="150" />
        <el-table-column prop="description" label="描述" />
        <el-table-column prop="domain" label="域名" width="200" />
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

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑用户组' : '创建用户组'" width="500px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" />
        </el-form-item>
        <el-form-item label="域名">
          <el-select v-model="form.domain" placeholder="请选择域名" clearable filterable>
            <el-option
              v-for="domain in domains"
              :key="domain.id"
              :label="domain.domain"
              :value="domain.domain"
            />
          </el-select>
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
import { groupApi } from '@/api/group'
import { domainApi } from '@/api/domain'
import type { UserGroup, Domain } from '@/types'

const loading = ref(false)
const submitting = ref(false)
const groups = ref<UserGroup[]>([])
const domains = ref<Domain[]>([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)
const formRef = ref()

const form = reactive({
  name: '',
  description: '',
  domain: '',
  is_active: true,
})

const rules = {
  name: [{ required: true, message: '请输入名称', trigger: 'blur' }],
}

async function fetchDomains() {
  try {
    const domainList = (await domainApi.list() as unknown) as any[]
    domains.value = domainList.filter(d => d.is_active)
  } catch (error) {
    console.error('获取域名列表失败:', error)
    // 如果获取失败，使用默认值
  }
}

async function fetchGroups() {
  loading.value = true
  try {
    groups.value = await groupApi.list()
  } finally {
    loading.value = false
  }
}

function showCreateDialog() {
  isEdit.value = false
  editId.value = null
  Object.assign(form, { name: '', description: '', domain: '', is_active: true })
  dialogVisible.value = true
}

function showEditDialog(group: UserGroup) {
  isEdit.value = true
  editId.value = group.id
  Object.assign(form, {
    name: group.name,
    description: group.description,
    domain: group.domain,
    is_active: group.is_active,
  })
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
    submitting.value = true
    
    if (isEdit.value && editId.value) {
      await groupApi.update(editId.value, {
        name: form.name,
        description: form.description,
        domain: form.domain,
        is_active: form.is_active,
      })
      ElMessage.success('更新成功')
    } else {
      await groupApi.create({
        name: form.name,
        description: form.description,
        domain: form.domain,
      })
      ElMessage.success('创建成功')
    }
    
    dialogVisible.value = false
    await fetchGroups()
  } catch (error) {
    ElMessage.error('操作失败')
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: number) {
  try {
    await ElMessageBox.confirm('确定要删除该用户组吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
    
    await groupApi.delete(id)
    ElMessage.success('删除成功')
    await fetchGroups()
  } catch (error) {
    // 用户取消或删除失败
  }
}

onMounted(async () => {
  await fetchDomains()
  await fetchGroups()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

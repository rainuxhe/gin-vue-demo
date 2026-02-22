<template>
  <div class="admin-users">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>用户管理</span>
        </div>
      </template>

      <el-table :data="users" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" width="150" />
        <el-table-column prop="nickname" label="昵称" width="150" />
        <el-table-column prop="email" label="邮箱" />
        <el-table-column prop="group.name" label="用户组" width="150" />
        <el-table-column prop="is_admin" label="管理员" width="80">
          <template #default="{ row }">
            <el-tag :type="row.is_admin ? 'success' : 'info'">
              {{ row.is_admin ? '是' : '否' }}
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
            <el-button size="small" type="danger" @click="handleDelete(row.id)" :disabled="row.is_admin">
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
        @current-change="fetchUsers"
        style="margin-top: 20px; justify-content: flex-end"
      />
    </el-card>

    <el-dialog v-model="dialogVisible" title="编辑用户" width="500px">
      <el-form :model="form" ref="formRef" label-width="80px">
        <el-form-item label="昵称">
          <el-input v-model="form.nickname" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" />
        </el-form-item>
        <el-form-item label="用户组">
          <el-select v-model="form.group_id" style="width: 100%">
            <el-option v-for="group in groups" :key="group.id" :label="group.name" :value="group.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.is_active" />
        </el-form-item>
        <el-form-item label="管理员">
          <el-switch v-model="form.is_admin" />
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
import { userApi } from '@/api/user'
import { groupApi } from '@/api/group'
import type { User, UserGroup } from '@/types'

const loading = ref(false)
const submitting = ref(false)
const users = ref<User[]>([])
const groups = ref<UserGroup[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const dialogVisible = ref(false)
const editId = ref<number | null>(null)
const formRef = ref()

const form = reactive({
  nickname: '',
  email: '',
  group_id: 0,
  is_active: true,
  is_admin: false,
})

async function fetchUsers() {
  loading.value = true
  try {
    const res = await userApi.listUsers({ page: page.value, page_size: pageSize })
    users.value = res.list
    total.value = res.total
  } finally {
    loading.value = false
  }
}

async function fetchGroups() {
  groups.value = await groupApi.list()
}

function showEditDialog(user: User) {
  editId.value = user.id
  Object.assign(form, {
    nickname: user.nickname,
    email: user.email,
    group_id: user.group_id,
    is_active: user.is_active,
    is_admin: user.is_admin,
  })
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!editId.value) return
  submitting.value = true
  try {
    await userApi.updateUser(editId.value, form)
    ElMessage.success('更新成功')
    dialogVisible.value = false
    fetchUsers()
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: number) {
  await ElMessageBox.confirm('确定要删除此用户吗？', '提示', { type: 'warning' })
  await userApi.deleteUser(id)
  ElMessage.success('删除成功')
  fetchUsers()
}

onMounted(() => {
  fetchUsers()
  fetchGroups()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

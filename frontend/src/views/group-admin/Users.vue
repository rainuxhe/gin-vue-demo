<template>
  <div class="group-admin-users">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>组内用户管理</span>
          <el-button type="primary" @click="showCreateDialog">创建用户</el-button>
        </div>
      </template>

      <el-table :data="users" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" width="150" />
        <el-table-column prop="nickname" label="昵称" width="150" />
        <el-table-column prop="email" label="邮箱" />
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
            <el-button size="small" type="danger" @click="handleDelete(row.id)" :disabled="row.is_admin || row.is_group_admin">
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

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑用户' : '创建用户'" width="500px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item v-if="!isEdit" label="用户名" prop="username">
          <el-input v-model="form.username" />
        </el-form-item>
        <el-form-item v-if="!isEdit" label="密码" prop="password">
          <el-input v-model="form.password" type="password" />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="form.nickname" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" />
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
import { userApi } from '@/api/user'
import type { User } from '@/types'

const loading = ref(false)
const submitting = ref(false)
const users = ref<User[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)
const formRef = ref()

const form = reactive({
  username: '',
  password: '',
  nickname: '',
  email: '',
  is_active: true,
})

const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

async function fetchUsers() {
  loading.value = true
  try {
    const res = await userApi.listGroupUsers({ page: page.value, page_size: pageSize })
    users.value = res.list
    total.value = res.total
  } finally {
    loading.value = false
  }
}

function showCreateDialog() {
  isEdit.value = false
  editId.value = null
  Object.assign(form, {
    username: '',
    password: '',
    nickname: '',
    email: '',
    is_active: true,
  })
  dialogVisible.value = true
}

function showEditDialog(user: User) {
  isEdit.value = true
  editId.value = user.id
  Object.assign(form, {
    username: user.username,
    password: '',
    nickname: user.nickname,
    email: user.email,
    is_active: user.is_active,
  })
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
    submitting.value = true
    
    if (isEdit.value && editId.value) {
      await userApi.updateGroupUser(editId.value, {
        nickname: form.nickname,
        email: form.email,
        is_active: form.is_active,
      })
      ElMessage.success('更新成功')
    } else {
      // 组管理员创建的用户只能是普通用户，不能设置管理员权限
      await userApi.createGroupUser({
        username: form.username,
        password: form.password,
        nickname: form.nickname,
        email: form.email,
      })
      ElMessage.success('创建成功')
    }
    
    dialogVisible.value = false
    await fetchUsers()
  } catch (error) {
    ElMessage.error('操作失败')
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: number) {
  try {
    await ElMessageBox.confirm('确定要删除该用户吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
    
    await userApi.deleteGroupUser(id)
    ElMessage.success('删除成功')
    await fetchUsers()
  } catch (error) {
    // 用户取消或删除失败
  }
}

onMounted(() => {
  fetchUsers()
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
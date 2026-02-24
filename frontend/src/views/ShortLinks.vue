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
            <el-link :href="getShortUrl(row)" target="_blank" type="primary">
              {{ getShortUrl(row) }}
            </el-link>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="标题" />
        <el-table-column prop="target_url" label="目标URL" show-overflow-tooltip />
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
            <el-button size="small" @click="copyLink(row)">复制</el-button>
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
          <el-input v-model="form.code" placeholder="留空自动生成" :disabled="isEdit" />
        </el-form-item>
        <el-form-item label="标题" prop="title">
          <el-input v-model="form.title" placeholder="可选" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="form.description" type="textarea" placeholder="可选" />
        </el-form-item>
        <el-form-item label="域名" prop="domain_id">
          <el-select v-model="form.domain_id" placeholder="选择域名（可选）">
            <el-option
              v-for="domain in domains"
              :key="domain.id"
              :label="domain.is_default ? domain.domain + ' (默认)' : domain.domain"
              :value="domain.id"
            />
          </el-select>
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
import { domainApi } from '@/api/domain'
import type { ShortLink, Domain } from '@/types'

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
const domains = ref<Domain[]>([])

const form = reactive({
  target_url: '',
  code: '',
  title: '',
  description: '',
  domain_id: undefined as number | undefined,
  is_active: true,
})

const rules = {
  target_url: [
    { required: true, message: '请输入目标URL', trigger: 'blur' },
    { type: 'url', message: '请输入有效的URL', trigger: 'blur' },
  ],
  domain_id: [
    { required: true, message: '请选择域名', trigger: 'change' },
  ],
}

async function fetchLinks() {
  loading.value = true
  try {
    const data = await shortLinkApi.list({ page: page.value, page_size: pageSize }) as any
    links.value = data.list
    total.value = data.total
  } finally {
    loading.value = false
  }
}

async function fetchDomains() {
  try {
    // 所有认证用户都可以访问域名列表
    const domainList = (await domainApi.list() as unknown) as any[]
    domains.value = domainList.filter(domain => domain.is_active)
  } catch (error) {
    console.error('获取域名列表失败:', error)
    // 如果获取失败，使用默认值
    domains.value = []
  }
}

function getShortUrl(link: ShortLink): string {
  // 如果有域名信息，使用域名
  if (link.domain_id) {
    const domain = domains.value.find(d => d.id === link.domain_id)
    if (domain) {
      return `${domain.domain}/${link.code}`
    }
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
  // 最后的兜底方案：使用当前页面域名（这种情况不应该发生）
  return `${window.location.host}/${link.code}`
}

function showCreateDialog() {
  isEdit.value = false
  editId.value = null
  // 自动选择默认域名
  const defaultDomain = domains.value.find(d => d.is_default)
  Object.assign(form, {
    target_url: '',
    code: '',
    title: '',
    description: '',
    domain_id: defaultDomain ? defaultDomain.id : (domains.value.length > 0 ? domains.value[0].id : undefined),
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
    domain_id: link.domain_id,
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
        domain_id: form.domain_id,
      })
      ElMessage.success('更新成功')
    } else {
      await shortLinkApi.create({
        target_url: form.target_url,
        code: form.code || undefined,
        title: form.title || undefined,
        description: form.description || undefined,
        domain_id: form.domain_id,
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

function copyLink(link: ShortLink) {
  const shortUrl = getShortUrl(link)
  navigator.clipboard.writeText(shortUrl)
  ElMessage.success('已复制到剪贴板')
}

onMounted(() => {
  fetchDomains()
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
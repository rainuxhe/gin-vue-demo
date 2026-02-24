# 前端应用 (Vue3 + TypeScript)

## 🏗️ 技术架构

### 核心技术栈
- **框架**: Vue 3.4 + TypeScript
- **状态管理**: Pinia 2.x
- **UI组件库**: Element Plus 2.x
- **构建工具**: Vite 5.x
- **HTTP客户端**: Axios
- **路由**: Vue Router 4.x

### 项目结构
```
frontend/
├── public/              # 静态资源
├── src/
│   ├── api/            # API调用封装
│   ├── assets/         # 静态资源
│   ├── components/     # 公共组件
│   ├── layouts/        # 布局组件
│   ├── router/         # 路由配置
│   ├── stores/         # Pinia状态管理
│   ├── types/          # TypeScript类型定义
│   ├── utils/          # 工具函数
│   ├── views/          # 页面组件
│   │   ├── admin/      # 管理员页面
│   │   ├── group-admin/ # 组管理员页面
│   │   └── ...         # 其他页面
│   ├── App.vue         # 根组件
│   └── main.ts         # 应用入口
├── index.html          # HTML模板
└── vite.config.ts      # Vite配置
```

## 🔧 本地开发

### 环境配置
1. **安装依赖**:
   ```bash
   npm install
   # 或使用 pnpm
   pnpm install
   ```

2. **环境变量**:
   复制 `.env.example` 到 `.env` 并修改API地址:
   ```bash
   cp .env.example .env
   ```

### 开发命令
```bash
# 开发服务器 (热重载)
npm run dev

# 类型检查
npm run type-check

# 生产构建
npm run build

# 预览生产构建
npm run preview
```

### 代理配置
开发环境下，Vite会自动代理API请求到后端服务:
```js
// vite.config.ts
server: {
  proxy: {
    '/api': {
      target: 'http://localhost:8080',
      changeOrigin: true,
    }
  }
}
```

## 📦 状态管理

### Pinia Store 结构
```ts
// stores/user.ts
export const useUserStore = defineStore('user', () => {
  // 状态
  const token = ref<string | null>(null)
  const user = ref<User | null>(null)
  
  // Getter
  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.is_admin ?? false)
  
  // Action
  async function login(username: string, password: string) {
    // 登录逻辑
  }
  
  return { token, user, isLoggedIn, isAdmin, login }
})
```

### 使用示例
```vue
<script setup lang="ts">
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const isLoggedIn = computed(() => userStore.isLoggedIn)
</script>
```

## 🌐 API调用规范

### 统一API封装
```ts
// api/index.ts
import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 10000,
})

// 请求拦截器
api.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

export default api
```

### 具体API模块
```ts
// api/user.ts
import request from '@/api/index'
import type { User } from '@/types'

export const userApi = {
  login: (data: { username: string; password: string }) => {
    return request.post<{ token: string; user: User }>('/auth/login', data)
  },
  getCurrentUser: () => {
    return request.get<User>('/user/me')
  }
}
```

## 🎨 UI组件规范

### Element Plus 使用
- 所有Element Plus组件按需导入
- 统一使用中文语言包
- 表单验证使用Element Plus内置规则

### 自定义组件
- 组件命名使用 PascalCase
- Props使用TypeScript接口定义
- 事件使用emits声明

## 🧪 测试

### 单元测试 (待实现)
推荐使用 Vitest + Vue Test Utils:
```bash
npm install -D vitest @vue/test-utils jsdom
```

### E2E测试 (待实现)
推荐使用 Cypress 或 Playwright。

## 🚀 构建与部署

### 生产构建优化
- **代码分割**: 路由级代码分割
- **压缩**: CSS/JS自动压缩
- **缓存**: 静态资源添加hash

### 部署配置
```nginx
# nginx.conf
location / {
  try_files $uri $uri/ /index.html;
}

location /api {
  proxy_pass http://backend:8080;
}
```

### Docker部署
```dockerfile
FROM node:16-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci --only=production
COPY . .
RUN npm run build

FROM nginx:alpine
COPY --from=build /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
```

## 🎯 性能优化

### 首屏加载优化
- **路由懒加载**: `() => import('@/views/Login.vue')`
- **组件懒加载**: 对于大型组件使用动态导入
- **图片优化**: 使用WebP格式，添加loading="lazy"

### 运行时性能
- **计算属性缓存**: 避免在模板中使用方法
- **列表渲染**: 使用key属性，避免不必要的重渲染
- **事件处理**: 使用防抖/节流处理高频事件

## 🌍 国际化 (待实现)

当前项目使用中文，未来可扩展多语言支持:
```ts
// i18n配置
import { createI18n } from 'vue-i18n'

const i18n = createI18n({
  locale: 'zh-CN',
  messages: {
    'zh-CN': { /* 中文翻译 */ },
    'en-US': { /* 英文翻译 */ }
  }
})
```

## 🎨 主题定制

### Element Plus 主题
通过CSS变量自定义主题色:
```css
:root {
  --el-color-primary: #667eea;
  --el-color-success: #409eff;
}
```

### 暗色模式 (待实现)
使用CSS媒体查询或JavaScript切换主题。

## 📱 响应式设计

### 断点设置
- **移动端**: < 768px
- **平板**: 768px - 1024px  
- **桌面**: > 1024px

### 移动端优化
- 触摸友好的按钮尺寸
- 适配移动设备的表单控件
- 加载状态优化

## 🔒 安全考虑

### XSS防护
- 使用Vue的模板语法自动转义
- 避免使用 `v-html`，必须使用时进行内容过滤
- 用户输入验证和清理

### CSRF防护
- JWT认证天然防止CSRF
- 敏感操作需要二次确认

## 📊 错误处理

### 全局错误处理
```ts
// 全局错误捕获
app.config.errorHandler = (err, instance, info) => {
  console.error('Global error:', err, info)
}
```

### API错误处理
- 统一的错误提示
- 网络错误重试机制
- 401错误自动跳转登录页

## 🤝 贡献指南

1. **代码风格**: 遵循Vue官方风格指南
2. **TypeScript**: 所有代码必须通过类型检查
3. **提交信息**: 使用语义化提交信息
4. **组件文档**: 新组件需要添加注释说明
5. **测试覆盖**: 关键功能需要单元测试

## 📈 待办事项

- [ ] 添加完整的单元测试
- [ ] 实现E2E测试
- [ ] 国际化支持
- [ ] 暗色模式
- [ ] PWA支持
- [ ] 性能监控集成
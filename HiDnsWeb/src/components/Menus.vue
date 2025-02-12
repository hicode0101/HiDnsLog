<template>
  <div class="container">
    <n-layout>
      <!-- 顶部导航栏 -->
      <n-layout-header bordered position="absolute" class="header">
        <div class="nav-container">
          <!-- 添加 logo 图片 -->
          <img src="@/assets/logo.png" alt="Logo" class="logo" />
          <n-menu
            v-model:value="selectedKey"
            mode="horizontal"
            :options="menuItems"
            @update:value="handleMenuSelect"
          />
        </div>
      </n-layout-header>

      <!-- 内容区域 -->
      <n-layout-content class="content">
        <div class="main-content">
          <!-- DNS日志页面 -->
          <div v-if="currentPage === 'dns-log'">

            <!-- 表单区域 -->
            <n-form inline :model="formData">
              <n-form-item label="域名">
                <n-input v-model:value="formData.domain" placeholder="请输入域名" />
              </n-form-item>
              <n-form-item label="类型">
                <n-select v-model:value="formData.type" placeholder="请选择类型" :options="dnsTypeOptions" :style="{ width: '100px',margin: '0 5px' }" >
                </n-select>
              </n-form-item>
              <n-form-item>
                <n-button type="success" @click="handleSearch">搜索</n-button>
              </n-form-item>
            </n-form>


            <n-card title="DNS日志列表">
              <n-data-table
                :columns="columns"
                :data="tableData"
                :pagination="pagination"
                :loading="loading"
                @update:page="handlePageChange"
                style="width: 100%"
              />
            </n-card>
          </div>

          <!-- 其他页面占位 -->
          <div v-else class="placeholder">
            <n-h1>{{ currentPageMap[selectedKey] }} 页面</n-h1>
          </div>
        </div>
      </n-layout-content>
    </n-layout>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import {
  NLayout,
  NLayoutHeader,
  NLayoutContent,
  NMenu,
  NCard,
  NDataTable,
  NH1
} from 'naive-ui'

import type { FormInst, FormItemInst, FormItemRule, FormRules } from 'naive-ui'

import axiosInstance from '../utils/axiosInstance';

let dnsTypeOptions = ['A', 'AAAA', 'CNAME', 'MX'].map(
        v => ({
          label: v.toUpperCase(),
          value: v
        })
      );

// 菜单配置
const menuItems = [
  {
    label: 'DNS日志',
    key: 'dns-log'
  },
  {
    label: '域名列表',
    key: 'domain-list'
  },
  {
    label: '系统配置',
    key: 'system-config',
    children: [
      {
        label: '核心参数',
        key: 'core-params'
      },
      {
        label: '控制参数',
        key: 'control-params'
      }
    ]
  },
  {
    label: '关于我们',
    key: 'about'
  }
]

// 当前选中菜单
const selectedKey = ref('dns-log')
// 当前展示页面
const currentPage = ref('dns-log')

// 页面映射
const currentPageMap = {
  'dns-log': 'DNS日志',
  'domain-list': '域名列表',
  'core-params': '核心参数',
  'control-params': '控制参数',
  'about': '关于我们'
}

// 处理菜单选择
const handleMenuSelect = (key: string) => {
  currentPage.value = key
}

// 表格列配置
const columns = [
  {
    title: '时间',
    key: 'time',
    width: 180
  },
  {
    title: '域名',
    key: 'domain'
  },
  {
    title: 'IP地址',
    key: 'ip'
  },
  {
    title: '类型',
    key: 'type',
    width: 100
  }
]

// 模拟数据生成
const generateMockData = () => {
  const data = []
  for (let i = 0; i < 100; i++) {
    data.push({
      id: i + 1,
      time: new Date().toLocaleString(),
      domain: `example${i % 10}.com`,
      ip: `192.168.1.${i % 100}`,
      type: i % 2 === 0 ? 'A' : 'CNAME'
    })
  }
  return data
}

// 表格相关状态
const loading = ref<boolean>(false);
const page = ref<number>(1);
const pageSize = ref<number>(10);
const mockData = generateMockData();

// 分页配置
const pagination = computed(() => ({
  page: page.value,
  pageSize: pageSize.value,
  itemCount: mockData.length,
  showSizePicker: true,
  pageSizes: [10, 20, 50]
}))

// 当前页数据
const tableData = computed(() => {
  const start = (page.value - 1) * pageSize.value
  return mockData.slice(start, start + pageSize.value)
})

// 处理分页变化
const handlePageChange = (newPage: number) => {
  loading.value = true
  page.value = newPage
  // 模拟异步加载
  setTimeout(() => {
    loading.value = false
  }, 300)
}

// 表单数据
const formData = ref<{ domain: string; type: string }>({
  domain: '',
  type: 'A'
});
// 处理搜索按钮点击事件
const handleSearch = () => {
  console.log('搜索条件：', formData.value);
  // 这里可以添加根据表单数据过滤表格数据的逻辑
};


// axiosInstance.post('/authLogin').then(response => {
//   console.log(response.data);
//   console.log(response.data.token);
//   localStorage.setItem('jwtToken', response.data.token);
// });

const authLogin = async () => {
  try {
    const response = await axiosInstance.post('/authLogin');
    localStorage.setItem('jwtToken', response.data.token);
  } catch (error) {
    console.error('请求出错:', error);
  }
};

const data = ref<any>(null);
const fetchData = async () => {
  try {
    const response = await axiosInstance.post('/api/FindDnsLogs');
    data.value = response.data;
  } catch (error) {
    console.error('请求出错:', error);
  }
};

authLogin();

fetchData();




</script>

<style scoped>
/* 外层容器 */
.container {
  max-width: 1900px;
  margin: 0 auto;
  width: 1000px;
  min-height: 100vh;
}

/* 导航栏 */
.header {
  height: 64px;
  width: 100%;
  background: #fff;
  box-shadow: 0 2px 8px #f0f1f2;
  z-index: 1000;
}

.nav-container {
  max-width: 1900px;
  margin: 0 auto;
  padding: 0 24px;
  height: 100%;
  display: flex; /* 让 logo 和菜单水平排列 */
  align-items: center; /* 垂直居中 */
}

/* logo 样式 */
.logo {
  height: 40px; /* 根据实际情况调整 logo 高度 */
  margin-right: 20px; /* logo 与菜单之间的间距 */
}

/* 内容区域 */
.content {
  padding: 88px 24px 24px;
  min-height: calc(100vh - 88px);
  background-color: #f5f7f9;
}

.main-content {
  max-width: 1900px;
  margin: 0 auto;
}

/* 卡片样式 */
.n-card {
  border-radius: 8px;
  box-shadow: 0 2px 8px #0000000d;
  overflow: hidden;
}

/* 占位页面 */
.placeholder {
  padding: 24px;
  background: #fff;
  border-radius: 8px;
  text-align: center;
  min-height: 300px;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 2px 8px #0000000d;
}

/* 响应式调整 */
@media (max-width: 1920px) {
  .container {
    padding: 0 20px;
  }
  
  .nav-container {
    padding: 0 20px;
  }
  
  .content {
    padding: 88px 20px 20px;
  }
}

@media (max-width: 1600px) {
  .container {
    padding: 0 16px;
  }
  
  .nav-container {
    padding: 0 16px;
  }
  
  .n-card {
    margin: 0 8px;
  }
}

@media (max-width: 1366px) {
  .nav-container {
    padding: 0 12px;
  }
  
  .content {
    padding: 88px 12px 12px;
  }
}
</style>
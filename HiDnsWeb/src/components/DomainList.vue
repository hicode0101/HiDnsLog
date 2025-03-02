<template>
  <div class="container">
    <n-layout>
      <!-- 顶部导航栏 -->
      <n-layout-header bordered position="absolute" class="header">
        <Menus menuSelected="domain-list"/>
      </n-layout-header>

      <!-- 内容区域 -->
      <n-layout-content class="content">
        <div class="main-content">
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
            <n-form-item>
              <n-button type="warning" round @click="handleSearch">添加</n-button>
            </n-form-item>
          </n-form>


          <n-card title="域名解析配置">
            <n-data-table
                :columns="columns"
                :data="tableData"
                :pagination="pagination"
                :remote="true"
                @update:page="handlePageChange"
                style="width: 100%"
            />
          </n-card>

        </div>
      </n-layout-content>
    </n-layout>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { defineComponent, h } from 'vue'
import {
  NLayout,
  NLayoutHeader,
  NLayoutContent,
  NCard,
  NDataTable,
  NButton
} from 'naive-ui'

import Menus from './Menus.vue';
import type { FormInst, FormItemInst, FormItemRule, FormRules } from 'naive-ui'

import {fetchDomainList} from '../utils/api.ts';
import dayjs from 'dayjs';


let dnsTypeOptions = ['-ALL-','A', 'AAAA', 'CNAME', 'MX'].map(
    v => ({
      label: v.toUpperCase(),
      value: v
    })
);


// 表格列配置
const columns = [
  {
    title: '域名',
    key: 'SubDomainName',
    width: 180
  },
  {
    title: '类型',
    key: 'DnsType',
    width: 100,
    render: (row) => {
      const qTypeMap = {
        1: 'A',
        2: 'NS',
        5: 'CNAME',
        15: 'MX',
        16: 'TXT',
        28: 'AAAA'
      }
      return qTypeMap[row.DnsType] || '未知'
    }
  },
  {
    title: '解析目标',
    key: 'TargetAddr',
    width: 200
  },
  {
    title: 'TTL',
    key: 'TTL',
    width: 100
  },
  {
    title: '配置时间',
    key: 'LastUpdate',
    render: (row :any) => {
      return dayjs(row.LastUpdate).format('YYYY-MM-DD HH:mm:ss');
    }
  },
  {
    title: '操作',
    key: 'oprations',
    render: (record :any) => [
      h(NButton, { size: 'small',onClick: () => editData(record) }, '编辑'),
      h(NButton, { size: 'small',onClick: () => delData(record) }, '删除')
    ]
  }
]


// 表格相关状态
const tableData = ref<any[]>([]);


// 分页配置
const pagination = ref({
  page: 1,
  pageSize: 10,
  itemCount: 0
});


// 处理页码变化
const handlePageChange = (newPage: number) => {
  pagination.value.page = newPage;
  query();
};

// 表单数据
const formData = ref<{ domain: string; type: string }>({
  domain: '',
  type: 'A'
});


// 处理搜索按钮点击事件
const handleSearch = () => {
  console.log('搜索条件：', formData.value);
  query();
};

const query = async () => {
  fetchDomainList(pagination.value.page,pagination.value.pageSize, formData.value.domain).then((fetchResp) => {
    console.log(fetchResp);
    //
    //page.value = fetchResp.pageData.PIndex;
    //pageSize.value = fetchResp.pageData.PSize;

    tableData.value = fetchResp.pageData.Data;
    //totalRows.value = fetchResp.pageData.TotalRows

    pagination.value.itemCount = fetchResp.pageData.TotalRows;
    console.log(pagination.value);

  });
}


const editData = (row:any) => {
  console.log(row);
}

const delData = (row:any) => {
  console.log(row);
}

// 组件挂载时获取数据
onMounted(() => {
  query();
});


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
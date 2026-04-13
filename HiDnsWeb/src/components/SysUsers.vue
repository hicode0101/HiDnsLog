<template>

  <div class="container">
    <n-layout>
      <!-- 顶部导航栏 -->
      <n-layout-header bordered position="absolute" class="header">

        <Menus menuSelected="sys-user"/>

      </n-layout-header>

      <!-- 内容区域 -->
      <n-layout-content class="content">
        <div class="main-content">
          <!-- 列表页面 -->

          <!-- 表单区域 -->
          <n-form inline :model="formData">
            <n-form-item :label="t('SysUsers.form.keyWord')">
              <n-input v-model:value="formData.keyWord" :placeholder="t('SysUsers.form.keyWord.tips')" />
            </n-form-item>
            <n-form-item>
              <n-button type="success" @click="handleSearch">{{t('SysUsers.form.search.btn')}}</n-button>
            </n-form-item>

          </n-form>


          <n-card :title="t('SysUsers.form.title')">
            <n-data-table
                :columns="columns"
                :data="tableData"
                :pagination="pagination"
                :remote="true"
                :single-line="false"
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
import { useI18n } from 'vue-i18n'
const { t, locale } = useI18n()

import {
  NLayout,
  NLayoutHeader,
  NLayoutContent,
  NCard,
  NDataTable,
  NH1, useDialog,useMessage
} from 'naive-ui'
import { NText } from 'naive-ui';
import { h } from 'vue';
//import type { DataTableColumns } from 'naive-ui'
import Menus from './Menus.vue';
import type { FormInst, FormItemInst, FormItemRule, FormRules } from 'naive-ui'

import {deleteDomain, doClearDnsLogs, fetchDnsLogs, fetchSysLogList, fetchSysUserList} from '../utils/api.ts';
import dayjs from "dayjs";

const message = useMessage()
const dialog = useDialog()


// 表格列配置
const columns = ref<any[]>([]);

columns.value = [
  {
    title: t('SysUsers.column.UserId'),
    key: 'UserId',
    width: 80,
    align: 'center'
  },
  {
    title: t('SysUsers.column.UserName'),
    key: 'UserName',
    width: 150,
    align: 'center',
    resizable: false
  },
  {
    title: t('SysUsers.column.NickName'),
    key: 'NickName',
    width: 150,
    align: 'center'
  },
  {
    title: t('SysUsers.column.Status'),
    key: 'Status',
    width: 80,
    align: 'center',
    render: (row :any) => {
      interface TypeMap {
        [key: number]: number | string;
      }
      //
      const typeMap :TypeMap = {
        0: t('SysUsers.type-1'),
        1: t('SysUsers.type-2')
      }
      const colorMap :TypeMap = {
        0: '#ff0000',
        1: '#09b80e'
      }
      //
      return h(NText,{ style: { color: colorMap[row.Status] } },{default: () => typeMap[row.Status]});
      //return typeMap[row.Status] || '未知'
    }
  },
  {
    title: t('SysUsers.column.SuperUser'),
    key: 'SuperUser',
    width: 80,
    align: 'center',
    render: (row :any) => {

      if (row.SuperUser == true) {
        return h(NText,{ type: "success" },{default: () => t('SysUsers.super-1')});
      }else{
        return h(NText,{ type: "info" },{default: () => t('SysUsers.super-2')});
      }


    }
  },
  {
    title: t('SysUsers.column.CreateTime'),
    key: 'CreateTime',
    width: 180,
    align: 'center',
    render: (row :any) => {
      return dayjs(row.CreateTime).format('YYYY-MM-DD HH:mm:ss');
    }
  },
  {
    title: t('SysUsers.column.LastUpdate'),
    key: 'LastUpdate',
    width: 180,
    align: 'center',
    render: (row :any) => {
      return dayjs(row.LastUpdate).format('YYYY-MM-DD HH:mm:ss');
    }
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
const formData = ref<{ keyWord: string }>({
  keyWord: ''
});


//

const handleSearch = () => {
  console.log('搜索条件：', formData.value);
  query();
};

const query = async () => {
  fetchSysUserList(pagination.value.page,pagination.value.pageSize, formData.value.keyWord).then((fetchResp) => {
    console.log(fetchResp);

    tableData.value = fetchResp.pageData.Data;

    pagination.value.itemCount = fetchResp.pageData.TotalRows;
    console.log(pagination.value);

  });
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
  width: 1200px;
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
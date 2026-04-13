<template>

  <div class="container">
    <n-layout>
      <!-- 顶部导航栏 -->
      <n-layout-header bordered position="absolute" class="header">

        <Menus menuSelected="dns-log"/>

      </n-layout-header>

      <!-- 内容区域 -->
      <n-layout-content class="content">
        <div class="main-content">
          <!-- DNS日志页面 -->

          <!-- 表单区域 -->
          <n-form inline :model="formData">
            <n-form-item :label="t('DnsLogs.form.domain')">
              <n-input v-model:value="formData.domain" :placeholder="t('DnsLogs.form.domain.tips')" />
            </n-form-item>
            <n-form-item>
              <n-button type="success" @click="handleSearch">{{t('DnsLogs.form.search.btn')}}</n-button>
            </n-form-item>
            <n-form-item>
              <n-button type="error" @click="clearDnsLogs">
                {{t('DnsLogs.form.clear.btn')}}
              </n-button>
            </n-form-item>
            <n-form-item>
              <n-switch v-model:value="autoFresh" @update:value="handleAutoFresh">
                <template #checked>
                  {{t('DnsLogs.form.switch.autofresh')}}
                </template>
                <template #unchecked>
                  {{t('DnsLogs.form.switch.stopfresh')}}
                </template>
              </n-switch>
            </n-form-item>
          </n-form>


          <n-card :title="t('DnsLogs.form.title')">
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

import {
  NLayout,
  NLayoutHeader,
  NLayoutContent,
  NCard,
  NDataTable,
  NH1, useDialog,useMessage
} from 'naive-ui'

import Menus from './Menus.vue';
import { useI18n } from 'vue-i18n'
const { t, locale } = useI18n()

import {deleteDomain, doClearDnsLogs, fetchDnsLogs} from '../utils/api.ts';
import dayjs from "dayjs";

const message = useMessage()
const dialog = useDialog()

const autoFresh = ref(false);




let dnsTypeOptions = ['A', 'AAAA', 'CNAME', 'MX'].map(
    v => ({
      label: v.toUpperCase(),
      value: v
    })
);


// 表格列配置
const columns = [
  {
    title: t('DnsLogs.column.DomainName'),
    key: 'DomainName',
    width: 180
  },
  {
    title: t('DnsLogs.column.QType'),
    key: 'QType',
    width: 180,
    render: (row :any) => {
      interface TypeMap {
        [key: number]: number | string;
      }
      //_key = row.QType;
      const qTypeMap :TypeMap = {
        1: 'A',
        2: 'NS',
        5: 'CNAME',
        15: 'MX',
        16: 'TXT',
        28: 'AAAA'
      }
      return qTypeMap[row.QType] || '未知'
    }
  },
  {
    title: t('DnsLogs.column.RemoteAddr'),
    key: 'RemoteAddr',
    width: 180
  },
  {
    title: t('DnsLogs.column.LogTime'),
    key: 'LogTime',
    width: 180,
    render: (row :any) => {
      return dayjs(row.LogTime).format('YYYY-MM-DD HH:mm:ss');
    }
  },
  {
    title: t('DnsLogs.column.LogDesc'),
    key: 'LogDesc'
  }
]


// 表格相关状态
const loading = ref<boolean>(false);
const page = ref<number>(1);
const pageSize = ref<number>(10);
const tableData = ref<any[]>([]);
const totalRows = ref<number>(0);

//const fetchResp = await fetchDnsLogs(1,10);
//console.log(fetchResp);





// 分页配置
const pagination = ref({
  page: 1,
  pageSize: 10,
  itemCount: 0
});

// const tableData = computed(() => {
//     return [];
// });


// 处理页码变化
const handlePageChange = (newPage: number) => {
  pagination.value.page = newPage;
  query();
};

// 表单数据
const formData = ref<{ domain: string; dnsType: number }>({
  domain: '',
  dnsType: 0,
});


//
const clearDnsLogs = () => {
  console.log('清空现有日志');

  if(formData.value.domain.length == 0){
    message.error(t('DnsLogs.msg.clear.check-1'));
    return;
  }

  dialog.warning({
    title: t('DnsLogs.msg.clear.tips'),
    content: t('DnsLogs.msg.clear.notice1')+ formData.value.domain +t('DnsLogs.msg.clear.notice2'),
    positiveText: t('DnsLogs.msg.clear.suc-btn'),
    onPositiveClick: () => {
      doClearDnsLogs(formData.value.domain).then((resp) => {
        if(resp.code == 0){
          message.info(t('DnsLogs.msg.clear.success'));
          query();
        }else{
          message.error(resp.msg);
        }

      });
    }
  });
};

const handleSearch = () => {
  console.log('搜索条件：', formData.value);
  query();
};

const query = async () => {
  fetchDnsLogs(pagination.value.page,pagination.value.pageSize, formData.value.domain).then((fetchResp) => {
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



const handleAutoFresh = async (isAutoFresh: boolean) => {
  //console.log('状态更新成功', isAutoFresh);
  if(isAutoFresh === true){
    let intervalId = setInterval(query, 2000);
    console.log('intervalId', intervalId);
    //存储计时器ID
    localStorage.setItem('intervalId', intervalId.toString());
    localStorage.setItem('autoFresh', '1');
  }else{
    localStorage.setItem('autoFresh', '0');
    let intervalId = localStorage.getItem('intervalId');
    clearInterval(Number(intervalId));
  }
}

const checkeAutoFreshStatus = () => {

  const isAutoFresh = localStorage.getItem('autoFresh');
  if (isAutoFresh && isAutoFresh.length > 0) {
    //console.log('jwtToken 是有效值');
    autoFresh.value = isAutoFresh === "1";
  } else {
    autoFresh.value = false;
  }

  //
  let intervalId = localStorage.getItem('intervalId');
  clearInterval(Number(intervalId));

  handleAutoFresh(autoFresh.value);

}

// 组件挂载时获取数据
onMounted(() => {
  checkeAutoFreshStatus();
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
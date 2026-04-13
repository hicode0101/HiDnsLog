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
            <n-form-item :label="t('DomainList.form.domain')">
              <n-input v-model:value="formData.domain" :placeholder="t('DomainList.form.domain.tips')" />
            </n-form-item>
            <n-form-item :label="t('DomainList.form.dnsType')">
              <n-select v-model:value="formData.dnsType" :placeholder="t('DomainList.form.dnsType.tips')" :options="dnsTypeOptionsQuery" :style="{ width: '100px',margin: '0 5px' }" >
              </n-select>
            </n-form-item>
            <n-form-item>
              <n-button type="success" @click="handleSearch">{{t('DomainList.form.search.btn')}}</n-button>
            </n-form-item>
            <n-form-item>
              <n-button type="warning" round @click="addData">{{t('DomainList.form.add.btn')}}</n-button>
            </n-form-item>
          </n-form>


          <n-card :title="t('DomainList.form.title')">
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




  <n-modal v-model:show="showModal" preset="card" draggable :mask-closable="false" :on-after-leave="handleAfterLeave" style="width: 600px; height: 650px;">
    <template #header>
      <div>

        <n-tag v-if="isEdit" round :bordered="false" type="info">
          {{t('DomainList.form.edit.title2')}}
          <template #icon>
            <n-icon :component="CheckmarkCircle" />
          </template>
        </n-tag>
        <n-tag v-else round :bordered="false" type="success">
          {{t('DomainList.form.edit.title1')}}
          <template #icon>
            <n-icon :component="CheckmarkCircle" />
          </template>
        </n-tag>

      </div>
    </template>
    <div>

      <n-table>
        <tbody>
        <tr>
          <td colspan="2">
            <n-alert type="info">
              {{t('DomainList.form.edit.notice')}}
            </n-alert>
          </td>

        </tr>

        <tr>
          <td style="text-align: right;width: 130px;">{{t('DomainList.form.edit.SubDomainName')}}：</td>
          <td>
            <n-input v-model:value="detailItem.SubDomainName" :placeholder="t('DomainList.form.edit.SubDomainName.tips')" :disabled="isEdit" />
          </td>
        </tr>
        <tr>
          <td style="text-align: right;">{{t('DomainList.form.edit.DnsType')}}：</td>
          <td>

            <n-select v-model:value="detailItem.DnsType" :style="{ width: '120px',margin: '0 5px' }" :options="dnsTypeOptions" />
          </td>
        </tr>

        <tr>
          <td style="text-align: right;">{{t('DomainList.form.edit.TTL')}}：</td>
          <td>
            <n-input-number :show-button="false" v-model:value="detailItem.TTL" :placeholder="t('DomainList.form.edit.TTL.tips')" />
          </td>
        </tr>
        <tr>
          <td style="text-align: right;">{{t('DomainList.form.edit.TargetAddr')}}：</td>
          <td>
            <n-input
                v-model:value="detailItem.TargetAddr"
                :placeholder="t('DomainList.form.edit.TargetAddr.tips')"
                type="textarea"
                :autosize="{ minRows: 5, maxRows: 50}"
                :style="{ width: '360px',margin: '0 5px' }"
            />

          </td>
        </tr>
        <tr>
          <td style="text-align: right;">{{t('DomainList.form.edit.NeedLog')}}：</td>
          <td>
            <n-switch v-model:value="detailItem.NeedLog" />
          </td>
        </tr>
        </tbody>
      </n-table>

    </div>
    <template #action>
      <div>

        <n-popover trigger="hover">
          <template #trigger>
            <n-button strong round type="success" @click="saveData">
              {{t('DomainList.form.edit.btn')}}
            </n-button>
          </template>
          <span>{{t('DomainList.form.edit.btn.tips')}}</span>
        </n-popover>
      </div>
    </template>
  </n-modal>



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
  NButton, NTag, useDialog, useMessage
} from 'naive-ui'
import { CheckmarkCircle } from '@vicons/ionicons5'
import Menus from './Menus.vue';
import { useI18n } from 'vue-i18n'
const { t, locale } = useI18n()

import {deleteDomain, doClearAllDnsLog, fetchDomainList, updateDomain} from '../utils/api.ts';
import dayjs from 'dayjs';

const message = useMessage()
const dialog = useDialog()

let showModal = ref(false);
let detailItem = ref<{ DnsType: number; NeedLog: boolean, SubDomainName: string, TTL: number, TargetAddr: string }>({DnsType: 1, NeedLog: false, SubDomainName: "", TTL: 0, TargetAddr: ""});

let isEdit = ref(false);


let dnsTypeOptionsQuery = [
  {
    label: "ALL",
    value: 0
  },{
    label: "A",
    value: 1
  },{
    label: "AAAA",
    value: 28
  },{
    label: "CNAME",
    value: 5
  },{
    label: "MX",
    value: 15
  },{
    label: "TXT",
    value: 16
  }
];

let dnsTypeOptions = [
    {
      label: "A",
      value: 1
    },{
      label: "AAAA",
      value: 28
    },{
    label: "CNAME",
    value: 5
  },{
    label: "MX",
    value: 15
  },{
    label: "TXT",
    value: 16
  }
];


// 表格列配置
const columns = ref<any[]>([]);

columns.value = [
  {
    title: t('DomainList.column.SubDomainName'),
    key: 'SubDomainName',
    width: 180
  },
  {
    title: t('DomainList.column.DnsType'),
    key: 'DnsType',
    width: 100,
    render: (row :any) => {
      interface TypeMap {
        [key: number]: number | string;
      }

      const qTypeMap :TypeMap = {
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
    title: t('DomainList.column.TargetAddr'),
    key: 'TargetAddr',
    width: 200
  },
  {
    title: t('DomainList.column.TTL'),
    key: 'TTL',
    width: 100
  },
  {
    title: t('DomainList.column.NeedLog'),
    key: 'NeedLog',
    width: 100,
    render: (row :any) => {
      if(row.NeedLog === true){
        return h(NTag, { size: 'tiny', type: 'success', round: true}, {default: () => t('DomainList.NeedLog-1')});
      }else{
        return h(NTag, { size: 'tiny', type: 'default', round: true}, {default: () => t('DomainList.NeedLog-2')});
      }
    }
  },
  {
    title: t('DomainList.column.LastUpdate'),
    key: 'LastUpdate',
    render: (row :any) => {
      return dayjs(row.LastUpdate).format('YYYY-MM-DD HH:mm:ss');
    }
  },
  {
    title: t('DomainList.column.oprations'),
    key: 'oprations',
    render: (row :any) => [
      h(NButton, { size: 'tiny', type: 'default', onClick: () => editData(row) }, {default: () => t('DomainList.Opr-1')}),
      h(NButton, { size: 'tiny', type: 'default',onClick: () => delData(row) }, {default: () => t('DomainList.Opr-2')})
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
const formData = ref<{ domain: string; dnsType: number }>({
  domain: '',
  dnsType: 0
});


// 处理搜索按钮点击事件
const handleSearch = () => {
  console.log('搜索条件：', formData.value);
  query();
};

const query = async () => {
  fetchDomainList(pagination.value.page,pagination.value.pageSize, formData.value.domain, formData.value.dnsType).then((fetchResp) => {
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


const addData = () => {
  console.log(detailItem);
  showModal.value = true;
  isEdit.value = false;

  detailItem.value = {SubDomainName: "", DnsType: 1, NeedLog: false, TargetAddr: "", TTL: 0};


}

const editData = (row : any) => {
  console.log(row);
  isEdit.value = true;
  showModal.value = true;

  detailItem.value = row;
}

const delData = (row:any) => {
  console.log(row);

  dialog.warning({
    title: t('DomainList.msg.del.tips'),
    content: t('DomainList.msg.del.notice1')+row.SubDomainName+t('DomainList.msg.del.notice2'),
    positiveText: t('DomainList.msg.del.suc-btn'),
    onPositiveClick: () => {
      deleteDomain(row.SubDomainName).then((resp) => {
        if(resp.code == 0){
          message.info(t('DomainList.msg.del.success'));
          query();
        }else{
          message.error(t('DomainList.msg.del.fail') + resp.msg);
        }

      });
    }
  });


}

const saveData = () => {
  console.log(detailItem);

  updateDomain(detailItem.value).then((resp) => {

    if(resp.code == 0){

      message.info(t('DomainList.msg.save.success'));

      //重置各种数据状态
      showModal.value = false;
      isEdit.value = false;
      detailItem.value = {SubDomainName: "", DnsType: 1, NeedLog: false, TargetAddr: "", TTL: 0};
      //刷新列表
      query();
    }else{
      message.error(t('DomainList.msg.save.fail') + resp.msg);
    }

  });


}

const handleAfterLeave = () => {
  query();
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
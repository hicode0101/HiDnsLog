<template>

  <div class="container">
    <n-layout>
      <!-- 顶部导航栏 -->
      <n-layout-header bordered position="absolute" class="header">
        <Menus menuSelected="others"/>
      </n-layout-header>

      <!-- 内容区域 -->
      <n-layout-content class="content">
        <div class="main-content">


          <n-divider title-placement="left">
            {{t('ServerInfo.form.title')}}

            <n-text style="background: #d5d5d5; padding: 3px 8px; border-radius: 2px; margin-left: 10px;">
            {{serverInfo.CurrentTime}}
            </n-text>

          </n-divider>

          <n-space vertical>


            <n-table striped>
              <tbody>
              <tr>
                <td>
                  <n-row>
                    <n-col :span="12">
                      <n-statistic :label="t('ServerInfo.form.cpu.usage')" :value="serverInfo.CPUUsage">
                        <template #prefix>
                          <n-icon>
                            <MdSave />
                          </n-icon>
                        </template>
                        <template #suffix>
                          %
                        </template>
                      </n-statistic>
                    </n-col>
                    <n-col :span="12">
                      <n-statistic :label="t('ServerInfo.form.cpu.cores')">
                        {{serverInfo.CPUCore}}
                        <n-text style="font-size: 12px">
                          （{{serverInfo.CPUName}}）
                        </n-text>
                      </n-statistic>
                    </n-col>
                  </n-row>

                  <n-divider/>
                  <n-row>
                    <n-col :span="12">
                      <n-statistic :label="t('ServerInfo.form.mem.usage')" :value="serverInfo.MemUsage">
                        <template #prefix>
                          <n-icon>
                            <MdSave />
                          </n-icon>
                        </template>
                        <template #suffix>
                          %
                        </template>
                      </n-statistic>
                    </n-col>
                    <n-col :span="12">
                      <n-statistic :label="t('ServerInfo.form.mem.used')" :value="serverInfo.MemUsed">
                        <template #prefix>
                          <n-icon>
                            <MdSave />
                          </n-icon>
                        </template>
                        <template #suffix>
                          / {{serverInfo.MemTotal}}
                        </template>
                      </n-statistic>
                    </n-col>
                  </n-row>


                  <n-divider/>
                  <n-row>
                    <n-col :span="12">
                      <n-statistic :label="t('ServerInfo.form.disk.usage')" :value="serverInfo.DiskUsage">
                        <template #prefix>
                          <n-icon>
                            <MdSave />
                          </n-icon>
                        </template>
                        <template #suffix>
                          %
                        </template>
                      </n-statistic>
                    </n-col>
                    <n-col :span="12">
                      <n-statistic :label="t('ServerInfo.form.disk.used')" :value="serverInfo.DiskUsed">
                        <template #prefix>
                          <n-icon>
                            <MdSave />
                          </n-icon>
                        </template>
                        <template #suffix>
                          / {{serverInfo.DiskTotal}}
                        </template>
                      </n-statistic>
                    </n-col>
                  </n-row>

                </td>
                <td></td>
              </tr>


              </tbody>
            </n-table>

            <n-button type="success" :disabled="freshBtnDisabled" @click="queryData">
              {{t('ServerInfo.form.refresh')}}
            </n-button>
          </n-space>
        </div>
      </n-layout-content>
    </n-layout>
  </div>
</template>

<script setup lang="ts">
import Menus from './Menus.vue';

import { useI18n } from 'vue-i18n'
const { t, locale } = useI18n()

import { MdSave } from '@vicons/ionicons4'

import {doLoadServerInfo} from '../utils/api.ts';
import {ref,onMounted} from "vue";
import {NButton} from "naive-ui";

const freshBtnDisabled = ref(false);


let serverInfo = ref<{
  CPUUsage?: number;
  CPUCore?: number;
  CPUSpeed?: number;
  CPUName?: string;
  MemUsage?: number;
  MemUsed?: string;
  MemTotal?: string;
  DiskUsage?: number;
  DiskUsed?: string;
  DiskTotal?: string;
  CurrentTime?: string;
}>({CPUUsage:0});

const queryData = async () => {
  freshBtnDisabled.value = true;
  doLoadServerInfo().then((fetchResp) => {
    console.log(fetchResp);

    serverInfo.value = fetchResp.serverInfo;

    //console.log(serverInfo);
    freshBtnDisabled.value = false;

  });
}


// 组件挂载时获取数据
onMounted(() => {
  queryData();
});


</script>

<style scoped>


</style>
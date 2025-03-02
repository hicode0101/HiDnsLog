<template>

  <div class="nav-container">
    <!-- 添加 logo 图片 {{menuSelected}} -->
    <img src="@/assets/logo.png" alt="Logo" class="logo" />

    <n-menu
        v-model:value="selectedKey"
        mode="horizontal"
        :options="menuItems"
        @update:value="handleMenuSelect"
    />
  </div>

</template>

<script setup lang="ts">

import {NMenu} from "naive-ui";
import { ref} from 'vue';
import { useDialog, useMessage } from 'naive-ui';

import {getMenus, logOut} from '../utils/api.ts';

import { useRouter } from 'vue-router';
import DnsLogs from "@/components/DnsLogs.vue";
const router = useRouter();

// 菜单配置
const menuItems = getMenus();
// 当前选中菜单
const selectedKey = ref('main')

const message = useMessage()
const dialog = useDialog()

const props = defineProps<{
  menuSelected: string
}>()

selectedKey.value = props.menuSelected;
// 处理菜单选择
const handleMenuSelect = (key: string) => {
  console.log('Selected menu:', key);
  selectedKey.value = key;

  if (key === 'logout'){
    //退出登录
    logOut().then((result) => {
      console.log(result);
      window.open('/login', '_self');
    });

    //
  }else if (key === 'dns-log'){
    router.push('/DnsLogs');
    //
  }else if (key === 'domain-list'){
    router.push('/DomainList');
    //
  }else if (key === 'sys-config'){
    //router.push('/Configs');
    //
    dialog.success({
      title: '提示',
      content: '功能在完善中...',
      positiveText: '确定',
      onPositiveClick: () => {
        //message.success('Got it！')
      }
    });

  }else if (key === 'user-config'){
    //router.push('/Configs');
    //
    dialog.info({
      title: '提示',
      content: '功能在完善中...',
      positiveText: '确定',
      onPositiveClick: () => {
        //message.success('Got it！')
      }
    });

  }else if (key === 'about'){
    router.push('/About');
    //
  }else{
    router.push('/main');
  }

}

</script>

<style scoped>

</style>
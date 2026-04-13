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
import { useI18n } from 'vue-i18n'
import { useDialog, useMessage } from 'naive-ui';
import type {MenuMixedOption} from "naive-ui/es/menu/src/interface";
import { useRouter } from 'vue-router';
import {logOut} from '../utils/api.ts';
const { t, locale } = useI18n()


const basePath = import.meta.env.VITE_APP_BASE_PATH;

const router = useRouter();


function getMenus(): MenuMixedOption[] {

  let isSuper = localStorage.getItem('isSuper') === 'true'

  // 菜单配置
  const menuItems: MenuMixedOption[] = [
    {
      label: t('Mneus.item.dns-log'),
      key: 'dns-log'
    },
    {
      label: t('Mneus.item.domain-list'),
      key: 'domain-list'
    },
    {
      label: t('Mneus.item.quick-opr'),
      key: 'quick-opr'
    }


  ];

  if (isSuper) {
    menuItems.push({
      label: t('Mneus.item.manager'),
      key: 'manager',
      children: [
        {
          label: t('Mneus.item.sys-user'),
          key: 'sys-user'
        },
        {
          label: t('Mneus.item.sys-log'),
          key: 'sys-log'
        },
        {
          label: t('Mneus.item.logs-viewer'),
          key: 'logs-viewer'
        }
      ]
    });
  }



  menuItems.push({
        label: t('Mneus.item.others'),
        key: 'others',
        children: [
          {
            label: t('Mneus.item.change-pw'),
            key: 'change-pw'
          },
          {
            label: t('Mneus.item.server-info'),
            key: 'server-info'
          }
        ]
      },
      {
        label: t('Mneus.item.jitang'),
        key: 'jitang',
        children: [
          {
            label: t('Mneus.item.jitang-1'),
            key: 'jitang-1'
          },
          {
            label: t('Mneus.item.jitang-2'),
            key: 'jitang-2'
          },
          {
            label: t('Mneus.item.jitang-3'),
            key: 'jitang-3'
          }
        ]
      },
      {
        label: t('Mneus.item.about'),
        key: 'about'
      },
      {
        label: t('Mneus.item.logout'),
        key: 'logout'
      });

  return menuItems;
}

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
      window.open(basePath+'/login?r=3', '_self');
    });

    //
  }else if (key === 'dns-log'){
    router.push(basePath+'/DnsLogs');
    //
  }else if (key === 'domain-list'){
    router.push(basePath+'/DomainList');
    //
  }else if (key === 'sys-user'){
    router.push(basePath+'/SysUsers');
    //
  }else if (key === 'sys-log'){
    router.push(basePath+'/SysLogs');
    //
  }else if (key === 'server-info'){
    router.push(basePath+'/ServerInfo');
    //
  }else if (key === 'change-pw'){
    router.push(basePath+'/ChangePw');
    //
  }else if (key === 'jitang-1'){
    //router.push('/Configs');
    //
    dialog.success({
      title: t('Menus.jitang.title'),
      content: t('Menus.jitang1'),
      positiveText: t('Menus.jitang.okBtn'),
      onPositiveClick: () => {
        //message.success('Got it！')
      }
    });

  }else if (key === 'jitang-2'){
    //router.push('/Configs');
    //
    dialog.success({
      title: t('Menus.jitang.title'),
      content: t('Menus.jitang2'),
      positiveText: t('Menus.jitang.okBtn'),
      onPositiveClick: () => {
        //message.success('Got it！')
      }
    });

  }else if (key === 'jitang-3'){
    //router.push('/Configs');
    //
    dialog.success({
      title: t('Menus.jitang.title'),
      content: t('Menus.jitang3'),
      positiveText: t('Menus.jitang.okBtn'),
      onPositiveClick: () => {
        //message.success('Got it！')
      }
    });

  }else if (key === 'quick-opr'){
    router.push(basePath+'/QuickOpr');
    //
  }else if (key === 'about'){
    router.push(basePath+'/About');
    //
  }else if (key === 'logs-viewer'){
    //router.push(basePath+'/LogsViewer');
    window.open(basePath+'/LogsViewer', '_blank');
    //
  }else{
    router.push(basePath+'/main');
  }

}

</script>

<style scoped>

</style>
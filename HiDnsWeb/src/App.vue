<script setup lang="ts">

import { useRouter } from 'vue-router';
const router = useRouter();

//
const jwtToken = localStorage.getItem('jwtToken');
if (jwtToken && jwtToken.length > 0) {
  //console.log('jwtToken 是有效值');
  router.push('/main');
} else {
  //console.log('jwtToken 无效或不存在');
  router.push('/login');
}

</script>

<template>

    <router-view></router-view>

</template>

<style scoped>
#app{
    display:block;
}
</style>

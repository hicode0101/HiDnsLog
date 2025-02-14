<script setup lang="ts">

import { useRouter } from 'vue-router';
const router = useRouter();

router.push('/login');

</script>

<template>

    <router-view></router-view>

</template>

<style scoped>
#app{
    display:block;
}
</style>

<template>
  <div>
    <LandingNavbar/>
    <slot/>
    <LandingFooter/>
  </div>
</template>
<script setup lang="ts">
import LandingNavbar from "../components/LandingNavbar.vue";
import LandingFooter from "../components/LandingFooter.vue";
</script>
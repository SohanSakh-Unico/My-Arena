<template>
  <div
      class="bg-black px-20 py-20 mt-20 mx-auto max-w-5xl rounded-lg flex flex-col items-center text-center"
  >
    <h2 class="text-white text-3xl md:text-6xl">Follow your favourite sports.</h2>
    <p class="text-slate-500 mt-4 text-lg md:text-xl">
      Share your passion with friends.
    </p>
    <div class="flex mt-5">
      <LandingLink href="/" style-name="inverted">Download and install</LandingLink>
    </div>
  </div>
</template>
<script setup lang="ts">
import LandingLink from "./LandingLink.vue";
</script>
<template>
  <main class="grid lg:grid-cols-2 place-items-center pt-16 pb-8 md:pt-8">
    <div class="p-24 md:order-1 hidden md:block">
      <img
          class="rounded-full transition-transform transform hover:scale-125"
          src="~/assets/img/hero.jpg"
          alt="Starship starts the engine"
          loading="eager"
          format="avif"
          width="512"
          height="512"
      />
    </div>

    <div>
      <h1 class="text-5xl lg:text-6xl xl:text-7xl font-bold lg:tracking-tight">
        myArena App
      </h1>
      <p class="text-lg mt-4 text-slate-600 max-w-xl">
        A new way of supporting your favourites team and share your passion.
        <wbr/>
        Choose your leagues
        teams and subscribe to the games to follow with your friends.
      </p>
      <div class="mt-6 flex flex-col sm:flex-row gap-3">
        <LandingLink
            href="https://apps.apple.com/us/app/myarena-sports/id6745344329"
            target="_blank"
            disabled="true"
            rel="noopener">
          Download & Install
        </LandingLink>

      </div>
    </div>
  </main>
</template>
<script setup lang="ts">
import LandingLink from "./LandingLink.vue";
</script>
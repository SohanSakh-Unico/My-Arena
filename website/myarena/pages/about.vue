<script setup lang="ts">
import LandingContainer from "../components/LandingContainer.vue";
import LandingSectionhead from "../components/LandingSectionhead.vue";

definePageMeta({
  layout: "landing",
});

const TeamImg1 = "./img/thomas.png";
/*
const TeamImg2 = "https://source.unsplash.com/iEEBWgY_6lA";
const TeamImg3 = "https://source.unsplash.com/ZHvM3XIOHoE";
*/
const team = [
  {
    name: "Thomas Schaper",
    title: "Founder & CEO",
    avatar: {
      src: TeamImg1,
      width: 480,
      height: 560,
    },
  },
    /*
  {
    name: "Marcell Ziemann",
    title: "Principal Strategist",
    avatar: {
      src: TeamImg2,
      width: 580,
      height: 580,
    },
  },
  {
    name: "Robert Palmer",
    title: "Marketing Engineer",
    avatar: {
      src: TeamImg3,
      width: 580,
      height: 580,
    },
  },*/
];
</script>

<template>
  <LandingContainer>
    <LandingSectionhead>
      <template #title>About</template>
      <template #desc>We are a small passionate team.</template>
    </LandingSectionhead>

    <div class="flex flex-col gap-3 mx-auto max-w-4xl mt-16">
      <h2 class="font-bold text-3xl text-gray-800">
        Empowering the world with Nuxt.
      </h2>
      <p class="text-lg leading-relaxed text-slate-500">
        As passionate sports enthusiasts, we've created a platform that connects fans
        with their favorite teams seamlessly. Our app enables you to stay updated
        with your preferred teams and share memorable sporting moments with fellow fans.
      </p>
    </div>
    <div class="grid md:grid-cols-3 gap-10 mx-auto max-w-4xl mt-12">
      <div v-for="item of team" :key="item.name" class="group">
        <div class="w-full aspect-square">
          <img
              :src="item.avatar.src"
              :width="item.avatar.width"
              :height="item.avatar.height"
              format="avif"
              alt="Team"
              class="w-full h-full object-cover rounded transition group-hover:-translate-y-1 group-hover:shadow-xl"
          >
        </div>

        <div class="mt-4 text-center">
          <h2 class="text-lg text-gray-800">{{ item.name }}</h2>
          <h3 class="text-sm text-slate-500">{{ item.title }}</h3>
        </div>
      </div>
    </div>
  </LandingContainer>
</template>

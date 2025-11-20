<script setup>
const features = [
  {
    title: "All the sports",
    description:
        "Baskets, Scores, Stats, Players, Teams, Games, and more.",
    icon: "bx:bxs-briefcase",
  },
  {
    title: "Live Updates",
    description:
        "All the games scores and results are updated in real-time. Follow the games you love and get notified when they change.",
    icon: "bx:bxs-window-alt",
  },
  {
    title: "Follow your friends",
    description:
        "Follow your friends and comment together on the results.",
    icon: "bx:bxs-data",
  },
  {
    title: "Easy signup process",
    description:
        "Quick and simple registration process. Start following your favorite sports and teams in minutes.",
    icon: "bx:bxs-bot",
  },
  {
    title: "NBA, NCAA, College Basketball, etc.",
    description:
        "Easily find games, teams, and players with our search-engine optimized platform.",
    icon: "bx:bxs-file-find",
  },
  {
    title: "Community",
    description:
        "Join thousands of sports fans discussing games, sharing predictions, and celebrating victories together.",
    icon: "bx:bxs-user",
  },
];
</script>

<template>
  <div class="mt-16 md:mt-0">
    <h2 class="text-4xl lg:text-5xl font-bold lg:tracking-tight">
      Your Complete Sports Experience
    </h2>
    <p class="text-lg mt-4 text-slate-600">
      Follow your favorite sports, teams, and players with real-time updates and connect with other
      fans.
    </p>
  </div>

  <div class="grid sm:grid-cols-2 md:grid-cols-3 mt-16 gap-16">
    <div v-for="item of features" :key="item.title" class="flex gap-4 items-start">
      <div class="mt-1 bg-black rounded-full p-2 w-8 h-8 shrink-0">
        <Icon class="text-white" :name="item.icon" />
      </div>
      <div>
        <h3 class="font-semibold text-lg">{{ item.title }}</h3>
        <p class="text-slate-500 mt-2 leading-relaxed">
          {{ item.description }}
        </p>
      </div>
    </div>
  </div>
</template>

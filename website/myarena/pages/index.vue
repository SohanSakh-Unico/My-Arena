<script setup>
import LandingContainer from "../components/LandingContainer.vue";
import LandingHero from "../components/LandingHero.vue";
import LandingFeatures from "../components/LandingFeatures.vue";
import LandingLogos from "../components/LandingLogos.vue";
import LandingCta from "../components/LandingCta.vue";

definePageMeta({
  layout: "landing",
});
</script>

<template>
  <LandingContainer>
    <LandingHero/>
    <LandingFeatures/>
    <LandingLogos/>
    <LandingCta/>
  </LandingContainer>
</template>

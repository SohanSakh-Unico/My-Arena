// https://nuxt.com/docs/api/configuration/nuxt-config

import defaultTheme from "tailwindcss/defaultTheme";
import typography from "@tailwindcss/typography";

export default defineNuxtConfig({
    compatibilityDate: '2025-05-15',
    devtools: {enabled: true},
    css: ['~/assets/css/main.pcss'],
    modules: [
        '@nuxt/content',
        '@nuxt/eslint',
        '@nuxt/fonts',
        '@nuxt/icon',
        '@nuxt/image',
        '@nuxt/scripts',
        '@nuxt/ui',
        '@nuxtjs/tailwindcss'
    ],
    postcss: {
        plugins: {
            tailwindcss: {
                content: [
                    "./components/**/*.{js,vue,ts}",
                    "./layouts/**/*.vue",
                    "./pages/**/*.vue",
                    "./plugins/**/*.{js,ts}",
                    "./app.vue",
                    "./error.vue",
                    "./nuxt.config.{js,ts}"
                ],
                theme: {
                    extend: {
                        fontFamily: {
                            sans: ["Inter", ...defaultTheme.fontFamily.sans],
                        },
                    },
                },
                plugins: [typography],
            },
            autoprefixer: {}
        }
    }
})

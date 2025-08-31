<script setup>
import { ref } from "vue";
import { invoke } from "@tauri-apps/api/core";
import Button from "./assets/components/ui/Button.vue";

const greetMsg = ref("");
const name = ref("");

async function greet() {
  greetMsg.value = await invoke("greet", { name: name.value });
}
</script>

<template>
  <main class="container px-6 py-8">
    <nav class="flex gap-2 pb-4  border-b border-b-gray-200">
      <router-link to="/users" class="px-4 py-1.5 bg-indigo-500 !text-white text-sm rounded-lg">
        Users
      </router-link>
      <router-link to="/playlists" class="px-4 py-1.5 bg-indigo-500 !text-white text-sm rounded-lg">
        Playlists
      </router-link>
    </nav>

    <router-view/>
  </main>
</template>

<style scoped>
.logo.vite:hover {
  filter: drop-shadow(0 0 2em #747bff);
}

.logo.vue:hover {
  filter: drop-shadow(0 0 2em #249b73);
}

</style>

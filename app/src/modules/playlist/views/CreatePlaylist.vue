<script setup>

</script>

<template>
  <main class="container">
    <h1 class="my-6 text-xl font-semibold">Create Playlist</h1>

    <form class="flex flex-col gap-4" @submit.prevent="submit">
      <div class="w-full">
        <p class="input-label">Title</p>
        <input class="input" v-model="form.title" placeholder="Enter a title..." />
      </div>
      <button class="button-primary" type="submit">Save</button>
    </form>
  </main>
</template>

<style scoped>

</style>

<script>
import io from 'socket.io-client';

export default {
  name: 'Playlists',
  data() {
    return {
      socket: null,
      form: { id: '', title: '' },
      error: ''
    }
  },
  methods: {
    async submit() {
      const response = await fetch('http://localhost:8000/api/playlists', {
        method: 'POST',
        body: JSON.stringify({ title: this.form.title })
      });
      const res = await response.json();

      this.$router.push('/playlists')
      this.resetForm()
    },
    resetForm() {
      this.form = { id: '', title: '' }
    }
  }
}
</script>

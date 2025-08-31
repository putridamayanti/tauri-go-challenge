<script setup>

</script>

<template>
  <div class="max-w-md">
    <h1 class="my-6 text-xl font-semibold">Update Playlist</h1>

    <form class="flex flex-col gap-4" @submit.prevent="submit">
      <div class="w-full">
        <p class="input-label">Full Name</p>
        <input class="input" v-model="form.title" placeholder="Enter a title..." />
      </div>
      <button class="button-primary" type="submit">Save</button>
    </form>
  </div>
</template>

<style scoped>

</style>

<script>
import io from 'socket.io-client';

export default {
  name: 'Update Playlist',
  data() {
    return {
      socket: null,
      playlist: {},
      form: { id: '', title: '' },
      error: ''
    }
  },
  methods: {
    async fetch() {
      const response = await fetch(`http://localhost:8000/api/playlists/${this.$route.params.id}`);
      const res = await response.json();
      console.log(res?.data)
      this.playlist = res?.data;
      this.form = { id: res?.data?.id, title: res?.data?.title };
    },
    async submit() {
      this.error = ''
      const response = await fetch(`http://localhost:8000/api/playlists/${this.$route.params.id}`, {
        method: 'PATCH',
        body: JSON.stringify({
          title: this.form.title
        })
      });
      const res = await response.json();
      if (res) {
        this.$router.push('/playlists')
        this.resetForm()
      }
    },
    resetForm() {
      this.form = { id: '', title: '' }
    }
  },
  mounted() {
    if (this.$route.params.id) {
      this.fetch()
    }
  }
}

</script>

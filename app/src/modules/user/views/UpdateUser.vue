<script setup>

</script>

<template>
  <div class="max-w-md">
    <h1 class="my-6 text-xl font-semibold">Update User</h1>

    <form class="flex flex-col gap-4" @submit.prevent="submit">
      <div class="w-full">
        <p class="input-label">Full Name</p>
        <input class="input" v-model="form.name" placeholder="Enter a name..." />
      </div>
      <div>
        <p class="input-label">Email Address</p>
        <input class="input" v-model="form.email" placeholder="Enter email address..." />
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
  name: 'Update Users',
  data() {
    return {
      socket: null,
      user: {},
      form: { id: '', name: '', email: '' },
      error: ''
    }
  },
  methods: {
    connect() {
      this.socket = io('http://localhost:8000', {
        path: "/socket.io",
        transports: ['websocket'],
      })

      this.socket.on('connect', async () => {
        console.log('Update user Connected', this.$route.params.id)
        this.fetch();
      });

      this.socket.on("connect_error", (err) => {
        console.error("Socket connect error:", err.message);
      });
    },
    fetch() {
      this.socket.emit("user:one", this.$route.params.id, (response) => {
        try {
          console.log('Response one', response)
          const result = JSON.parse(response || "{}")
          console.log("📦 user:one result:", result)
          this.user = result || {}
          this.form = { id: result.id, name: result.name, email: result.email };
        } catch (e) {
          console.error("Failed to parse response:", response, e)
        }
      })
    },
    async submit() {
      this.error = ''
      const res = await this.socket.emit('user:update', {
        id: this.user.id,
        name: this.form.name,
        email: this.form.email
      })
      if (res) {
        this.$router.push('/users')
        this.resetForm()
      }
    },
    resetForm() {
      this.form = { id: '', name: '', email: '' }
    }
  },
  mounted() {
    if (this.$route.params.id) {
      this.connect()
    }
  }
}

</script>

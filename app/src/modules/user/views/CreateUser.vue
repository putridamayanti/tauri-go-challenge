<script setup>

</script>

<template>
  <main class="container">
    <h1 class="my-6 text-xl font-semibold">Create User</h1>

    <form class="flex flex-col gap-4" @submit.prevent="submit">
      <div class="w-full">
        <p class="input-label">Full Name</p>
        <input class="input" v-model="form.name" placeholder="Enter a name..." />
      </div>
      <div class="w-full">
        <p class="input-label">Email Address</p>
        <input class="input" v-model="form.email" placeholder="Enter email address ..." type="email" />
      </div>
      <div class="w-full">
        <p class="input-label">Password</p>
        <input class="input" v-model="form.password" placeholder="Enter password ..." type="password"/>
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
  name: 'Users',
  data() {
    return {
      socket: null,
      users: [],
      form: { id: '', name: '', email: '', password: '' },
      error: ''
    }
  },
  methods: {
    async submit() {
      this.socket = io('http://localhost:8000', {
        path: "/socket.io",
        transports: ['websocket'],
      })

      this.error = ''
      const res = await this.socket.emit('user:create', {
        name: this.form.name,
        email: this.form.email,
        password: this.form.password
      })
      console.log('result', res)
      this.$router.push('/users')
      this.resetForm()
    },
    resetForm() {
      this.form = { id: '', name: '', email: '', password: '' }
    }
  }
}
</script>

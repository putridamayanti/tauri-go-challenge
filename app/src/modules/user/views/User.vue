<script setup>

</script>

<template>
  <section>
    <div class="my-6 flex justify-between items-center">
      <h1 class="text-xl font-semibold">List Users</h1>
      <router-link to="/users/create" class="px-4 py-1.5 bg-violet-500 !text-white text-sm rounded-lg">
        Add User
      </router-link>
    </div>
    <table class="bg-white relative w-full overflow-x-auto shadow-sm border-gray-50 rounded-lg">
      <thead class="[&_tr]:border-b">
      <tr class="border-b-gray-200">
        <th class="text-foreground h-10 px-4 text-left align-middle font-bold whitespace-nowrap text-sm">Name</th>
        <th class="text-foreground h-10 px-4 text-left align-middle font-bold whitespace-nowrap text-sm">Email</th>
        <th class="text-foreground h-10 px-4 text-left align-middle font-bold whitespace-nowrap text-sm">Created</th>
        <th class="text-foreground h-10 px-4 text-left align-middle font-bold whitespace-nowrap text-sm">Actions</th>
      </tr>
      </thead>
      <tbody class="[&_tr:last-child]:border-0">
      <tr v-for="u in users" :key="u.id" class="hover:bg-primary-50/50 data-[state=selected]:bg-muted border-b border-b-gray-200 transition-colors">
        <td class="py-3 px-4 align-middle whitespace-nowrap text-sm">{{ u.name }}</td>
        <td class="py-3 px-4 align-middle whitespace-nowrap text-sm">{{ u.email }}</td>
        <td class="py-3 px-4 align-middle whitespace-nowrap text-sm">{{ new Date(u.createdAt).toLocaleString() }}</td>
        <td>
          <router-link
              :to="{ name: 'Update User', params: { id: u.id } }"
              class="px-2 py-1 bg-violet-100 text-violet-500 text-xs rounded-md">
            Edit
          </router-link>
          <button
              @click="remove(u.id)"
              class="px-2 py-1 ml-2 bg-red-100 text-red-700 text-xs rounded-md">Delete</button>
        </td>
      </tr>
      <tr v-if="!users.length">
        <td colspan="5">No users yet.</td>
      </tr>
      </tbody>
    </table>
  </section>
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
        console.log('Connected')
        this.fetch();
      });

      this.socket.on("connect_error", (err) => {
        console.error("Socket connect error:", err.message);
      });
    },
    fetch() {
      this.socket.emit("user:list", { sort: 'name,1' }, (response) => {
        try {
          const result = JSON.parse(response || "[]")
          console.log("📦 user:list result:", result)
          this.users = result.users || []
          console.log(this.users);
        } catch (e) {
          console.error("Failed to parse response:", response, e)
        }
      });
    },
    remove(id) {
      this.socket.emit("user:delete", id, (response) => {
        try {
          this.fetch();
        } catch (e) {
          console.error("Failed to parse response:", response, e)
        }
      });
    }
  },
  mounted() {
    this.connect()
  },
  watch: {
    $route(to, from) {
      if (from === '/users/update/:id' || to.path === '/users') {
        this.fetch()
      }
    }
  }
}

</script>

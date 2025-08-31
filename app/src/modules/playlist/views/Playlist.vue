<template>
  <section>
    <div class="my-6 flex justify-between items-center">
      <h1 class="text-xl font-semibold">List Playlists</h1>
      <router-link to="/playlists/create" class="px-4 py-1.5 bg-violet-500 !text-white text-sm rounded-lg">
        Add Playlist
      </router-link>
    </div>
    <table class="bg-white relative w-full overflow-x-auto shadow-sm border-gray-50 rounded-lg">
      <thead class="[&_tr]:border-b">
      <tr class="border-b-gray-200">
        <th class="text-foreground h-10 px-4 text-left align-middle font-bold whitespace-nowrap text-sm">Title</th>
        <th class="text-foreground h-10 px-4 text-left align-middle font-bold whitespace-nowrap text-sm">Created</th>
        <th class="text-foreground h-10 px-4 text-left align-middle font-bold whitespace-nowrap text-sm">Actions</th>
      </tr>
      </thead>
      <tbody class="[&_tr:last-child]:border-0">
      <tr v-for="item in playlists" :key="item.id" class="hover:bg-primary-50/50 data-[state=selected]:bg-muted border-b border-b-gray-200 transition-colors">
        <td class="py-3 px-4 align-middle whitespace-nowrap text-sm">{{ item.title }}</td>
        <td class="py-3 px-4 align-middle whitespace-nowrap text-sm">{{ new Date(item.createdAt).toLocaleString() }}</td>
        <td>
          <router-link
              :to="{ name: 'Update Playlist', params: { id: item.id } }"
              class="px-2 py-1 bg-violet-100 text-violet-500 text-xs rounded-md">
            Edit
          </router-link>
          <button
              @click="remove(item.id)"
              class="px-2 py-1 ml-2 bg-red-100 text-red-700 text-xs rounded-md">Delete</button>
        </td>
      </tr>
      <tr v-if="!playlists.length">
        <td colspan="5" class="px-4 py-2 text-sm">No playlists yet.</td>
      </tr>
      </tbody>
    </table>
  </section>
</template>

<script>
import io from 'socket.io-client';

export default {
  name: 'playlists',
  data() {
    return {
      socket: null,
      playlists: [],
      error: ''
    }
  },
  methods: {
    // connect() {
    //   this.socket = io('http://localhost:8000', {
    //     path: "/socket.io",
    //     transports: ['websocket'],
    //   })
    //
    //   this.socket.on('connect', async () => {
    //     console.log('Connected')
    //     this.fetch();
    //   });
    //
    //   this.socket.on("connect_error", (err) => {
    //     console.error("Socket connect error:", err.message);
    //   });
    // },
    async fetch() {
      const response = await fetch('http://localhost:8000/api/playlists');
      const res = await response.json();

      this.playlists = res.data?.playlists ?? [];
    },
    async remove(id) {
      const response = await fetch(`http://localhost:8000/api/playlists/${id}`, {
        method: 'DELETE'
      });
      const res = await response.json();

      await this.fetch();
    }
  },
  mounted() {
    this.fetch()
  },
  watch: {
    $route(to, from) {
      if (from === '/playlists/update/:id' || to.path === '/playlists') {
        this.fetch()
      }
    }
  }
}

</script>

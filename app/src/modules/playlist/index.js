import Playlist from "./views/Playlist.vue";
import CreatePlaylist from "./views/CreatePlaylist.vue";
import UpdatePlaylist from "./views/UpdatePlaylist.vue";


const playlistRoutes = [
    { path: '/playlists', name: 'Playlist', component: Playlist },
    { path: '/playlists/create', name: 'Create Playlist', component: CreatePlaylist },
    { path: '/playlists/update/:id', name: 'Update Playlist', component: UpdatePlaylist },
];

export default playlistRoutes

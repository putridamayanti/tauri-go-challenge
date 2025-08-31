import { createRouter, createWebHashHistory } from 'vue-router'
import userRoutes from "../modules/user/index.js";
import playlistRoutes from "../modules/playlist/index.js";

const router = createRouter({
    history: createWebHashHistory(),
    routes: [
        ...userRoutes,
        ...playlistRoutes
    ],
})

export default router

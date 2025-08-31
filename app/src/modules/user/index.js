import User from "./views/User.vue";
import CreateUser from "./views/CreateUser.vue";
import UpdateUser from "./views/UpdateUser.vue";

const userRoutes = [
    { path: '/users', name: 'User', component: User },
    { path: '/users/create', name: 'Create User', component: CreateUser },
    { path: '/users/update/:id', name: 'Update User', component: UpdateUser },
];

export default userRoutes

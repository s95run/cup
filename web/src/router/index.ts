import { createRouter, createWebHistory } from "vue-router";
import HomeView from "../views/HomeView.vue";
import StageView from "../views/StageView.vue";
import TeamView from "../views/TeamView.vue";
import TeamHubView from "../views/TeamHubView.vue";


const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", name: "home", component: HomeView },
    { path: "/stages/:id", name: "stage", component: StageView, props: true },
    { path: "/teams/:slug", name: "team-public", component: TeamView, props: true },
    { path: "/team", name: "team", component: TeamHubView },
    { path: "/captain", redirect: "/team" },
    {
      path: "/admin", component: () => import("../views/admin/Layout.vue"),
      children: [
        { path: "", name: "admin", redirect: "/admin/calendar" },
        { path: "calendar", component: () => import("../views/admin/Calendar.vue") },
        { path: "registrations", component: () => import("../views/admin/StageList.vue") },
        { path: "protocols", component: () => import("../views/admin/StageList.vue") },
        { path: "teams", component: () => import("../views/admin/Teams.vue") },
        { path: "seasons", component: () => import("../views/admin/Seasons.vue") },
      ],
    },
  ],
});

export default router;

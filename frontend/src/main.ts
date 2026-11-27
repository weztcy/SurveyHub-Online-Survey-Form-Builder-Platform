import { createApp } from "vue";
import { createRouter, createWebHistory } from "vue-router";
import App from "./App.vue";
import { init, state } from "./lib/state";
import "./style.css";
const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/login",
      component: () => import("./views/AuthView.vue"),
      meta: { public: true },
    },
    {
      path: "/register",
      component: () => import("./views/AuthView.vue"),
      meta: { public: true },
    },
    {
      path: "/forgot-password",
      component: () => import("./views/AuthView.vue"),
      meta: { public: true },
    },
    {
      path: "/reset-password",
      component: () => import("./views/AuthView.vue"),
      meta: { public: true },
    },
    {
      path: "/s/:token",
      component: () => import("./views/PublicView.vue"),
      meta: { public: true },
    },
    { path: "/", component: () => import("./views/DashboardView.vue") },
    { path: "/surveys", component: () => import("./views/SurveysView.vue") },
    {
      path: "/templates",
      component: () => import("./views/TemplatesView.vue"),
    },
    {
      path: "/analytics",
      component: () => import("./views/DashboardView.vue"),
    },
    {
      path: "/surveys/:id/:tab?",
      component: () => import("./views/SurveyView.vue"),
    },
    { path: "/team", component: () => import("./views/TeamView.vue") },
    { path: "/settings", component: () => import("./views/SettingsView.vue") },
    { path: "/admin", component: () => import("./views/AdminView.vue") },
    { path: "/invite", component: () => import("./views/InviteView.vue") },
    {
      path: "/:pathMatch(.*)*",
      component: () => import("./views/NotFound.vue"),
      meta: { public: true },
    },
  ],
});
const ready = init();
router.beforeEach(async (to) => {
  await ready;
  if (!to.meta.public && !state.user)
    return { path: "/login", query: { next: to.fullPath } };
  if (
    !to.meta.public &&
    state.user &&
    !state.workspaceId &&
    to.path !== "/settings"
  )
    return "/settings";
  if (to.path === "/login" && state.user) return "/";
});
createApp(App).use(router).mount("#app");

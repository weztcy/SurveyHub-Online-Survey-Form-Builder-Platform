import { reactive } from "vue";
import { api } from "./api";
import type { Membership, User, Workspace } from "./types";
export const state = reactive({
  user: null as User | null,
  workspaces: [] as { workspace: Workspace; membership: Membership }[],
  workspaceId: localStorage.getItem("surveyhub_workspace") || "",
  ready: false,
  toasts: [] as { id: number; message: string; error: boolean }[],
  confirm: null as null | {
    title: string;
    message: string;
    resolve: (v: boolean) => void;
  },
});
export function toast(message: string, error = false) {
  const id = Date.now() + Math.random();
  state.toasts.push({ id, message, error });
  setTimeout(() => {
    state.toasts = state.toasts.filter((t) => t.id !== id);
  }, 5500);
}
export function confirmAction(title: string, message: string) {
  return new Promise<boolean>((resolve) => {
    state.confirm = { title, message, resolve };
  });
}
export function answerConfirm(value: boolean) {
  state.confirm?.resolve(value);
  state.confirm = null;
}
export async function loadWorkspaces() {
  state.workspaces = await api("/workspaces");
  if (!state.workspaces.some((w) => w.workspace.id === state.workspaceId))
    state.workspaceId = state.workspaces[0]?.workspace.id || "";
  localStorage.setItem("surveyhub_workspace", state.workspaceId);
}
export async function init() {
  try {
    state.user = await api("/me");
    await loadWorkspaces();
  } catch {
    state.user = null;
  } finally {
    state.ready = true;
  }
}
export function active() {
  return state.workspaces.find((w) => w.workspace.id === state.workspaceId);
}
export function can(permission: string, surveyId?: string) {
  const m = active()?.membership;
  if (!m) return false;
  if (m.role === "owner") return true;
  if (surveyId && m.survey_ids?.length && !m.survey_ids.includes(surveyId))
    return false;
  return (
    permission === "view" ||
    (permission === "edit" && m.role === "editor") ||
    (permission === "publish" && m.role === "editor" && m.can_publish) ||
    (permission === "read" && (m.role === "analyst" || m.can_read)) ||
    (permission === "export" && m.can_export)
  );
}

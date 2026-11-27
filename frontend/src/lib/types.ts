export interface User {
  id: string;
  name: string;
  email: string;
  status: string;
  admin: boolean;
}
export interface Membership {
  id: string;
  workspace_id: string;
  user_id: string;
  role: "owner" | "editor" | "analyst";
  can_publish: boolean;
  can_read: boolean;
  can_export: boolean;
  survey_ids: string[];
}
export interface Workspace {
  id: string;
  name: string;
  timezone: string;
  owner_id: string;
}
export interface QuestionConfig {
  min: number;
  max: number;
  options?: string[];
  min_label?: string;
  max_label?: string;
  min_date?: string;
  max_date?: string;
  max_mb?: number;
  allowed?: string[];
}
export interface Question {
  id: string;
  title: string;
  type: string;
  required: boolean;
  config: QuestionConfig;
}
export interface Definition {
  title: string;
  description: string;
  questions: Question[];
}
export interface Survey extends Definition {
  id: string;
  workspace_id: string;
  status: string;
  token: string;
  version_id: string;
  revision: number;
  start_at: string;
  end_at: string;
  response_limit: number;
  thank_you: string;
  public: boolean;
  color: string;
  category: string;
  created_at: string;
  updated_at: string;
  response_count: number;
  availability: string;
  published_title: string;
}
export interface SurveyResponse {
  id: string;
  survey_id: string;
  version_id: string;
  snapshot: Definition;
  answers: Record<string, unknown>;
  submitted_at: string;
}
export interface Activity {
  id: string;
  actor: string;
  action: string;
  target: string;
  created_at: string;
}
export interface Dashboard {
  surveys: Survey[];
  counts: Record<string, number>;
  total_responses: number;
  trend: Record<string, number>;
  activity: Activity[];
  team_count: number;
}
export const questionTypes = [
  { id: "short", label: "Jawaban singkat", symbol: "T" },
  { id: "paragraph", label: "Paragraf", symbol: "☰" },
  { id: "multiple", label: "Pilihan ganda", symbol: "◉" },
  { id: "checkbox", label: "Kotak centang", symbol: "☑" },
  { id: "dropdown", label: "Dropdown", symbol: "▾" },
  { id: "rating", label: "Rating", symbol: "☆" },
  { id: "scale", label: "Skala linear", symbol: "↔" },
  { id: "date", label: "Tanggal", symbol: "▦" },
  { id: "file", label: "Upload file", symbol: "↑" },
];
export const statusLabels: Record<string, string> = {
  draft: "Draft",
  published: "Published",
  closed: "Closed",
  archived: "Archived",
};
export const availabilityLabels: Record<string, string> = {
  accepting: "Menerima respons",
  scheduled: "Terjadwal",
  expired: "Periode berakhir",
  limit_reached: "Batas respons tercapai",
  private: "Akses publik dimatikan",
  draft: "Belum dipublikasikan",
  closed: "Survei ditutup",
  archived: "Diarsipkan",
};
export function newQuestion(type: string): Question {
  return {
    id: crypto.randomUUID(),
    title: "Pertanyaan baru",
    type,
    required: false,
    config: {
      min: type === "rating" ? 1 : 0,
      max: type === "rating" ? 5 : type === "scale" ? 10 : 0,
      ...(["multiple", "checkbox", "dropdown"].includes(type)
        ? { options: ["Opsi 1", "Opsi 2"] }
        : {}),
      ...(type === "file"
        ? { max_mb: 5, allowed: ["pdf", "png", "jpg", "txt"] }
        : {}),
      min_label: "",
      max_label: "",
    },
  };
}

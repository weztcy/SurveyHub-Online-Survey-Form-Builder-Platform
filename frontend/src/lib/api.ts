export class ApiError extends Error {
  status: number;
  fields: Record<string, string>;
  constructor(
    message: string,
    status: number,
    fields: Record<string, string> = {},
  ) {
    super(message);
    this.status = status;
    this.fields = fields;
  }
}
export async function api<T = any>(
  path: string,
  method = "GET",
  body?: unknown,
  headers: Record<string, string> = {},
): Promise<T> {
  let result: Response;
  try {
    result = await fetch("/api/v1" + path, {
      method,
      credentials: "same-origin",
      headers: {
        ...(body instanceof FormData
          ? {}
          : { "Content-Type": "application/json" }),
        ...headers,
      },
      ...(body === undefined
        ? {}
        : { body: body instanceof FormData ? body : JSON.stringify(body) }),
    });
  } catch {
    throw new ApiError(
      "API tidak dapat dihubungi. Pastikan backend berjalan.",
      0,
    );
  }
  const data = await result.json().catch(() => ({}));
  if (!result.ok)
    throw new ApiError(
      data.error?.message || "Permintaan gagal.",
      result.status,
      data.error?.fields || {},
    );
  return data;
}
export const number = (n: number) => new Intl.NumberFormat("id-ID").format(n);
export function date(v: string, withTime = false, tz = "Asia/Bangkok") {
  return v
    ? new Intl.DateTimeFormat("id-ID", {
        day: "numeric",
        month: "short",
        year: "numeric",
        ...(withTime
          ? { hour: "2-digit", minute: "2-digit", timeZone: tz }
          : {}),
      }).format(new Date(v))
    : "—";
}

import { z } from "zod";
export const item = z.object({ id: z.string() }).catchall(z.any());
export type Item = z.infer<typeof item>;
export async function api(
  path: string,
  method = "GET",
  body?: unknown,
  token?: string,
) {
  const res = await fetch("/api/" + path, {
    method,
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: "Bearer " + token } : {}),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    if (res.status === 401) window.dispatchEvent(new Event("signed-out"));
    throw Error((await res.json()).error.message);
  }
  return res.status === 204 ? null : res.json();
}
export async function list(path: string) {
  return item.array().parse(await api(path));
}
export const words = (v: FormDataEntryValue | null) =>
  String(v || "")
    .split(",")
    .map((x) => x.trim())
    .filter(Boolean);
export function today(zone: string) {
  return new Intl.DateTimeFormat("sv-SE", {
    timeZone: zone,
    dateStyle: "short",
  }).format(new Date());
}
export function duration(minutes: number) {
  const h = Math.floor(minutes / 60),
    m = Math.round(minutes % 60);
  return h ? h + "h " + String(m).padStart(2, "0") + "m" : m + "m";
}

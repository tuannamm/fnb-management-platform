import createClient from "openapi-fetch";
import type { components, paths } from "./schema.gen.ts";

export type ApiError = components["schemas"]["Error"];

/** The only way from a screen to the server. */
export const api = createClient<paths>({ baseUrl: "/api/v1" });

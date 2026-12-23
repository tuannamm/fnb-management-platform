import createClient from "openapi-fetch";
import { send } from "./connection.ts";
import type { components, paths } from "./schema.gen.ts";

export { connection, send } from "./connection.ts";
export type ApiError = components["schemas"]["Error"];

/** The only way from a screen to the server. */
export const api = createClient<paths>({ baseUrl: "/api/v1", fetch: send });

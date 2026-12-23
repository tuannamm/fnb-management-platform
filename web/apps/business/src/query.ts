import { QueryClient } from "@tanstack/react-query";

/** Without "always", the library keeps changes made offline and sends them later, which BR-462 forbids. */
export const queryClient = new QueryClient({ defaultOptions: { mutations: { networkMode: "always" } } });

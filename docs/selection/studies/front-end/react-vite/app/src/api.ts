// Typed client generated from mock-api/openapi.json (checkpoint F6).
// Every call is made from the browser, to /api on the same origin
// (nginx in the image, the Vite proxy in development).
import createClient from "openapi-fetch";
import type { paths } from "./api-schema";

export const api = createClient<paths>({ baseUrl: "/api" });

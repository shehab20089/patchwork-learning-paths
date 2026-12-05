/** The only place the app reads its environment. These values are public. */
export const EnvUtility = {
  API_URL: (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? "/api",
};

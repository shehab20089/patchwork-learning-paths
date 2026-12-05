import axios from "axios";

import { EnvUtility } from "@/utils/envUtility";

/**
 * The one HTTP client of the app. Every call goes to the Go API.
 * There is no login, so there is no token to add and no 401 to handle.
 */
const axiosInstance = axios.create({
  baseURL: EnvUtility.API_URL,
  // The AI coach may take up to 20 seconds on the server before it answers.
  // A call that takes longer sets its own limit (see coachApi).
  timeout: 40_000,
  headers: { "Content-Type": "application/json" },
});

export default axiosInstance;

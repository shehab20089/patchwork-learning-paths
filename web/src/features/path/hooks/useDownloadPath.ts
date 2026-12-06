import { useEffect, useRef } from "react";
import { useMutation } from "@tanstack/react-query";
import { isAxiosError } from "axios";

import { saveFile } from "@/utils/saveFile";

import { pathApi } from "../api/pathApi";

/** How long "Downloaded as …" stays on screen. */
const DONE_SHOWN_MS = 6000;

/** "gone" means Go has no path to write. Trying again does not help there. */
export type DownloadPhase = "idle" | "making" | "done" | "failed" | "gone";

/**
 * Takes the path out as a text file. Go writes the file and the browser only
 * saves it. The file is fetched first, so a failure shows on the page and
 * never lands in the downloads folder as an error page.
 */
export function useDownloadPath() {
  const doneTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const mutation = useMutation({
    mutationFn: async () => {
      const file = await pathApi.exportPath();
      saveFile(file.blob, file.name);
      return file.name;
    },
    // A failed download is shown under the button, which is also the retry.
    meta: { skipErrorToast: true },
  });
  const { mutate, reset, isPending } = mutation;

  useEffect(() => () => clearTimeout(doneTimer.current), []);

  const download = () => {
    if (isPending) return;
    clearTimeout(doneTimer.current);
    mutate(undefined, {
      onSuccess: () => {
        doneTimer.current = setTimeout(reset, DONE_SHOWN_MS);
      },
    });
  };

  return {
    download,
    phase: toPhase(mutation),
    /** The name the file was saved under. Null until a download worked. */
    fileName: mutation.data ?? null,
  };
}

function toPhase(mutation: {
  isPending: boolean;
  isSuccess: boolean;
  isError: boolean;
  error: unknown;
}): DownloadPhase {
  if (mutation.isPending) return "making";
  if (mutation.isSuccess) return "done";
  if (!mutation.isError) return "idle";
  const hasNoPath = isAxiosError(mutation.error) && mutation.error.response?.status === 404;
  return hasNoPath ? "gone" : "failed";
}

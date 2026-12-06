/** The name a downloaded path gets when Go did not send one. */
export const FALLBACK_DOWNLOAD_NAME = "my-path.md";

// filename="my-path.md" or filename=my-path.md, as Go writes the header.
const FILE_NAME = /filename="?([^";]+)"?/i;

/**
 * Reads the name of a file from the Content-Disposition header of a
 * download. A missing header, or a name that is not a plain file name, gives
 * the fallback: the name is shown on screen and handed to the browser.
 */
export function toDownloadName(header: unknown): string {
  if (typeof header !== "string") return FALLBACK_DOWNLOAD_NAME;
  const name = FILE_NAME.exec(header)?.[1]?.trim() ?? "";
  return /^[\w.-]+$/.test(name) && !name.startsWith(".") ? name : FALLBACK_DOWNLOAD_NAME;
}

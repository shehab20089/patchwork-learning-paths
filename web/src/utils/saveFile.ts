/** How long the browser gets to start saving before the file is let go. */
const RELEASE_AFTER_MS = 1000;

/**
 * Hands a file the app already holds to the browser, which saves it under
 * the given name. Nothing is fetched here, so nothing can fail half way.
 */
export function saveFile(blob: Blob, name: string): void {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  link.hidden = true;
  document.body.append(link);
  link.click();
  link.remove();
  // Some browsers start the save a moment after the click.
  setTimeout(() => URL.revokeObjectURL(url), RELEASE_AFTER_MS);
}

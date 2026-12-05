type PreviewState = {
  /** The profile in the form right now, as text. */
  draftText: string;
  /** The profile that was sent to Go for the preview, as text. */
  askedText: string;
  /** Whether the draft has a goal. Without one there is nothing to preview. */
  hasGoal: boolean;
  isFetching: boolean;
  /** True while the preview on screen is still the one of an older draft. */
  isPlaceholderData: boolean;
};

/**
 * Says whether the preview on screen describes the profile in the form. It
 * does not while the learner is still editing, or while Go works on the
 * answer: the learner would then save changes they have not seen.
 */
export function isPreviewCurrent(state: PreviewState): boolean {
  if (state.draftText !== state.askedText) return false;
  if (!state.hasGoal) return true;
  return !state.isFetching && !state.isPlaceholderData;
}

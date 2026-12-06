import { useMemo } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";

import { getErrorCode } from "@/utils/getErrorCode";

import { paceSchema, type PaceFormValues } from "../validations/paceSchema";
import { useSetPace } from "./useSetPace";

/** How a form that worked ended: with a new pace, or with none. */
export type PaceChange = "saved" | "removed";

type UsePaceFormOptions = {
  /** The saved hours a week. Null while the learner has no pace. */
  hoursPerWeek: number | null;
  /** Called once Go has taken the change. */
  onDone: (change: PaceChange) => void;
};

/** The form for the hours a week: type a number and save it, or take the pace away. */
export function usePaceForm({ hoursPerWeek, onDone }: UsePaceFormOptions) {
  const form = useForm<PaceFormValues>({
    resolver: zodResolver(paceSchema),
    values: useMemo(
      () => ({ hours: hoursPerWeek === null ? "" : String(hoursPerWeek) }),
      [hoursPerWeek],
    ),
  });
  const { setPace, isSaving, isRemoving, error, removalFailed, clearError } = useSetPace();

  const onSubmit = form.handleSubmit(({ hours }) => {
    setPace(Number(hours), { onSuccess: () => onDone("saved") });
  });
  const remove = () => setPace(0, { onSuccess: () => onDone("removed") });

  // What Go refuses is a number outside the range: the form checks the rest itself.
  const wasRefused = error !== null && !removalFailed && getErrorCode(error) === "invalid";
  const failureKey = () => {
    if (error === null) return null;
    if (removalFailed) return "path.pace.errors.remove";
    if (wasRefused) return "validation.paceRange";
    return hoursPerWeek === null ? "path.pace.errors.save" : "path.pace.errors.saveKept";
  };
  const fieldError = form.formState.errors.hours?.message;

  return {
    form,
    /** The props of the input. Typing again forgets the failure of the last call. */
    field: form.register("hours", { onChange: clearError }),
    onSubmit,
    remove,
    isSaving,
    isRemoving,
    /** A call is on its way: nothing in the form can be changed. */
    isBusy: isSaving || isRemoving,
    /** The one message to show, as a translation key: the typed number first. */
    errorKey: fieldError ?? failureKey(),
    /** The number itself is wrong, not the connection. */
    isInvalid: fieldError !== undefined || wasRefused,
  };
}

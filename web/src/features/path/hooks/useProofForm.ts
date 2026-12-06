import { useMemo } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";

import { getErrorCode } from "@/utils/getErrorCode";
import { getErrorReason } from "@/utils/getErrorReason";

import { LINK_PROBLEM_KEYS, proofSchema, type ProofFormValues } from "../validations/proofSchema";
import { useRemoveLink } from "./useRemoveLink";
import { useSetLink } from "./useSetLink";

/** How a form that worked ended: with a link on the check, or with none. */
export type ProofChange = "saved" | "removed";

/** The reasons Go gives for a link it refuses, as the problems the form knows. */
const REFUSAL_KEYS: Record<string, string> = {
  empty: LINK_PROBLEM_KEYS.empty,
  not_web: LINK_PROBLEM_KEYS.notWeb,
  too_long: LINK_PROBLEM_KEYS.tooLong,
};

type UseProofFormOptions = {
  skillId: number;
  /** The number of the check the link belongs to. */
  check: number;
  /** The saved link. Null while the check has none. */
  link: string | null;
  /** Called once Go has taken the change. */
  onDone: (change: ProofChange) => void;
};

/** The form for the link of one check: type an address and save it, or take the link away. */
export function useProofForm({ skillId, check, link, onDone }: UseProofFormOptions) {
  const form = useForm<ProofFormValues>({
    resolver: zodResolver(proofSchema),
    values: useMemo(() => ({ url: link ?? "" }), [link]),
  });
  const save = useSetLink(skillId);
  const removal = useRemoveLink(skillId);

  const clearErrors = () => {
    save.clearError();
    removal.clearError();
  };
  // After a failure the learner goes on where they were: in the field.
  const backToField = () => form.setFocus("url");

  const onSubmit = form.handleSubmit(({ url }) => {
    // The field shows what is saved: with https:// in front when it was left out.
    form.setValue("url", url);
    removal.clearError();
    save.setLink(
      { number: check, url },
      { onSuccess: () => onDone("saved"), onError: backToField },
    );
  });
  const remove = () => {
    save.clearError();
    removal.removeLink(check, { onSuccess: () => onDone("removed"), onError: backToField });
  };

  // Go checks the address again, and knows rules this form does not.
  const wasRefused = save.error !== null && getErrorCode(save.error) === "bad_link";
  const failureKey = () => {
    if (removal.error !== null) return "path.proof.errors.remove";
    if (wasRefused) {
      return REFUSAL_KEYS[getErrorReason(save.error) ?? ""] ?? "path.proof.errors.refused";
    }
    if (save.error === null) return null;
    return link === null ? "path.proof.errors.save" : "path.proof.errors.saveKept";
  };
  const fieldError = form.formState.errors.url?.message;

  return {
    form,
    /** The props of the input. Typing again forgets the failure of the last call. */
    field: form.register("url", { onChange: clearErrors }),
    onSubmit,
    remove,
    isSaving: save.isSaving,
    isRemoving: removal.isRemoving,
    /** A call is on its way: nothing in the form can be changed. */
    isBusy: save.isSaving || removal.isRemoving,
    /** The one message to show, as a translation key: the typed address first. */
    errorKey: fieldError ?? failureKey(),
    /** The address itself is wrong, not the connection. */
    isInvalid: fieldError !== undefined || (wasRefused && removal.error === null),
  };
}

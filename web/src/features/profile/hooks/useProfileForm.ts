import { useMemo } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useFieldArray, useForm, useWatch } from "react-hook-form";

import type { Profile, SaveProfileResponse } from "../api/types";
import { toFormValues, toProfileBody } from "../utils/mappers";
import { profileSchema, type ProfileFormValues } from "../validations/profileSchema";
import { useSaveProfile } from "./useSaveProfile";

type UseProfileFormOptions = {
  /** The saved profile. The form starts from it and follows it when it changes. */
  profile: Profile | undefined;
  onSuccess?: (result: SaveProfileResponse) => void;
};

/** The form of the skill profile: the skills the learner has, and the goal. */
export function useProfileForm({ profile, onSuccess }: UseProfileFormOptions) {
  const form = useForm<ProfileFormValues>({
    resolver: zodResolver(profileSchema),
    values: useMemo(() => toFormValues(profile), [profile]),
  });
  const skills = useFieldArray({ control: form.control, name: "skills" });
  const goalSkills = useFieldArray({ control: form.control, name: "goal.skills" });
  const { saveProfile, isPending } = useSaveProfile();

  // The form always holds every field, so the watched values are complete.
  const values = useWatch({ control: form.control }) as ProfileFormValues;

  const onSubmit = form.handleSubmit(async (submitted) => {
    try {
      onSuccess?.(await saveProfile(toProfileBody(submitted)));
    } catch {
      // The notice is shown by the query client.
    }
  });

  return {
    form,
    skills,
    goalSkills,
    onSubmit,
    isPending,
    /** The profile as it stands in the form, in the shape the API takes. */
    draft: toProfileBody(values),
    isDirty: form.formState.isDirty,
    reset: () => form.reset(),
  };
}

export type ProfileEditorState = ReturnType<typeof useProfileForm>;

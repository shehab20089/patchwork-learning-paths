import { useEffect, useRef, useState } from "react";
import { useFormContext, useWatch } from "react-hook-form";

import { isStale, newFinds, textProblem, toSkillRows } from "../utils/foundSkills";
import type { KnownSkillFormValues, ProfileFormValues } from "../validations/profileSchema";
import { useSkillsFromText } from "./useSkillsFromText";

/** How long a row that the coach added keeps its ring, so the eye finds it. */
const RING_MS = 2600;

type UseExperienceCoachOptions = {
  /** The ids of the skills in the list by now, saved or not. */
  haveIds: number[];
  /** Adds rows to the list of skills in the form. */
  onAddMany: (rows: KnownSkillFormValues[]) => void;
};

/**
 * The coach reads the background text and suggests skills from the skill
 * list. The learner picks which ones to add. Nothing is sent before `ask`
 * is called, and nothing is added before `add` is.
 */
export function useExperienceCoach({ haveIds, onAddMany }: UseExperienceCoachOptions) {
  const { control, setFocus } = useFormContext<ProfileFormValues>();
  const text = useWatch({ control, name: "experience" });
  const { findSkills, answer, askedText, isReading, error, clear } = useSkillsFromText();

  const [pickedIds, setPickedIds] = useState<number[]>([]);
  const [addedCount, setAddedCount] = useState(0);
  const [complained, setComplained] = useState(false);
  const [ringedIds, setRingedIds] = useState<number[]>([]);
  const ringTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const focusAskNext = useRef(false);

  useEffect(() => () => clearTimeout(ringTimer.current), []);

  const problem = textProblem(text);
  const finds = answer ? newFinds(answer.skills, haveIds) : [];
  const picked = finds.filter((find) => pickedIds.includes(find.skill.id));

  const ask = () => {
    if (isReading) return;
    if (problem) {
      // The button stays pressable and says what is missing.
      setComplained(true);
      setFocus("experience");
      return;
    }
    setComplained(false);
    setPickedIds([]);
    setAddedCount(0);
    findSkills({ text: text.trim(), have: haveIds });
  };

  /** Takes the answer away. The ask button comes back and gets the focus. */
  const leave = () => {
    focusAskNext.current = true;
    setPickedIds([]);
    clear();
  };

  const add = () => {
    if (picked.length === 0) return;
    onAddMany(toSkillRows(picked));
    setAddedCount((count) => count + picked.length);
    setRingedIds(picked.map((find) => find.skill.id));
    clearTimeout(ringTimer.current);
    ringTimer.current = setTimeout(() => setRingedIds([]), RING_MS);
    if (picked.length === finds.length) leave();
    else setPickedIds([]);
  };

  return {
    /** Why the coach cannot read the text, once the learner pressed the button. */
    alert: complained ? problem : null,
    isReading,
    /** The call itself failed: there is no answer at all. */
    error,
    answer,
    /** The finds that are not in the list by now. */
    finds,
    pickedIds,
    /** The text changed after the coach read it. */
    isStale: askedText !== undefined && isStale(askedText, text),
    /** How many skills the learner added from this answer. */
    addedCount,
    /** The skills just added: their rows in the list get a ring for a moment. */
    ringedIds,
    ask,
    toggle: (skillId: number) =>
      setPickedIds((ids) =>
        ids.includes(skillId) ? ids.filter((id) => id !== skillId) : [...ids, skillId],
      ),
    pickAll: () => setPickedIds(finds.map((find) => find.skill.id)),
    clearPicks: () => setPickedIds([]),
    add,
    /** "Not now": closes the answer and forgets what was added from it. */
    dismiss: () => {
      setAddedCount(0);
      leave();
    },
    /** A ref for the ask button. It takes the focus when the answer went away. */
    askRef: (button: HTMLButtonElement | null) => {
      if (!button || !focusAskNext.current) return;
      focusAskNext.current = false;
      button.focus();
    },
  };
}

export type ExperienceCoachState = ReturnType<typeof useExperienceCoach>;

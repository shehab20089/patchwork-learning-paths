import type { Skill } from "@/types/api";

/** A skill in the search list. Root skills of the graph have no parent. */
export type ListedSkill = Skill & { parent?: Skill };

export type SkillsResponse = { skills: ListedSkill[] };

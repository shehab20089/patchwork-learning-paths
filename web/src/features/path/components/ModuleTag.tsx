import { useTranslation } from "react-i18next";

import { cn } from "@/lib/utils";

/** What a tag says: something changed, or where the module came from. */
export type TileTag = "new" | "nowReady" | "coach" | "added";

const TAG_PAPER: Record<TileTag, string> = {
  new: "bg-sky",
  nowReady: "bg-gold",
  coach: "bg-lilac",
  added: "bg-cream",
};

/** A small paper label on the lower edge of a module's square. The parent needs "position: relative". */
export function ModuleTag({ tag }: { tag: TileTag }) {
  const { t } = useTranslation();

  return (
    <span className="absolute -inset-x-3 -bottom-2 flex justify-center">
      <span
        className={cn(
          "rounded-md px-[9px] py-[5px] text-[13px] leading-none font-bold whitespace-nowrap text-ink shadow-md",
          TAG_PAPER[tag],
        )}
      >
        {t(`path.tags.${tag}`)}
      </span>
    </span>
  );
}

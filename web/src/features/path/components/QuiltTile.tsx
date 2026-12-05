import { useTranslation } from "react-i18next";

import { QuiltBlock } from "@/components/QuiltBlock";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import type { PathModule } from "@/types/api";

import { hoursLabel } from "../utils/moduleHours";
import { stateOf, type ModuleState } from "../utils/moduleState";
import { ModuleTag, type TileTag } from "./ModuleTag";
import { DoneBadge, Needle, Pin } from "./QuiltMarks";

type QuiltTileProps = {
  module: PathModule;
  /** The place of the module in the suggested order. */
  order: number;
  tag: TileTag | null;
  /** Faded, because the legend highlights another status. */
  dimmed: boolean;
  isStarting: boolean;
  onOpen: () => void;
  onStart: () => void;
};

const STATUS_INK: Record<ModuleState, string> = {
  done: "font-bold text-mint",
  doing: "font-bold text-gold",
  ready: "font-semibold text-cream",
  later: "text-mist",
};

/** One module of the path, drawn as a quilt block with its name and status. */
export function QuiltTile({
  module,
  order,
  tag,
  dimmed,
  isStarting,
  onOpen,
  onStart,
}: QuiltTileProps) {
  const { t } = useTranslation();
  const state = stateOf(module);
  const { name } = module.skill;

  return (
    <li
      className={cn(
        "flex w-[128px] flex-col items-center gap-1.5 transition-opacity duration-300",
        dimmed && "opacity-25",
      )}
    >
      <button
        type="button"
        onClick={onOpen}
        aria-label={t("path.openModule", { skill: name, status: statusText(t, module, state) })}
        className="relative block rounded-sm transition-transform hover:-translate-y-0.5"
      >
        <QuiltBlock
          name={name}
          size={104}
          rounds={module.checksTotal}
          sewn={module.checksDone}
          mode={state}
        />
        {state === "done" && <DoneBadge />}
        {state === "doing" && <Needle />}
        {state === "ready" && <Pin className="absolute -start-2 -top-3.5 animate-pin" />}
        {tag && <ModuleTag tag={tag} />}
      </button>

      <div className="flex w-full flex-col items-center gap-px">
        <span className="flex max-w-full items-center gap-1.5 text-[15px] leading-[22px] font-bold">
          <span
            aria-label={t("path.orderLabel", { order })}
            className="flex size-5 shrink-0 items-center justify-center rounded-full bg-cream/15 text-xs"
          >
            {order}
          </span>
          <span className="truncate">{name}</span>
        </span>
        <div className="flex h-[30px] items-center gap-2">
          <span className={cn("text-sm whitespace-nowrap", STATUS_INK[state])}>
            {statusText(t, module, state)}
          </span>
          {state === "ready" && (
            <Button
              size="sm"
              className="h-[30px]"
              onClick={onStart}
              disabled={isStarting}
              aria-label={t("path.startModule", { skill: name })}
            >
              {t("path.start")}
            </Button>
          )}
        </div>
        <span className="text-[13px] leading-[18px] whitespace-nowrap text-mist">
          {hoursLabel(t, module)}
        </span>
      </div>
    </li>
  );
}

type Translate = ReturnType<typeof useTranslation>["t"];

/** The status of a module in words. */
function statusText(t: Translate, module: PathModule, state: ModuleState): string {
  switch (state) {
    case "done":
      return t("path.status.done");
    case "doing":
      return t("path.status.doing", { done: module.checksDone, total: module.checksTotal });
    case "ready":
      return t("path.status.ready");
    case "later": {
      const [first, ...rest] = module.waitsFor;
      if (!first) return t("path.status.later");
      return rest.length > 0
        ? t("path.status.afterMore", { skill: first.name, count: rest.length })
        : t("path.status.after", { skill: first.name });
    }
  }
}
